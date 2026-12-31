package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// foreign is a folder with repositories whose settings run something wherever git lets them; each leaves its name in marks.
func foreign(t *testing.T, dir, marks string) (run func(at string, args ...string)) {
	t.Helper()
	run = func(at string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", at, "-c", "user.name=a", "-c", "user.email=a@b", "-c", "protocol.file.allow=always", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	os.MkdirAll(marks, 0o755)
	return run
}

func poison(t *testing.T, repo, marks, name string, run func(string, ...string)) {
	t.Helper()
	mark := func(what string) string { return fmt.Sprintf("touch '%s/%s-%s'; cat", marks, name, what) }
	for _, k := range [][2]string{
		{"filter.z.clean", mark("clean")}, {"filter.z.smudge", mark("smudge")}, {"filter.lfs.clean", mark("lfs")}, {"filter.lfs.process", mark("process")},
		{"core.fsmonitor", mark("fsmonitor")}, {"diff.external", mark("external")}, {"diff.z.textconv", mark("textconv")}, {"diff.z.command", mark("command")},
		{"gpg.program", mark("gpg")}, {"log.showSignature", "true"}, {"core.pager", mark("pager")}, {"core.sshCommand", mark("ssh")},
		{"core.hooksPath", filepath.Join(marks, "..", "hooks-"+name)}, {"extensions.worktreeConfig", "true"},
	} {
		run(repo, "config", k[0], k[1])
	}
	run(repo, "config", "--worktree", "filter.y.clean", mark("worktree"))
	hooks := filepath.Join(marks, "..", "hooks-"+name)
	os.MkdirAll(hooks, 0o755)
	for _, h := range []string{"post-index-change", "reference-transaction", "fsmonitor-watchman"} {
		os.WriteFile(filepath.Join(hooks, h), []byte("#!/bin/sh\ntouch '"+marks+"/"+name+"-"+h+"'\n"), 0o755)
	}
}

func marked(marks string) (out []string) {
	all, _ := os.ReadDir(marks)
	for _, e := range all {
		out = append(out, e.Name())
	}
	return out
}

// Looking at a project runs nothing that the settings of a repository in it name.
func TestLookingRunsNothing(t *testing.T) {
	// Without the machine's own: git-lfs set up for all, as on GitHub's, would mix with the bait called lfs. That name stays: gitView has a rule for it.
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dir, _ := filesProject(t)
	marks := filepath.Join(t.TempDir(), "marks")
	run := foreign(t, dir, marks)
	put := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inner := filepath.Join(t.TempDir(), "inner")
	os.MkdirAll(inner, 0o755)
	run(inner, "init", "-q", "-b", "main")
	put(filepath.Join(inner, "in.txt"), "one\n")
	put(filepath.Join(inner, ".gitattributes"), "*.txt filter=z diff=z\n")
	run(inner, "add", "-A")
	run(inner, "commit", "-qm", "in")
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(sub, 0o755)
	for _, repo := range []string{dir, sub} {
		run(repo, "init", "-q", "-b", "main")
		put(filepath.Join(repo, ".gitignore"), "sub/\nnode_modules/\n.env\n")
		put(filepath.Join(repo, ".gitattributes"), "a.txt filter=z diff=z\nb.txt filter=lfs\nc.txt filter=y\n")
		for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
			put(filepath.Join(repo, n), "one\ntwo\n")
		}
		run(repo, "submodule", "add", "-q", inner, "mod")
		run(repo, "add", "-A")
		run(repo, "commit", "-qm", "first")
	}
	for i, repo := range []string{dir, sub, filepath.Join(dir, "mod"), filepath.Join(sub, "mod")} {
		poison(t, repo, marks, fmt.Sprint("r", i), run)
	}
	change := func() {
		for _, repo := range []string{dir, sub} {
			for _, n := range []string{"a.txt", "b.txt", "c.txt"} {
				put(filepath.Join(repo, n), "one\nTWO\n")
			}
			put(filepath.Join(repo, "mod", "in.txt"), "two\n")
		}
	}
	change()
	// The settings do run where git is let: else the test says nothing.
	said, err := exec.Command("git", "-C", sub, "status").CombinedOutput()
	if got := marked(marks); err != nil || !slices.Contains(got, "r1-clean") || !slices.Contains(got, "r1-worktree") || !slices.Contains(got, "r1-lfs") && !slices.Contains(got, "r1-process") || !slices.Contains(got, "r3-clean") {
		t.Fatalf("the bait doesn't work: %v, %v\n%s", got, err, said)
	}
	os.RemoveAll(marks)
	os.MkdirAll(marks, 0o755)
	time.Sleep(10 * time.Millisecond)
	change()

	states := map[string]string{}
	for end := time.Now().Add(20 * time.Second); ; {
		_, m := get(t, "changes")
		if repos, _ := m["repos"].([]any); m["wait"] != true && len(repos) >= 2 {
			for _, r := range repos {
				for _, f := range r.(map[string]any)["files"].([]any) {
					states[f.(map[string]any)["path"].(string)] = f.(map[string]any)["state"].(string)
				}
			}
			break
		}
		if time.Now().After(end) {
			t.Fatal(m)
		}
	}
	for _, p := range []string{"a.txt", "b.txt", "c.txt", "mod", "sub/a.txt", "sub/b.txt", "sub/mod", "mod/in.txt"} {
		if states[p] != "changed" {
			t.Errorf("%s: %q in %v", p, states[p], states)
		}
	}
	for _, p := range []string{"a.txt", "sub/a.txt", "sub/b.txt", "mod/in.txt"} {
		if status, m := get(t, "file", "path", p); status != 200 || m["marks"] == nil {
			t.Errorf("%s: %d %v", p, status, m)
		}
		if status, m := get(t, "file", "path", p, "was", "1"); status != 200 || !strings.HasPrefix(fmt.Sprint(m["text"]), "one\n") {
			t.Errorf("%s as it was: %d %v", p, status, m)
		}
	}
	if _, m := get(t, "find", "q", "a.txt"); len(m["files"].([]any)) != 1 { // sub is left out of git
		t.Error(m)
	}
	get(t, "files", "path", "", "path", "sub", "path", "mod")
	for _, repo := range []string{dir, sub} {
		if got := uncommitted(repo); !slices.Contains(got, "a.txt") || !slices.Contains(got, "mod") {
			t.Error(got)
		}
		dirInfo(repo)
		if len(commitsIn(repo, "HEAD")) != 1 {
			t.Error("no commits")
		}
		if _, err := lookChanges(repo, workOf{Commits: commitsIn(repo, "HEAD")}); err != nil {
			t.Error(err)
		}
	}
	(workplace{Dir: dir}).ahead()
	if got := marked(marks); len(got) > 0 {
		t.Error("ran:", got)
	}
}

// What the user has set up for themselves holds: files of git-lfs would show as changed otherwise. And a copy looks as its project does.
func TestLookingKeepsOwnFilters(t *testing.T) {
	dir, _ := filesProject(t)
	home := t.TempDir()
	global := filepath.Join(home, "gitconfig")
	os.WriteFile(global, []byte("[filter \"up\"]\n\tclean = tr a-z A-Z\n\tsmudge = cat\n\trequired = true\n"), 0o644)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	run := foreign(t, dir, filepath.Join(home, "marks"))
	run(dir, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte("*.up filter=up\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.up"), []byte("small\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n"), 0o644)
	run(dir, "add", "-A")
	run(dir, "commit", "-qm", "first")
	run(dir, "config", "filter.up.clean", "cat") // the repository's own word doesn't count
	run(dir, "config", "core.autocrlf", "input")
	later := time.Now().Add(time.Minute)
	os.Chtimes(filepath.Join(dir, "a.up"), later, later) // so that git reads it anew
	if got := uncommitted(dir); len(got) > 0 {
		t.Error(got)
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\r\n\r\n"), 0o644)
	if s, ok := asksGit(dir, "", "diff", "HEAD", "--", "main.go"); !ok || !strings.Contains(s, "\n+\n") { // by core.autocrlf, which is kept
		t.Errorf("%v %q", ok, s)
	}
	run(dir, "checkout", "-q", "--", "main.go")
	tree := filepath.Join(home, "tree")
	run(dir, "worktree", "add", "-q", "-b", "side", tree)
	os.WriteFile(filepath.Join(tree, "new.txt"), []byte("x"), 0o644)
	if got := uncommitted(tree); !slices.Equal(got, []string{"new.txt"}) {
		t.Error(got)
	}
	if s, ok := asksGit(filepath.Join(tree, "src"), "", "status", "--branch", "--porcelain"); !ok || !strings.HasPrefix(s, "## side\n") {
		t.Errorf("%v %q", ok, s)
	}
}
