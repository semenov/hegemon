package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// What git doesn't have in a copy that goes (hgm-vzf8mz): folders it ignores, files over 1 MB, a repository begun there. What tools make
// again is deleted, all else is moved to .kept for a month: measurements, a virtual machine's disk, a database may be there only.
// docs/projects-list.md, In copies.

// By what git has beside them, tools make these anew. Broader than buildsIn, which takes them from copies still in use.
var madeAgain = []struct{ name, beside *regexp.Regexp }{
	{regexp.MustCompile(`^(node_modules|\.next|\.nuxt|\.svelte-kit|\.turbo|\.parcel-cache|\.angular|\.vite)$`), regexp.MustCompile(`^package\.json$`)},
	{regexp.MustCompile(`^(\.gradle|\.kotlin|build)$`), regexp.MustCompile(`^(build|settings)\.gradle(\.kts)?$`)},
	{regexp.MustCompile(`^\.dart_tool$`), regexp.MustCompile(`^pubspec\.yaml$`)},
	{regexp.MustCompile(`\.xcodeproj$`), regexp.MustCompile(`^project\.ya?ml$`)},
	{regexp.MustCompile(`^\.?venv$`), regexp.MustCompile(`^(requirements.*\.txt|pyproject\.toml|uv\.lock)$`)},
}

// keepRest moves it out of the copy dir to was, before the copy goes. main: the folder it's a copy of.
func keepRest(main, dir, was string) error {
	for _, b := range buildsIn(dir) {
		for _, p := range b.Parts {
			if err := removeAll(p); err != nil {
				return err
			}
		}
	}
	list, err := git(dir, "ls-files", "-o", "-i", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return err
	}
	rest := []string{filepath.Join(".claude", "worktrees")}
	for _, f := range nulls(list) {
		if name, folder := strings.CutSuffix(f, "/"); folder {
			if filepath.Base(name) != ".claude" && !notLacking.MatchString(f) && !toolsMake(dir, name) {
				rest = append(rest, name)
			}
		} else if st, err := os.Lstat(filepath.Join(dir, f)); err == nil && st.Size() > bringMost && !bringNot.MatchString(f) && !sameFile(filepath.Join(dir, f), filepath.Join(main, f)) {
			rest = append(rest, f)
		}
	}
	index, err := git(dir, "ls-files", "-s", "-z") // of a repository in it git has only the name of a commit
	if err != nil {
		return err
	}
	for _, l := range nulls(index) {
		if about, f, _ := strings.Cut(l, "\t"); strings.HasPrefix(about, "160000 ") && isDir(filepath.Join(dir, f, ".git")) {
			rest = append(rest, f)
		}
	}
	slices.Sort(rest)
	for _, f := range slices.Compact(rest) {
		from, to := filepath.Join(dir, f), filepath.Join(was, f)
		if !hasFiles(from) {
			continue
		}
		if there(to) {
			return fmt.Errorf("%s is there already", to)
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.Rename(from, to); err != nil {
			return err
		}
		log.Printf("copy %s: %s kept in %s, %d MB", dir, f, to, ownSize(to)>>20)
	}
	return nil
}

func toolsMake(dir, f string) bool {
	at, name := filepath.Dir(f), filepath.Base(f)
	for _, m := range madeAgain {
		if !m.name.MatchString(name) || strings.HasSuffix(name, "venv") && !there(filepath.Join(dir, f, "pyvenv.cfg")) {
			continue
		}
		s, err := git(filepath.Join(dir, at), "ls-files", "-z")
		if err == nil && slices.ContainsFunc(nulls(s), m.beside.MatchString) { // names from there: one further down has a "/"
			return true
		}
	}
	return false
}

// hasFiles: it's a file, or a folder with one in it. What can't be read counts as one.
func hasFiles(path string) (has bool) {
	filepath.WalkDir(path, func(_ string, e fs.DirEntry, err error) error {
		if os.IsNotExist(err) || err == nil && e.IsDir() {
			return nil
		}
		has = true
		return fs.SkipAll
	})
	return has
}

func sameFile(a, b string) bool {
	x, err := os.Open(a)
	if err != nil {
		return false
	}
	defer x.Close()
	y, err := os.Open(b)
	if err != nil {
		return false
	}
	defer y.Close()
	p, q := make([]byte, 1<<20), make([]byte, 1<<20)
	for {
		n, err := io.ReadFull(x, p)
		k, err2 := io.ReadFull(y, q)
		if !bytes.Equal(p[:n], q[:k]) {
			return false
		}
		if err != nil || err2 != nil {
			ended := func(e error) bool { return e == io.EOF || e == io.ErrUnexpectedEOF }
			return ended(err) && ended(err2)
		}
	}
}
