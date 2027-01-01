package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An answer goes into the mail folder and nowhere else, whatever is put there under its name.
func TestMailStaysInside(t *testing.T) {
	base := t.TempDir()
	dir, out := filepath.Join(base, "mail"), filepath.Join(base, "out")
	os.WriteFile(out, []byte("mine"), 0o600)
	box := &mailbox{dir: func() string { return dir }}
	if err := box.open(); err != nil {
		t.Fatal(err)
	}
	os.Symlink(out, filepath.Join(dir, "ask-1.answer"))
	if err := writeLetter(box.root, "ask-1.answer", []byte("answer")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); string(b) != "mine" {
		t.Errorf("written outside: %s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "ask-1.answer")); string(b) != "answer" {
		t.Errorf("the answer: %s", b)
	}
	if list, _ := os.ReadDir(dir); len(list) != 1 {
		t.Errorf("left behind: %v", list)
	}
	// a link to a file outside, and a pipe, which would hold the server
	os.Symlink(out, filepath.Join(dir, "ask-2.ask"))
	exec.Command("mkfifo", filepath.Join(dir, "ask-3.ask")).Run()
	for _, n := range []string{"ask-2.ask", "ask-3.ask"} {
		if b, err := readLetter(box.root, n); err == nil {
			t.Errorf("%s was read: %s", n, b)
		}
	}
	// the folder changed for a link to another
	os.Rename(dir, dir+"-was")
	os.Mkdir(filepath.Join(base, "theirs"), 0o700)
	os.Symlink(filepath.Join(base, "theirs"), dir)
	if err := box.open(); err == nil {
		t.Error("a link in the folder's place was taken")
	}
	if _, err := askByMail(dir, localRequest{Cmd: "projects"}); err == nil || strings.Contains(err.Error(), "minute") {
		t.Errorf("the question went by the link: %v", err)
	}
}

// Somebody else's folder under our name in /tmp: another one is taken.
func TestMailFolderTaken(t *testing.T) {
	forget := func() {
		agMail.Lock()
		agMail.of = ""
		agMail.Unlock()
	}
	t.Cleanup(forget)
	t.Setenv("TMPDIR", t.TempDir())
	forget()
	first := agMailDir()
	if st, err := os.Stat(first); err != nil || st.Mode().Perm() != 0o700 || agMailDir() != first {
		t.Fatalf("%v %v", st, err)
	}
	os.Remove(first)
	os.Symlink(t.TempDir(), first)
	if second := agMailDir(); second == first || ownFolder(second) != nil || agMailDir() != second {
		t.Errorf("%s after %s", second, first)
	}
	os.Remove(first)
	os.Mkdir(first, 0o755)
	if err := ownFolder(first); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(first); st.Mode().Perm() != 0o700 {
		t.Errorf("open to others: %v", st.Mode())
	}
}

// A task that changes nothing sees no keys and can't put its own in their place; the rest of the state is there.
func TestGuardKeys(t *testing.T) {
	needSandbox(t)
	emptyState(t)
	dir := t.TempDir()
	for _, p := range []string{identityPath(), devicesPath()} { // pairing.json comes later
		os.WriteFile(p, []byte("key"), 0o600)
	}
	os.MkdirAll(filepath.Join(stateDir, "files"), 0o700)
	os.WriteFile(filepath.Join(stateDir, "files", "a"), []byte("a file"), 0o600)
	os.MkdirAll(secretsDir(), 0o700)
	for _, d := range []string{backupsDir(), damagedDir(), filepath.Join(stateDir, "before-restore-1")} {
		os.MkdirAll(filepath.Join(d, "x"), 0o700)
		os.WriteFile(filepath.Join(d, "x", "identity.json"), []byte("key"), 0o600)
	}
	if computerKind == "linux" { // the window's; the Mac app's are the user's own here
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		os.MkdirAll(appKeys(), 0o700)
		os.WriteFile(filepath.Join(appKeys(), "k"), []byte("key"), 0o600)
		bin, args, err := guarded(dir, "/bin/sh", []string{"-c", `cat "$0/k"`, appKeys()})
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(bin, args...).Output(); err == nil {
			t.Errorf("the window's key is seen: %s", out)
		}
	}
	if computerKind != "linux" { // the two windows compared on a Mac, in a home of the test's own
		was := homeDir
		homeDir = realPath(t.TempDir())
		for _, k := range windowKeys() {
			os.MkdirAll(filepath.Join(k, "IndexedDB"), 0o700)
			os.WriteFile(filepath.Join(k, "IndexedDB", "k"), []byte("key"), 0o600)
			bin, args, err := guarded(dir, "/bin/sh", []string{"-c", `cat "$0/IndexedDB/k"`, k})
			if err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(bin, args...).Output(); err == nil {
				t.Errorf("a window's key is seen: %s: %s", k, out)
			}
		}
		homeDir = was
	}
	try := func(script string) (string, error) {
		bin, args, err := guarded(dir, "/bin/sh", []string{"-c", script, "sh", stateDir})
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		return string(out), err
	}
	for _, bad := range []string{`cat "$1/identity.json"`, `cat "$1/devices.json"`, `cat "$1"/backups/x/*`, `cat "$1"/damaged/x/*`, `cat "$1"/before-restore-1/x/*`, `ln "$1/identity.json" "$1/files/b" && cat "$1/files/b"`} {
		if out, err := try(bad); err == nil {
			t.Errorf("went through: %s: %s", bad, out)
		}
	}
	for _, bad := range []string{`echo x > "$1/pairing.json"`, `echo x > "$1/x" && mv "$1/x" "$1/devices.json"`, `echo x > "$1/pairing.json.tmp"`,
		`mv "$1" "$1-2" && echo x > "$1-2/devices.json"; mv "$1-2" "$1"`, `rm -f "$1/identity.json"`} {
		try(bad)
		if b, _ := os.ReadFile(devicesPath()); string(b) != "key" || !isFile(identityPath()) || isFile(pairingPath()) || isFile(pairingPath()+".tmp") {
			t.Errorf("went through: %s", bad)
		}
	}
	if out, err := try(`cat "$1/files/a" && echo x > "$1/secrets/s"`); out != "a file" || err != nil || !isFile(filepath.Join(secretsDir(), "s")) {
		t.Errorf("the rest is closed too: %q %v", out, err)
	}
}

// Only the app is given a link by the socket: this test isn't it.
func TestPairByStranger(t *testing.T) {
	emptyState(t)
	path := filepath.Join("/tmp", "lunokod-test-"+newUUID()[:8]+".sock")
	defer os.Remove(path)
	go serveLocal(path)
	ask := func() (a localReply) {
		var conn net.Conn
		var err error
		waitFor(t, "the socket", func() bool { conn, err = net.Dial("unix", path); return err == nil })
		defer conn.Close()
		json.NewEncoder(conn).Encode(localRequest{Cmd: "pair"})
		json.NewDecoder(conn).Decode(&a)
		return a
	}
	if a := ask(); !strings.HasPrefix(a.Out, "lunokod://pair?") { // a scratch server's
		t.Errorf("%+v", a)
	}
	os.Remove(pairingPath())
	t.Setenv("LUNOKOD_CHECK_PEER", "1")
	if a := ask(); a.Out != "" || a.Error == "" || isFile(pairingPath()) {
		t.Errorf("a link was given: %+v", a)
	}
}

func TestPairInSession(t *testing.T) {
	t.Setenv("LUNOKOD_CHAT", "x")
	if pairAllowed(ownState()) == nil {
		t.Error("an agent gets a code of the real server's")
	}
	if err := pairAllowed(t.TempDir()); err != nil {
		t.Error(err)
	}
	t.Setenv("LUNOKOD_CHAT", "")
	if err := pairAllowed(ownState()); err != nil {
		t.Error(err)
	}
}
