package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// filesProject is a scratch project, and a folder beside it that nothing may be read from.
func filesProject(t *testing.T) (dir, beside string) {
	t.Helper()
	person(t, nil)
	dir, beside = filepath.Join(cfg.ProjectsDir, "app"), filepath.Join(cfg.ProjectsDir, "other")
	put := func(path, text string) {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(beside, "private.txt"), "private words")
	put(filepath.Join(dir, "main.go"), "package main\n")
	put(filepath.Join(dir, "src", "Ёлка.swift"), "let a = 1\n")
	put(filepath.Join(dir, "src", "deep", "view.swift"), "let b = 2\n")
	put(filepath.Join(dir, "node_modules", "x", "main.js"), "x\n")
	put(filepath.Join(dir, ".env"), "TOKEN=abc\n")
	return dir, beside
}

func get(t *testing.T, path string, q ...string) (int, map[string]any) {
	t.Helper()
	v := url.Values{}
	for i := 0; i+1 < len(q); i += 2 {
		v.Add(q[i], q[i+1])
	}
	status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/projects/app/" + path + "?" + v.Encode()})
	return status, asMap(t, body)
}

func asMap(t *testing.T, v any) (m map[string]any) {
	t.Helper()
	if err := json.Unmarshal(mustJSON(v), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func entry(t *testing.T, folder any, name string) map[string]any {
	t.Helper()
	for _, e := range folder.(map[string]any)["entries"].([]any) {
		if m := e.(map[string]any); m["name"] == name {
			return m
		}
	}
	return nil
}

// Nothing outside the project's folder is told or read, however it's asked for.
func TestFilesStayInside(t *testing.T) {
	dir, beside := filesProject(t)
	link := func(to, name string) {
		if err := os.Symlink(to, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	link(beside, "abs")
	link("../other", "rel")
	link("../other/private.txt", "file")
	link("src/../../other/private.txt", "around")
	link("abs", "twice")
	link("circle", "circle")
	link("../app/main.go", "home") // out and in again: not followed
	link(filepath.Join(dir, "main.go"), "own")
	link("src/deep", "short")
	link(".env", "settings")
	for _, p := range []string{"../other/private.txt", "/etc/hosts", filepath.Join(beside, "private.txt"), "src/../../other/private.txt", "abs/private.txt", "rel/private.txt",
		"file", "around", "twice/private.txt", "circle", "home", "..", "src/../..", "main.go\x00", "short/../../../other/private.txt"} {
		for _, call := range []string{"file", "raw"} {
			for _, was := range []string{"", "1"} {
				status, m := get(t, call, "path", p, "open", "1", "was", was)
				if status == 200 || strings.Contains(fmt.Sprint(m), "private words") {
					t.Errorf("%s of %q was=%q: %d %v", call, p, was, status, m)
				}
			}
		}
		_, m := get(t, "files", "path", p)
		if f := m["folders"].([]any)[0].(map[string]any); f["gone"] != true || len(f["entries"].([]any)) > 0 {
			t.Errorf("the folder %q: %v", p, f)
		}
	}
	for _, p := range []string{"own", "short/view.swift", "src/../main.go"} {
		if status, m := get(t, "file", "path", p); status != 200 || m["kind"] != "text" {
			t.Errorf("%s: %d %v", p, status, m)
		}
	}
	_, m := get(t, "files")
	top := m["folders"].([]any)[0]
	for name, out := range map[string]bool{"abs": true, "rel": true, "file": true, "twice": true, "circle": true, "own": false, "short": false} {
		if e := entry(t, top, name); e == nil || (e["out"] == true) != out {
			t.Errorf("%s in the list: %v", name, e)
		}
	}
	if e := entry(t, top, "settings"); e["secret"] != true {
		t.Errorf("a link to .env isn't marked: %v", e)
	}
	if _, m := get(t, "file", "path", "settings"); m["kind"] != "secret" || m["text"] != nil {
		t.Errorf("a link to .env is shown: %v", m)
	}
	if status, _ := callAPI(rpcRequest{Method: "GET", Path: "/api/projects/..%2Fother/files"}); status == 200 {
		t.Error("a project named ../other")
	}
}

func TestFilesPipe(t *testing.T) {
	dir, _ := filesProject(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	done := make(chan int, 1)
	go func() {
		s, _ := callAPI(rpcRequest{Method: "GET", Path: "/api/projects/app/file?path=pipe"})
		done <- s
	}()
	select {
	case s := <-done:
		if s != 400 {
			t.Error(s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("hangs on a pipe")
	}
}

func TestFilesTree(t *testing.T) {
	dir, _ := filesProject(t)
	marked := func(mark string, want ...string) map[string]any {
		t.Helper()
		status, m := get(t, "files", "path", "", "path", "src", "path", "gone")
		if status != 200 || len(m["folders"].([]any)) != 3 {
			t.Fatal(status, m)
		}
		f := m["folders"].([]any)
		var got, names []string
		for _, e := range f[0].(map[string]any)["entries"].([]any) {
			e := e.(map[string]any)
			names = append(names, e["name"].(string))
			if e[mark] == true {
				got = append(got, e["name"].(string))
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, not %v", mark, got, want)
		}
		if i, j := slices.Index(names, "src"), slices.Index(names, ".env"); i > j {
			t.Errorf("folders aren't first: %v", names)
		}
		if f[2].(map[string]any)["gone"] != true {
			t.Errorf("gone: %v", f[2])
		}
		return m
	}
	marked("quiet", "node_modules")
	marked("ignored")
	makeRepo(t, dir)
	marked("quiet", "node_modules")
	m := marked("ignored", "build", ".env", "x.log")
	if entry(t, m["folders"].([]any)[0], ".git") != nil {
		t.Error(".git is shown")
	}
	if _, m := get(t, "files", "path", "build"); entry(t, m["folders"].([]any)[0], "big")["ignored"] != true {
		t.Error("what's in an ignored folder isn't marked", m)
	}
	if _, again := get(t, "files", "path", "", "path", "src", "path", "gone", "rev", m["rev"].(string)); again["same"] != true || again["folders"] != nil {
		t.Errorf("nothing changed: %v", again)
	}
	os.WriteFile(filepath.Join(dir, "src", "new.go"), nil, 0o644)
	if _, again := get(t, "files", "path", "", "path", "src", "path", "gone", "rev", m["rev"].(string)); again["same"] == true {
		t.Error("a new file isn't seen")
	}
}

func TestFilesFind(t *testing.T) {
	dir, _ := filesProject(t)
	for _, git := range []bool{false, true} {
		if git {
			makeRepo(t, dir)
		}
		find := func(q string) (out []string) {
			_, m := get(t, "find", "q", q)
			for _, f := range m["files"].([]any) {
				out = append(out, f.(map[string]any)["path"].(string))
			}
			return out
		}
		if got := find("main"); got[0] != "main.go" || slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "node_modules") }) {
			t.Errorf("git %v: %v", git, got)
		}
		if got := find("ёлка"); len(got) != 1 {
			t.Errorf("git %v: %v", git, got)
		}
		if got := find("deep VIEW"); !slices.Equal(got, []string{"src/deep/view.swift"}) {
			t.Errorf("git %v: %v", git, got)
		}
		if got := find("  "); len(got) != 0 {
			t.Error(got)
		}
	}
}

func TestFileParts(t *testing.T) {
	dir, _ := filesProject(t)
	whole := func(name string) string {
		t.Helper()
		_, m := get(t, "file", "path", name)
		text, _ := m["text"].(string)
		for n := 0; m["next"] != nil; n++ {
			if n > 50 {
				t.Fatal("no end")
			}
			next := fmt.Sprintf("%.0f", m["next"])
			if _, m = get(t, "file", "path", name, "from", next, "rev", m["rev"].(string)); m["changed"] == true {
				t.Fatal("changed")
			}
			text += m["text"].(string)
		}
		return text
	}
	var lines strings.Builder
	for i := range 40_000 {
		fmt.Fprintf(&lines, "строка %d, и ещё слова\n", i)
	}
	for name, text := range map[string]string{"long.txt": lines.String(), "one.txt": strings.Repeat("жук😀", 90_000), "few.txt": "a\nb", "empty.txt": ""} {
		os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
		if got := whole(name); got != text {
			t.Errorf("%s: %d characters of %d", name, len(got), len(text))
		}
	}
	os.WriteFile(filepath.Join(dir, "win.txt"), []byte(strings.Repeat("a\r\n", 200_000)), 0o644)
	if got := whole("win.txt"); got != strings.Repeat("a\n", 200_000) {
		t.Error("ends of lines", len(got))
	}
	_, m := get(t, "file", "path", "long.txt")
	rev := m["rev"].(string)
	if _, m := get(t, "file", "path", "long.txt", "since", rev); m["same"] != true || m["text"] != nil {
		t.Error("the same", m)
	}
	os.WriteFile(filepath.Join(dir, "long.txt"), []byte("short"), 0o644)
	if _, m := get(t, "file", "path", "long.txt", "from", "100", "rev", rev); m["changed"] != true || m["text"] != nil {
		t.Error("another file's part", m)
	}
}

func TestFileKinds(t *testing.T) {
	dir, _ := filesProject(t)
	for name, c := range map[string][2]string{
		"a.pdf": {"%PDF-1.7 ...", "pdf"}, "a.bin": {"ab\x00cd", "binary"}, "a.gif": {"GIF89a\x01\x00\x01\x00\x00\x00\x00;", "picture"},
		"a.svg": {"<svg xmlns='x'/>", "text"}, "wide.txt": {"\xff\xfeh\x00i\x00", "text"}, "old.txt": {"caf\xe9 au lait, and more words after it\n", "text"},
		"prod.env": {"A=1", "secret"}, ".env.local": {"A=1", "secret"}, ".env.example": {"A=1", "text"}, "server.key": {"k", "secret"}, "secrets.yaml": {"k: v", "secret"},
		"secrets.go": {"package a", "text"}, "id_ed25519": {"k", "secret"}, "id_ed25519.pub": {"k", "text"}, ".ssh/config": {"k", "secret"},
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		os.WriteFile(filepath.Join(dir, name), []byte(c[0]), 0o644)
		_, m := get(t, "file", "path", name)
		if m["kind"] != c[1] {
			t.Errorf("%s: %v, not %s", name, m, c[1])
		}
		if c[1] == "secret" {
			if m["text"] != nil || m["data"] != nil {
				t.Errorf("%s told: %v", name, m)
			}
			if _, m := get(t, "file", "path", name, "open", "1"); m["text"] != c[0] {
				t.Errorf("%s asked for apart: %v", name, m)
			}
			if status, _ := get(t, "raw", "path", name); status != 403 {
				t.Errorf("%s passed on: %d", name, status)
			}
		}
	}
	if _, m := get(t, "file", "path", "wide.txt"); m["text"] != "hi" {
		t.Error(m)
	}
}

func TestProjectChanges(t *testing.T) {
	dir, _ := filesProject(t)
	if _, m := get(t, "changes"); m["repos"] != nil {
		t.Error("no git here", m)
	}
	os.WriteFile(filepath.Join(dir, "gone.txt"), []byte("last words\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("a\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("1\n2\n3\n4\n5\n6\n"), 0o644)
	makeRepo(t, dir)
	anew := func() { // what's known is kept for a moment
		askedRepos.Lock()
		clear(askedRepos.of)
		askedRepos.Unlock()
	}
	anew()
	_, m := get(t, "changes")
	repo := m["repos"].([]any)[0].(map[string]any)
	if repo["branch"] == nil || len(repo["files"].([]any)) != 0 {
		t.Errorf("clean: %v", repo)
	}
	if _, m := get(t, "changes", "rev", m["rev"].(string)); m["same"] != true {
		t.Error("the same", m)
	}
	os.Remove(filepath.Join(dir, "gone.txt"))
	os.RemoveAll(filepath.Join(dir, "src", "deep"))
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("1\nnew\n2\n3 changed\n4\n6\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "src", "in index.go"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "src", "новый.go"), []byte("a"), 0o644)
	git(dir, "add", "src/in index.go")
	git(dir, "rm", "--cached", "kept.txt")
	git(dir, "checkout", "--detach")
	anew()
	_, m = get(t, "changes")
	repo = m["repos"].([]any)[0].(map[string]any)
	got := map[string]string{}
	for _, f := range repo["files"].([]any) {
		f := f.(map[string]any)
		got[f["path"].(string)] = f["state"].(string)
	}
	want := map[string]string{"gone.txt": "deleted", "src/deep/view.swift": "deleted", "main.go": "changed", "src/in index.go": "added", "src/новый.go": "added", "kept.txt": "changed"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%v, not %v", got, want)
	}
	if repo["branch"] != nil || len(repo["commit"].(string)) != 7 {
		t.Errorf("on no branch: %v", repo)
	}
	for _, p := range []string{"gone.txt", "src/deep/view.swift"} {
		if status, _ := get(t, "file", "path", p); status != 404 {
			t.Errorf("%s is gone: %d", p, status)
		}
	}
	if _, m := get(t, "file", "path", "gone.txt", "was", "1"); m["text"] != "last words\n" {
		t.Errorf("as it was: %v", m)
	}
	if status, _ := get(t, "file", "path", "never.txt", "was", "1"); status != 404 {
		t.Error(status)
	}
	_, m = get(t, "file", "path", "main.go")
	if s := fmt.Sprint(m["marks"]); s != "[map[from:2 lines:1 state:added] map[from:4 lines:1 state:changed] map[from:5 state:deleted]]" {
		t.Error(s)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "index.lock")); err == nil {
		t.Error("a lock is left")
	}
}

// A project around repositories: each has a branch and changes of its own, and isn't quiet for being left out of the project's git.
func TestProjectChangesAround(t *testing.T) {
	dir, _ := filesProject(t)
	in := filepath.Join(dir, "repos", "site")
	os.MkdirAll(in, 0o755)
	os.WriteFile(filepath.Join(in, "a.txt"), []byte("a\n"), 0o644)
	makeRepo(t, in)
	git(in, "checkout", "-b", "other")
	if err := (aroundList{}).write(dir); err != nil {
		t.Fatal(err)
	}
	makeRepo(t, dir)
	commit(t, dir, ".gitignore", "repos/\n", "leaves them out")
	os.WriteFile(filepath.Join(in, "a.txt"), []byte("b\n"), 0o644)
	_, m := get(t, "changes")
	repos := m["repos"].([]any)
	if len(repos) != 2 {
		t.Fatal(m)
	}
	site := repos[1].(map[string]any)
	if site["path"] != "repos/site" || site["branch"] != "other" || fmt.Sprint(site["files"]) != "[map[path:repos/site/a.txt state:changed]]" {
		t.Error(site)
	}
	_, m = get(t, "files", "path", "", "path", "repos")
	f := m["folders"].([]any)
	if entry(t, f[0], "repos")["ignored"] == true || entry(t, f[1], "site")["ignored"] == true {
		t.Error("left out", f)
	}
	_, m = get(t, "find", "q", "a.txt")
	if s := fmt.Sprint(m["files"]); !strings.Contains(s, "repos/site/a.txt") {
		t.Error(m)
	}
}
