package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func oldFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func oldReads(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Errorf("%s: %q, %v, want %q", path, data, err, want)
	}
}

// Wherever a move is cut off, both paths lead to the files at once or after the next start, and a second one changes nothing.
func TestMoveWhole(t *testing.T) {
	dir := realPath(t.TempDir())
	old, now := filepath.Join(dir, "old thing"), filepath.Join(dir, "new thing")
	if did, err := moveWhole(old, now); did || err != nil || there(now) {
		t.Fatalf("nothing to move: %v %v", did, err)
	}
	oldFile(t, filepath.Join(old, "in", "a.json"), "a")
	for name, before := range map[string]func(){
		"at once":              func() {},
		"the link was made":    func() { os.Symlink(now, now) },
		"an empty folder":      func() { os.Mkdir(now, 0o755) },
		"gone back to the old": func() { os.Remove(old); os.Rename(now, old); os.Symlink(now, now) },
	} {
		if moved(old) {
			os.Remove(old)
			if err := os.Rename(now, old); err != nil {
				t.Fatal(name, err)
			}
			if name == "gone back to the old" {
				before = func() {}
			}
		}
		before()
		if placeNow(now, old) != old {
			t.Errorf("%s: it's taken for moved", name)
		}
		if did, err := moveWhole(old, now); !did || err != nil {
			t.Fatalf("%s: %v %v", name, did, err)
		}
		oldReads(t, filepath.Join(old, "in", "a.json"), "a")
		oldReads(t, filepath.Join(now, "in", "a.json"), "a")
		if fi, _ := os.Lstat(now); !fi.IsDir() || !moved(old) || placeNow(now, old) != now {
			t.Errorf("%s: %v", name, fi)
		}
		if did, err := moveWhole(old, now); did || err != nil {
			t.Errorf("%s, again: %v %v", name, did, err)
		}
	}
	// Somebody's files at the new path: neither is touched.
	a, b := filepath.Join(dir, "x"), filepath.Join(dir, "y")
	oldFile(t, filepath.Join(a, "1"), "one")
	oldFile(t, filepath.Join(b, "2"), "two")
	if did, err := moveWhole(a, b); did || err == nil {
		t.Errorf("over somebody's: %v %v", did, err)
	}
	oldReads(t, filepath.Join(a, "1"), "one")
	oldReads(t, filepath.Join(b, "2"), "two")
}

func TestOldVariables(t *testing.T) {
	for _, n := range []string{"LUNOKOD_T1", "LUNOKOD_T2", "LUNOKOD_T3"} {
		t.Setenv(n, "")
		os.Unsetenv(n)
	}
	t.Setenv("HEGEMON_T1", "h")
	t.Setenv("TOWER_T2", "t")
	t.Setenv("HEGEMON_T3", "old")
	t.Setenv("LUNOKOD_T3", "new")
	adoptEnv()
	if a, b, c := os.Getenv("LUNOKOD_T1"), os.Getenv("LUNOKOD_T2"), os.Getenv("LUNOKOD_T3"); a != "h" || b != "t" || c != "new" {
		t.Errorf("%q %q %q", a, b, c)
	}
	unsetEnv("LUNOKOD_T1")
	if os.Getenv("HEGEMON_T1")+os.Getenv("LUNOKOD_T1") != "" {
		t.Error("it's still there under a name")
	}
	if got := bothNames([]string{"A=1", "LUNOKOD_CHAT=x=y"}); !slices.Equal(got, []string{"A=1", "LUNOKOD_CHAT=x=y", "HEGEMON_CHAT=x=y", "LUNOKOD_BOTH=1"}) {
		t.Error(got)
	}
	t.Setenv("LUNOKOD_BOTH", "1")
	t.Setenv("LUNOKOD_SOCKET", "")
	os.Unsetenv("LUNOKOD_SOCKET")
	t.Setenv("HEGEMON_SOCKET", "the real one's")
	t.Setenv("LUNOKOD_T4", "")
	os.Unsetenv("LUNOKOD_T4")
	t.Setenv("HEGEMON_T4", "h")
	if adoptEnv(); os.Getenv("LUNOKOD_SOCKET") != "" || os.Getenv("LUNOKOD_T4") != "h" {
		t.Error("what a script has taken away from a session's variables came back, or what it set is lost")
	}
}

// The copies: git in them works by the new path, Claude finds its conversations, the old paths lead there.
func TestSettleFolders(t *testing.T) {
	emptyState(t)
	home := homeDir
	homeDir = realPath(t.TempDir())
	defer func() { homeDir = home }()
	git := func(dir string, a ...string) string {
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=x", "-c", "user.email=x@localhost"}, a...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	main, was, now := filepath.Join(homeDir, "Dev", "shop"), filepath.Join(homeDir, ".hegemon"), filepath.Join(homeDir, ".lunokod")
	oldFile(t, filepath.Join(main, "a"), "a")
	git(main, "init", "-q")
	git(main, "add", ".")
	git(main, "commit", "-qm", "a")
	old := filepath.Join(was, "copies", "shop-1")
	git(main, "worktree", "add", "-q", old)
	oldFile(t, filepath.Join(main, ".git", "worktrees", "shop-1", "hegemon-used"), "")
	talk := filepath.Join(homeDir, ".claude", "projects")
	oldFile(t, filepath.Join(talk, claudeEncoded(old), "s.jsonl"), "said")
	oldFile(t, filepath.Join(talk, claudeEncoded(main), "m.jsonl"), "main's")
	if did, err := moveWhole(was, now); !did || err != nil {
		t.Fatal(did, err)
	}
	for range 2 {
		settleFolders()
		d := filepath.Join(now, "copies", "shop-1")
		if got := git(d, "status", "--porcelain"); got != "" {
			t.Error(got)
		}
		if got := git(main, "worktree", "list", "--porcelain"); !strings.Contains(got, "worktree "+d) || strings.Contains(got, "prunable") {
			t.Error(got)
		}
		if !isFile(filepath.Join(main, ".git", "worktrees", "shop-1", "lunokod-used")) {
			t.Error("when it was used is forgotten")
		}
		oldReads(t, filepath.Join(talk, claudeEncoded(d), "s.jsonl"), "said")
		oldReads(t, filepath.Join(talk, claudeEncoded(main), "m.jsonl"), "main's")
	}
}

func TestRenameProgram(t *testing.T) {
	dir := realPath(t.TempDir())
	old, now := filepath.Join(dir, "hegemon"), filepath.Join(dir, "lunokod")
	oldFile(t, old, "program")
	oldFile(t, oldProgram(old), "before")
	os.Symlink("/x/share/lunokod/current/lunokod", now) // the window's, on Linux
	for range 2 {
		if got, err := renameProgram(old); got != now || err != nil {
			t.Fatal(got, err)
		}
		oldReads(t, old, "program")
		oldReads(t, now, "program")
		oldReads(t, oldProgram(now), "before")
		if to, _ := os.Readlink(old); to != "lunokod" {
			t.Errorf("the old name leads to %q", to)
		}
		if to, _ := os.Readlink(now + "-window"); to != "/x/share/lunokod/current/lunokod" {
			t.Errorf("the window's command: %q", to)
		}
	}
	other := filepath.Join(dir, "else")
	oldFile(t, other, "x")
	if got, err := renameProgram(other); got != other || err != nil {
		t.Error(got, err)
	}
}

// The word of the command as the agents and the user's scripts may write it.
func TestOursByEitherName(t *testing.T) {
	for w, want := range map[string]bool{"lunokod": true, "hegemon": true, "tower": false, "lunokod-window": false, "": false} {
		if ours(w) != want {
			t.Error(w)
		}
	}
}

// After an uninstall: the links that lead to nothing go, one that still leads somewhere stays, and so does what's no link.
func TestDropOldLinks(t *testing.T) {
	emptyState(t)
	home := homeDir
	homeDir = realPath(t.TempDir())
	defer func() { homeDir = home }()
	bin := filepath.Join(homeDir, "bin")
	os.MkdirAll(filepath.Join(homeDir, ".config", nowWord), 0o755)
	os.MkdirAll(bin, 0o755)
	os.Symlink(filepath.Join(homeDir, ".config", nowWord), filepath.Join(homeDir, ".config", oldWord))
	os.Symlink(filepath.Join(homeDir, "."+nowWord), filepath.Join(homeDir, "."+oldWord))
	os.Symlink(nowWord, filepath.Join(bin, oldWord))
	os.Symlink(oldWord, filepath.Join(bin, "tower"))
	dropOldLinks(bin)
	for p, want := range map[string]bool{filepath.Join(homeDir, ".config", oldWord): true, filepath.Join(homeDir, "."+oldWord): false, filepath.Join(bin, oldWord): false, filepath.Join(bin, "tower"): false} {
		if _, err := os.Lstat(p); (err == nil) != want {
			t.Errorf("%s: there %v, want %v", p, err == nil, want)
		}
	}
}
