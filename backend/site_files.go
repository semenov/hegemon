package main

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A page that lies in the project, as a small site of its own: what's in the project's folder, to read only, without files that may hold
// keys and without what begins with a dot (.git, .env). The page's folder is known as well: a built page asks for /assets/x.js, meaning
// the folder it was built into.

// sitePage says where a linked page lies in the project.
func sitePage(chat, project, src, task string) (int, any) {
	main, path := "", ""
	if project != "" {
		dir, err := projectDir(project)
		if err != nil {
			return 404, errBody(err.Error())
		}
		main, path = dir, filepath.Join(dir, src)
	} else {
		r, err := roomOfChat(chat)
		if err != nil {
			return 404, errBody(err.Error())
		}
		main = r.main
		if t, ok := storedByID(task); ok && task != "" {
			path = reportFile(src, main, t.Key)
		} else {
			c := getChat(chat)
			c.mu.Lock()
			dir := c.projectDir()
			c.mu.Unlock()
			path = linkedFile(src, dir)
		}
	}
	path = nowAt(path)
	for _, n := range append([]int{0}, copyNumbers(main)...) {
		dir := main
		if n > 0 {
			dir = copyDir(main, n)
		}
		p := &projectRoot{dir: dir}
		rel, in := p.within(filepath.Clean(path))
		if !in {
			continue
		}
		h, status, why := openPages(main, n, rel)
		if h == nil {
			return status, why
		}
		defer h.root.Close()
		if _, err := h.find("/" + rel); err != nil {
			return 404, errBody("There's no file at " + tildePath(path))
		}
		return 200, siteState{State: "page", Page: rel, Copy: n, Path: path}
	}
	return 409, errBody("This page isn't in the project's folder")
}

type pages struct {
	*projectRoot
	page string
}

func openPages(main string, copy int, page string) (*pages, int, any) {
	dir := main
	if copy > 0 {
		dir = copyDir(main, copy)
	}
	p, status, why := rootAt(dir)
	if p == nil {
		return nil, status, why
	}
	return &pages{p, page}, 0, nil
}

var errKept = errors.New("not for a page")

// find is the file for an address: as a path in the project, else from the page's folder, and those above it.
func (p *pages) find(url string) (string, error) {
	want := strings.TrimPrefix(filepath.Clean("/"+url), "/")
	at, err := p.file(want)
	for dir := filepath.Dir(p.page); errors.Is(err, fs.ErrNotExist) && dir != "."; dir = filepath.Dir(dir) {
		if to, e := p.file(filepath.Join(dir, want)); !errors.Is(e, fs.ErrNotExist) {
			return to, e
		}
	}
	return at, err
}

func (p *pages) file(path string) (string, error) {
	kept := func(s string) bool {
		for _, n := range strings.Split(s, "/") {
			if strings.HasPrefix(n, ".") && n != "." && n != ".well-known" {
				return true
			}
		}
		return holdsKeys(s)
	}
	if kept(path) {
		return "", errKept
	}
	at, err := p.follow(path)
	if err != nil {
		return "", err
	}
	if kept(at) { // where a link leads
		return "", errKept
	}
	fi, err := p.root.Lstat(at)
	if err == nil && fi.IsDir() {
		return p.file(filepath.Join(path, "index.html"))
	}
	return at, err
}

func (p *pages) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		http.Error(w, "These are only files", http.StatusMethodNotAllowed)
		return
	}
	at, err := p.find(r.URL.Path)
	switch {
	case errors.Is(err, errKept):
		http.Error(w, "Lunokod doesn't give this file to a page: it may hold keys", http.StatusForbidden)
		return
	case err != nil:
		http.Error(w, "There's no such file in the project", http.StatusNotFound)
		return
	}
	f, err := p.root.OpenFile(at, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		http.Error(w, "There's no such file in the project", http.StatusNotFound)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		http.Error(w, "There's no such file in the project", http.StatusNotFound)
		return
	}
	if !strings.HasSuffix(r.URL.Path, "/") && filepath.Base(at) == "index.html" && filepath.Base(r.URL.Path) != "index.html" {
		http.Redirect(w, r, r.URL.Path+"/", http.StatusFound) // or its own relative addresses miss
		return
	}
	w.Header().Set("Cache-Control", "no-cache") // asked for anew each time, sent only when it has changed
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, at, fi.ModTime(), f)
}

// serve answers one connection until it's closed.
func (p *pages) serve(conn net.Conn) {
	defer p.root.Close()
	l := &oneConn{conn: conn, over: make(chan struct{})}
	s := &http.Server{Handler: p, ReadHeaderTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute, ConnState: func(_ net.Conn, st http.ConnState) {
		if st == http.StateClosed || st == http.StateHijacked {
			l.Close()
		}
	}}
	s.Serve(l)
	s.Shutdown(context.Background())
}

// oneConn is a listener that has one connection to give.
type oneConn struct {
	conn net.Conn
	over chan struct{}
	once sync.Once
	gave bool
}

func (l *oneConn) Accept() (net.Conn, error) {
	if !l.gave {
		l.gave = true
		return l.conn, nil
	}
	<-l.over
	return nil, net.ErrClosed
}

func (l *oneConn) Addr() net.Addr { return l.conn.LocalAddr() }
func (l *oneConn) Close() error {
	l.once.Do(func() { close(l.over) })
	return nil
}
