package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type changesRig struct {
	t    *testing.T
	dir  string
	c    *Chat
	repo string // in the project
}

func newChangesRig(t *testing.T) *changesRig {
	filesProject(t)
	r := &changesRig{t: t, dir: filepath.Join(cfg.ProjectsDir, "app"), repo: "."}
	os.WriteFile(filepath.Join(r.dir, ".gitignore"), []byte("node_modules\nrepos\n"), 0o644)
	r.git("init", "-q", "-b", "main")
	r.c = &Chat{meta: ChatMeta{ID: "cccccccc-1111-4222-8333-444444444444", Project: "app"}}
	chatsMu.Lock()
	chats[r.c.meta.ID] = r.c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, r.c.meta.ID); chatsMu.Unlock() })
	return r
}

func (r *changesRig) git(args ...string) string {
	r.t.Helper()
	out, err := git(filepath.Join(r.dir, r.repo), append([]string{"-c", "user.name=T", "-c", "user.email=t@localhost"}, args...)...)
	if err != nil {
		r.t.Fatal(err)
	}
	return out
}

func (r *changesRig) put(path, text string) {
	r.t.Helper()
	path = filepath.Join(r.dir, r.repo, path)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// commit is all that's there now, committed.
func (r *changesRig) commit() Commit {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "x")
	return Commit{Hash: r.git("rev-parse", "--short", "HEAD"), Subject: "x"}
}

func (r *changesRig) task(runs ...TaskRun) {
	r.c.doneTodos = []Todo{{ID: "A", Key: "hgm-aaaaaa", Text: "a", Done: 1, Runs: runs}}
}

func (r *changesRig) ask(what string, q ...string) (int, map[string]any) {
	r.t.Helper()
	v := url.Values{"todo": {"A"}}
	for i := 0; i+1 < len(q); i += 2 {
		v.Set(q[i], q[i+1])
	}
	status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/chats/" + r.c.meta.ID + "/" + what + "?" + v.Encode()})
	return status, asMap(r.t, body)
}

// files is each part as "repo@branch: M main.go +1-0, ...".
func (r *changesRig) files() string {
	r.t.Helper()
	status, m := r.ask("taskchanges")
	if status != 200 {
		r.t.Fatal(status, m)
	}
	var out []string
	num := func(v any) int { n, _ := v.(float64); return int(n) }
	str := func(v any) string { s, _ := v.(string); return s }
	for _, p := range m["parts"].([]any) {
		p := p.(map[string]any)
		var fs []string
		for _, f := range p["files"].([]any) {
			f := f.(map[string]any)
			s := fmt.Sprintf("%s %s +%d-%d", str(f["state"])[:1], f["path"], num(f["add"]), num(f["del"]))
			if f["secret"] == true {
				s += " key"
			}
			fs = append(fs, s)
		}
		s := str(p["repo"]) + "@" + str(p["branch"]) + ": " + strings.Join(fs, ", ")
		if n := num(p["gone"]); n > 0 {
			s += fmt.Sprintf(" gone %d", n)
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

func wentOn(path string, latestFirst ...Commit) TaskRun {
	return TaskRun{Started: 1, Ended: 2, How: "done", Repos: []RepoMark{{Path: path, Branch: "main", Commits: latestFirst}}}
}

func (r *changesRig) wantFiles(want string) {
	r.t.Helper()
	if got := r.files(); got != want {
		r.t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func (r *changesRig) wantText(want string, q ...string) {
	r.t.Helper()
	if _, m := r.ask("taskfile", q...); m["text"] != want {
		r.t.Fatalf("got\n%v\nwant\n%s", m, want)
	}
}

// Only the task's own, with others' commits before, between and after.
func TestTaskChanges(t *testing.T) {
	r := newChangesRig(t)
	r.put("a.txt", "1\n2\n3\n")
	r.put("both.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
	r.put("old.txt", "x\ny\n")
	r.put("back.txt", "as it was\n")
	first := r.commit()
	r.put("a.txt", "1\ntwo\n3\n")
	r.put("both.txt", "one\n2\n3\n4\n5\n6\n7\n8\n9\n")
	r.put("[new].txt", "n\n")
	r.put("n.txt", "not to be here\n")
	r.put("back.txt", "another\n")
	r.put("brief.txt", "for a moment\n")
	r.put(".env", "TOKEN=xyz\n")
	c1 := r.commit()
	os.Remove(filepath.Join(r.dir, "old.txt"))
	os.Remove(filepath.Join(r.dir, "brief.txt"))
	r.put("a.txt", "1\ntwo\nthree\n")
	r.put("back.txt", "as it was\n")
	c2 := r.commit()
	r.put("both.txt", "one\n2\n3\n4\nFIVE\n6\n7\n8\n9\n") // another's
	r.put("theirs.txt", "t\n")
	r.commit()
	r.put("both.txt", "one\n2\n3\n4\nFIVE\n6\n7\n8\nnine\n")
	r.put("a.txt", "one\ntwo\nthree\n")
	os.Chmod(filepath.Join(r.dir, "main.go"), 0o755)
	c3 := r.commit()
	r.put("a.txt", "all of it anew\n") // and another's after
	r.commit()

	r.task(wentOn(".", c2, c1), wentOn(".", c3))
	r.wantFiles("@: c .env +1-1 key, a [new].txt +1-0, c a.txt +3-3, c both.txt +2-2, c main.go +0-0, a n.txt +1-0, d old.txt +0-2")
	r.wantText("@@ -1,3 +1,3 @@\n-1\n-2\n-3\n+one\n+two\n+three\n", "path", "a.txt")
	r.wantText("@@ -1,4 +1,4 @@\n-1\n+one\n 2\n 3\n 4\n=\n@@ -6,4 +6,4 @@ FIVE\n 6\n 7\n 8\n-9\n+nine\n", "path", "both.txt")
	r.wantText("@@ -0,0 +1 @@\n+n\n", "path", "[new].txt")
	r.wantText("@@ -1,2 +0,0 @@\n-x\n-y\n", "path", "old.txt")
	if _, m := r.ask("taskfile", "path", "main.go"); m["runs"] != true || m["text"] != nil || m["kind"] != "text" {
		t.Fatal(m)
	}
	if _, m := r.ask("taskfile", "path", ".env"); m["kind"] != "secret" || len(m) != 1 {
		t.Fatal(m)
	}
	r.wantText("@@ -1 +1 @@\n-TOKEN=abc\n+TOKEN=xyz\n", "path", ".env", "open", "1")
	for _, p := range []string{"theirs.txt", "back.txt", "../other/private.txt", "", "-p"} {
		if status, m := r.ask("taskfile", "path", p); status != 404 {
			t.Fatal(p, status, m)
		}
	}
	// The very first commit, and one git no longer has.
	r.task(wentOn(".", Commit{Hash: "deadbee"}, first))
	if got := r.files(); !strings.Contains(got, "a old.txt +2-0") || !strings.HasSuffix(got, "gone 1") {
		t.Fatal(got)
	}
	r.task(TaskRun{Started: 1, Ended: 2})
	r.wantFiles("")
	if status, _ := r.ask("taskchanges", "todo", "B"); status != 404 {
		t.Fatal(status)
	}
}

// Work that stays on a branch of a repository the project lies around, and one whose folder is gone.
func TestTaskChangesOnBranch(t *testing.T) {
	r := newChangesRig(t)
	r.put("notes.md", "one\n")
	r.commit()
	r.put("notes.md", "two\n")
	own := r.commit()
	os.MkdirAll(filepath.Join(r.dir, "repos", "site"), 0o755)
	r.repo = "repos/site"
	r.git("init", "-q", "-b", "develop")
	r.put("index.html", "<p>hi</p>\n")
	r.commit()
	r.git("switch", "-q", "-c", "hgm-aaaaaa")
	r.put("index.html", "<p>hello</p>\n")
	c := r.commit()
	r.git("switch", "-q", "develop")
	r.put("index.html", "<p>theirs</p>\n")
	r.commit()
	go1 := wentOn(".", own)
	go1.Repos = append(go1.Repos, RepoMark{Path: "repos/site", Copy: 1, Branch: "develop", Unfinished: []BranchWork{{Name: "hgm-aaaaaa", Commits: []Commit{c}}}},
		RepoMark{Path: "repos/none", Branch: "main", Commits: []Commit{c}})
	r.task(go1)
	r.wantFiles("@: c notes.md +1-1; repos/none@:  gone 1; repos/site@hgm-aaaaaa: c index.html +1-1")
	r.wantText("@@ -1 +1 @@\n-<p>hi</p>\n+<p>hello</p>\n", "repo", "repos/site", "branch", "hgm-aaaaaa", "path", "index.html")
	if status, _ := r.ask("taskfile", "repo", "repos/site", "path", "index.html"); status != 404 {
		t.Fatal(status)
	}
}

// What isn't text, and a change too long for one answer.
func TestTaskChangesKinds(t *testing.T) {
	r := newChangesRig(t)
	r.commit()
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 40)
	r.put("data.bin", strings.Repeat("\x00\x01", 40))
	r.put("p.png", png)
	r.put("empty.txt", "")
	r.put("huge.txt", strings.Repeat("0123456789abcde\n", blobMost/16+1))
	var long strings.Builder
	for i := range 40000 {
		fmt.Fprintf(&long, "ёлка %d\n", i)
	}
	r.put("long.txt", long.String())
	r.task(wentOn(".", r.commit()))
	for path, kind := range map[string]string{"data.bin": "binary", "p.png": "picture", "empty.txt": "text", "huge.txt": "big"} {
		if _, m := r.ask("taskfile", "path", path); m["kind"] != kind || m["text"] != nil {
			t.Fatal(path, m)
		}
	}
	if _, m := r.ask("taskfile", "path", "p.png", "side", "new"); m["data"] == nil {
		t.Fatal(m)
	}
	if status, _ := r.ask("taskfile", "path", "p.png", "side", "old"); status != 400 {
		t.Fatal(status)
	}
	_, m := r.ask("taskfile", "path", "long.txt")
	rev, text, parts := m["rev"].(string), m["text"].(string), 1
	for m["next"] != nil {
		_, m = r.ask("taskfile", "path", "long.txt", "from", fmt.Sprintf("%.0f", m["next"]), "rev", rev)
		text += m["text"].(string)
		parts++
	}
	if want := "@@ -0,0 +1,40000 @@\n+" + strings.TrimSuffix(strings.ReplaceAll(long.String(), "\n", "\n+"), "+"); text != want || parts < 2 {
		t.Fatal(parts, len(text), len(want))
	}
	if _, m := r.ask("taskfile", "path", "long.txt", "from", "100", "rev", "x"); m["changed"] != true || m["text"] != nil {
		t.Fatal(m)
	}
}
