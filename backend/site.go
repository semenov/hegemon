package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// What a project shows in a browser, looked at from the phone (hgm-3a57xy, docs/site.md): a server on this computer's localhost, or a page
// that lies in the project. Here: which ports are the project's, and how a site that isn't running is started for a look. The bytes go by
// tunnel.go, pages from the disk come from site_files.go.
//
// A port is open to a chat only with a reason: whoever listens there was started by this chat, by one of its tasks or by us for it, or
// works in the project's folder or a copy of it. On localhost there are databases and panels without a password, so all else is refused,
// and each connection is asked about anew, whatever the page asks for.

// Site is one that an agent has told how to start: `lunokod site --port 5173 -- npm run dev`.
type Site struct {
	Chat   string   `json:"chat"` // the project's, or a topic
	Port   int      `json:"port"`
	Cmd    []string `json:"cmd"`
	Dir    string   `json:"dir,omitempty"`    // where, in the project
	Copy   int      `json:"copy,omitempty"`   // the copy it was told in, on this branch then
	Branch string   `json:"branch,omitempty"` //
	At     int64    `json:"at"`
	Agreed bool     `json:"agreed,omitempty"` // the user has started this very command before: from then on a tap on the link does it

	By string `json:"by,omitempty"` // the chat or a task's session that told it, till its report is in (unlinkedSite)

	// While it runs for a look.
	Pid   int   `json:"pid,omitempty"`
	Born  int64 `json:"born,omitempty"`  // unix ms: with the number, the very same process
	Began int64 `json:"began,omitempty"` // unix ms
}

const (
	sitesMost = 30               // of a chat; the oldest go
	siteIdle  = 15 * time.Minute // nobody is connected to it
	siteLong  = 8 * time.Hour
	siteFirst = 90 * time.Second // to answer for the first time
	siteOut   = 10 << 20
)

var siteStore struct {
	sync.Mutex
	loaded bool
	list   []*Site
	used   map[string]time.Time // when somebody last looked, by siteKey
}

func siteKey(chat string, port int) string { return chat + ":" + strconv.Itoa(port) }

func sitesPath() string { return filepath.Join(stateDir, "sites.json") }

// loadSites: siteStore is held.
func loadSites() {
	if siteStore.loaded {
		return
	}
	siteStore.loaded, siteStore.list, siteStore.used = true, nil, map[string]time.Time{}
	data, err := os.ReadFile(sitesPath())
	if err == nil {
		err = json.Unmarshal(data, &siteStore.list)
	}
	if err != nil && !os.IsNotExist(err) {
		log.Printf("sites: %v", err)
	}
}

// saveSites: siteStore is held.
func saveSites() {
	if err := writeAside(sitesPath(), mustJSON(siteStore.list)); err != nil {
		log.Printf("sites: %v", err)
	}
}

func siteOf(chat string, port int) (Site, bool) {
	siteStore.Lock()
	defer siteStore.Unlock()
	loadSites()
	for _, s := range siteStore.list {
		if s.Chat == chat && s.Port == port {
			return *s, true
		}
	}
	return Site{}, false
}

func editSite(chat string, port int, f func(*Site)) {
	siteStore.Lock()
	defer siteStore.Unlock()
	loadSites()
	for _, s := range siteStore.list {
		if s.Chat == chat && s.Port == port {
			f(s)
			saveSites()
		}
	}
}

// unlinkedSite: the port of a site that this session has noted and doesn't link in its report. Each is asked about once.
func unlinkedSite(session, report string) (port int) {
	siteStore.Lock()
	defer siteStore.Unlock()
	loadSites()
	asked := false
	for _, s := range siteStore.list {
		if s.By == "" || s.By != session {
			continue
		}
		s.By, asked = "", true
		if !strings.Contains(report, ":"+strconv.Itoa(s.Port)) {
			port = s.Port
		}
	}
	if asked {
		saveSites()
	}
	return port
}

func siteUsed(chat string, port int) {
	siteStore.Lock()
	defer siteStore.Unlock()
	loadSites()
	siteStore.used[siteKey(chat, port)] = time.Now()
}

func (s Site) outputPath() string {
	return filepath.Join(stateDir, "sites", safeName(s.Chat)+"-"+strconv.Itoa(s.Port)+".log")
}

func (s Site) output() string {
	data, _ := os.ReadFile(s.outputPath())
	if len(data) > 32<<10 {
		data = data[len(data)-32<<10:]
	}
	return clip(strings.TrimSpace(lastLines(strings.TrimSpace(plainOutput(string(data))), 15)), 2000)
}

// alive: the process we started is still there, and it's that one.
func (s Site) alive() bool {
	if s.Pid == 0 {
		return false
	}
	now, _, err := processStart(s.Pid)
	return err == nil && max(now.UnixMilli()-s.Born, s.Born-now.UnixMilli()) <= 2000
}

// ---- whose port it is ----

// siteRoom is where a chat's sites may be: its project's chat (or topic), the folder, the copies.
type siteRoom struct {
	chat    string // "" for a project without one
	project string // folderKey
	main    string
}

func roomOfChat(id string) (r siteRoom, err error) {
	c := getChat(id)
	if c != nil && c.isRoom() {
		c = getChat(c.meta.Of)
	}
	if c == nil {
		return r, errors.New("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Project == "" { // the chat over all the projects: its folder is all of them
		return r, errors.New("The general chat has no sites of its own: open it from its project")
	}
	return siteRoom{c.meta.ID, c.folderKey(), c.mainDir()}, nil
}

func (r siteRoom) dirs() []string {
	out := []string{realPath(r.main)}
	for _, n := range copyNumbers(r.main) {
		out = append(out, realPath(copyDir(r.main, n)))
	}
	return out
}

type listener struct {
	pid  int
	addr string // to connect to
}

var errNobody = errors.New("nobody listens there")
var errNotOurs = errors.New("another program has this port")

var siteSeen struct { // a page opens many connections at once
	sync.Mutex
	at map[string]siteFound
}

type siteFound struct {
	addr string
	err  error
	at   time.Time
}

const siteKept = 3 * time.Second

// find is the address of the project's own server on this port, errNobody or errNotOurs. fresh: as it is this very moment.
func (r siteRoom) find(port int, fresh bool) (string, error) {
	key := siteKey(cmp.Or(r.chat, r.main), port)
	siteSeen.Lock()
	defer siteSeen.Unlock()
	if f, ok := siteSeen.at[key]; ok && !fresh && f.err == nil && time.Since(f.at) < siteKept {
		return f.addr, nil
	}
	addr, err := r.look(port)
	if siteSeen.at == nil || len(siteSeen.at) > 200 {
		siteSeen.at = map[string]siteFound{}
	}
	siteSeen.at[key] = siteFound{addr, err, time.Now()}
	return addr, err
}

var siteListeners = listenersOn // a test opens the port right after

func (r siteRoom) look(port int) (string, error) {
	if port < 1 || port > 65535 {
		return "", errNotOurs
	}
	all, err := siteListeners(port)
	if err != nil {
		return "", err
	}
	if len(all) == 0 {
		if !portAnswers(port) {
			return "", errNobody
		}
		if all, err = siteListeners(port); err != nil { // it may have opened since the list was made: a site just started
			return "", err
		}
	} // still none: another user's, the system's
	table, dirs := processes(), r.dirs()
	run := 0
	if s, ok := siteOf(r.chat, port); ok && s.alive() {
		run = s.Pid
	}
	for _, l := range all { // the very one that's ours: another may have the same port on the other kind of address
		if r.owns(l.pid, run, table, dirs) && !slices.ContainsFunc(all, func(o listener) bool { return o.addr == l.addr && o.pid != l.pid && !r.owns(o.pid, run, table, dirs) }) {
			return l.addr, nil
		}
	}
	return "", errNotOurs
}

func portAnswers(port int) bool {
	for _, host := range []string{"127.0.0.1", "::1"} {
		if c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), time.Second); err == nil {
			c.Close()
			return true
		}
	}
	return false
}

func (r siteRoom) owns(pid, run int, table []process, dirs []string) bool {
	if pid <= 1 || pid == os.Getpid() {
		return false
	}
	for p := pid; p > 1 && p != os.Getpid(); {
		if p == run {
			return true
		}
		if id := chatOfPid(p); id != "" {
			of, err := roomOfChat(id)
			return err == nil && r.chat != "" && of.chat == r.chat // another project's, whatever folder it's in
		}
		i := slices.IndexFunc(table, func(q process) bool { return q.pid == p })
		if i < 0 || table[i].parent == p {
			break
		}
		p = table[i].parent
	}
	cwd := folderOfProcess(pid)
	return cwd != "" && slices.ContainsFunc(dirs, func(d string) bool { return inFolder(realPath(cwd), d) })
}

// ---- what the app asks ----

type siteState struct {
	State   string `json:"state"` // running, starting, stopped, failed, busy; page: a file
	Port    int    `json:"port,omitempty"`
	Command string `json:"command,omitempty"` // how it's started
	Dir     string `json:"dir,omitempty"`     // where, as the user knows it
	Agreed  bool   `json:"agreed,omitempty"`
	Output  string `json:"output,omitempty"` // failed: its last words
	Page    string `json:"page,omitempty"`   // a file's path in the project
	Copy    int    `json:"copy,omitempty"`   // in this copy of it
	Path    string `json:"path,omitempty"`   // on the disk, for a browser on this very computer
}

// siteNow answers GET /api/site?chat=&port=, and with &src= (and &task=), or project= and src=, where a page is.
func siteNow(chat, project, port, src, task string) (int, any) {
	if src != "" {
		return sitePage(chat, project, src, task)
	}
	r, err := roomOfChat(chat)
	if err != nil {
		return 404, errBody(err.Error())
	}
	n, _ := strconv.Atoi(port)
	siteUsed(r.chat, n)
	return 200, r.state(n)
}

func (r siteRoom) state(port int) siteState {
	out := siteState{Port: port}
	s, told := siteOf(r.chat, port)
	if told {
		out.Command, out.Agreed = shellLine(s.Cmd), s.Agreed
		if dir, err := r.where(s); err == nil {
			out.Dir = tildePath(dir)
		}
	}
	_, err := r.find(port, true)
	switch {
	case err == nil:
		out.State = "running"
	case !errors.Is(err, errNobody):
		out.State = "busy"
	case s.alive():
		out.State = "starting"
		if time.Since(time.UnixMilli(s.Began)) > siteFirst {
			out.State, out.Output = "failed", s.output()
		}
	case s.Pid != 0:
		out.State, out.Output = "failed", s.output()
		if time.Since(time.UnixMilli(s.Began)) > siteLong { // it ran, and has ended since
			out.State, out.Output = "stopped", ""
		}
	default:
		out.State = "stopped"
	}
	return out
}

// where the site is started: in the copy while that's still on the task's branch, else in the project's folder.
func (r siteRoom) where(s Site) (string, error) {
	dir := filepath.Join(r.main, s.Dir)
	if s.Copy > 0 {
		if c := copyDir(r.main, s.Copy); isDir(c) && s.Branch != "" && gitBranch(c) == s.Branch {
			dir = filepath.Join(c, s.Dir)
		}
	}
	if !isDir(dir) {
		return "", errors.New("There's no folder " + tildePath(dir))
	}
	return dir, nil
}

var siteStarting sync.Mutex

// startSite answers POST /api/site: the user's tap. The command is the agent's, but it runs without the agent's sandbox, so it's never
// started by an agent's word alone: the app shows it first, and later goes by Agreed.
func startSite(body json.RawMessage) (int, any) {
	var in struct {
		Chat string
		Port int
		Cmd  string `json:"command"` // as the user has seen it
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	r, err := roomOfChat(in.Chat)
	if err != nil {
		return 404, errBody(err.Error())
	}
	siteStarting.Lock()
	defer siteStarting.Unlock()
	s, ok := siteOf(r.chat, in.Port)
	if !ok {
		return 409, errBody("It isn't known how this site is started")
	}
	if shellLine(s.Cmd) != in.Cmd {
		return 409, errBody("The site is started in another way now. Open it again")
	}
	switch _, err := r.find(in.Port, true); {
	case err == nil, errors.Is(err, errNobody) && s.alive() && time.Since(time.UnixMilli(s.Began)) < siteFirst:
		return 200, r.state(in.Port)
	case !errors.Is(err, errNobody):
		return 409, errBody("Another program has this port")
	}
	if s.alive() { // it runs and never answered
		endTree(s.Pid, MadeThing{})
	}
	dir, err := r.where(s)
	if err != nil {
		return 409, errBody(err.Error())
	}
	pid, err := s.start(dir)
	if err != nil {
		return 409, errBody("It didn't start: " + err.Error())
	}
	born, _, err := processStart(pid)
	if err != nil { // over already
		born = time.Now()
	}
	editSite(s.Chat, s.Port, func(s *Site) {
		s.Pid, s.Born, s.Began, s.Agreed = pid, born.UnixMilli(), time.Now().UnixMilli(), true
	})
	siteUsed(s.Chat, s.Port)
	log.Printf("site: started for a look, port %d, process %d", s.Port, pid)
	return 200, r.state(in.Port)
}

func (s Site) start(dir string) (int, error) {
	os.MkdirAll(filepath.Dir(s.outputPath()), 0o700)
	out, err := os.OpenFile(s.outputPath(), os.O_CREATE|os.O_TRUNC|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	cmd := exec.Command(s.Cmd[0], s.Cmd[1:]...)
	cmd.Env = append(cleanEnv(), "PWD="+dir, "BROWSER=none") // no window on the computer
	if !strings.Contains(s.Cmd[0], "/") {                    // by the PATH it's given, not the server's own
		cmd = exec.Command("/usr/bin/env", s.Cmd...)
		cmd.Env = append(cleanEnv(), "PWD="+dir, "BROWSER=none")
	}
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // it outlives a restart of the server, which finds it again by its number
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	go cmd.Wait()
	return cmd.Process.Pid, nil
}

// watchSites ends what was started for a look once nobody looks.
func watchSites() {
	for {
		time.Sleep(time.Minute)
		endSites(time.Now(), connectedTo)
	}
}

func endSites(now time.Time, connected func(int) bool) {
	siteStore.Lock()
	loadSites()
	var run []Site
	for _, s := range siteStore.list {
		if s.Pid != 0 {
			run = append(run, *s)
		}
	}
	siteStore.Unlock()
	for _, s := range run {
		if !s.alive() {
			continue // how it ended is shown until it's started anew
		}
		if connected(s.Port) {
			siteUsed(s.Chat, s.Port)
		}
		siteStore.Lock()
		used := siteStore.used[siteKey(s.Chat, s.Port)]
		if used.IsZero() { // from before the server's start
			used = now
			siteStore.used[siteKey(s.Chat, s.Port)] = now
		}
		siteStore.Unlock()
		if st, err := os.Stat(s.outputPath()); err == nil && st.Size() > siteOut {
			os.Truncate(s.outputPath(), 0)
		}
		if now.Sub(used) < siteIdle && now.Sub(time.UnixMilli(s.Began)) < siteLong {
			continue
		}
		log.Printf("site: nobody looks at port %d any more, ending process %d", s.Port, s.Pid)
		if err := endTree(s.Pid, MadeThing{}); err != nil {
			log.Printf("site: %v", err)
			continue
		}
		editSite(s.Chat, s.Port, func(now *Site) {
			if now.Pid == s.Pid {
				now.Pid, now.Born, now.Began = 0, 0, 0
			}
		})
	}
}

// ---- an agent tells how it's started ----

type siteAsk struct {
	Port int      `json:"port"`
	Cmd  []string `json:"cmd"`
	Dir  string   `json:"dir"`
}

func siteCommand(req localRequest) (string, error) {
	r, err := roomOfChat(req.Chat)
	if err != nil {
		return "", err
	}
	a := req.Site
	if a == nil || a.Port < 1 || a.Port > 65535 || len(a.Cmd) == 0 || len(shellLine(a.Cmd)) > 4000 || strings.ContainsRune(strings.Join(a.Cmd, ""), 0) {
		return "", errors.New(siteUsage)
	}
	s := Site{Chat: r.chat, Port: a.Port, Cmd: a.Cmd, At: time.Now().UnixMilli(), By: req.Chat}
	dir, in := realPath(a.Dir), false
	if rel, err := filepath.Rel(realPath(r.main), dir); err == nil && filepath.IsLocal(rel) {
		s.Dir, in = rel, true
	}
	for _, n := range copyNumbers(r.main) {
		if rel, err := filepath.Rel(realPath(copyDir(r.main, n)), dir); err == nil && filepath.IsLocal(rel) {
			s.Dir, s.Copy, s.Branch, in = rel, n, gitBranch(copyDir(r.main, n)), true
		}
	}
	if !in {
		return "", errors.New("run it from the project's folder: the site is started there again")
	}
	siteStore.Lock()
	defer siteStore.Unlock()
	loadSites()
	siteStore.list = slices.DeleteFunc(siteStore.list, func(o *Site) bool {
		if o.Chat != s.Chat || o.Port != s.Port {
			return false
		}
		// Agreed goes for the very command, in the same folder.
		s.Agreed = o.Agreed && slices.Equal(o.Cmd, s.Cmd) && o.Dir == s.Dir
		s.Pid, s.Born, s.Began = o.Pid, o.Born, o.Began
		return true
	})
	siteStore.list = append(siteStore.list, &s)
	of := 0
	for i := len(siteStore.list) - 1; i >= 0; i-- {
		if o := siteStore.list[i]; o.Chat == s.Chat && o.Pid == 0 {
			if of++; of > sitesMost {
				siteStore.list = slices.Delete(siteStore.list, i, i+1)
			}
		}
	}
	saveSites()
	return fmt.Sprintf("Noted. Give the user this link in your message or report, with the page's own path if it's another: [<what it is>](http://localhost:%d/). A tap opens it on their phone too; the app starts this command for them then, and ends it when they've looked. Nothing has to go on running for that.", s.Port), nil
}
