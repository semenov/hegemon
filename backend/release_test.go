package main

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// script is a stand-in for a program of ours that says what version it is.
func script(says string) []byte { return []byte("#!/bin/sh\necho '" + says + "'\n") }

// fakeReleases serves /dl/ with one release in it, signed with a key this program then trusts. Change files to break it.
func fakeReleases(t *testing.T, ver string, program []byte) map[string][]byte {
	pub, priv, _ := ed25519.GenerateKey(nil)
	files := map[string][]byte{}
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	w.Write(program)
	w.Close()
	files[programFile()] = z.Bytes()
	files[releaseFile] = fmt.Appendf(nil, "lunokod %s 2026-12-24 abc\n%x  %s\n", ver, sha256.Sum256(z.Bytes()), programFile())
	files[releaseFile+".sig"] = []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, files[releaseFile])))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if data, ok := files[filepath.Base(r.URL.Path)]; ok {
			w.Write(data)
			return
		}
		http.NotFound(w, r)
	}))
	conf()
	wasRelay, wasKey, wasVersion := cfg.Relay, releaseKey, version
	cfg.Relay, releaseKey = strings.Replace(srv.URL, "http", "ws", 1), base64.StdEncoding.EncodeToString(pub)
	t.Cleanup(func() {
		srv.Close()
		cfg.Relay, releaseKey, version = wasRelay, wasKey, wasVersion
		noteNewer("", "")
		os.Remove(badReleasePath())
	})
	return files
}

func installedAs(t *testing.T, says string) string {
	path := filepath.Join(t.TempDir(), "lunokod")
	if err := os.WriteFile(path, script(says), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNewer(t *testing.T) {
	for _, c := range [][2]string{{"0.1.1", "0.1.0"}, {"0.10.0", "0.9.9"}, {"1.0.0", "0.99.99"}} {
		if !newer(c[0], c[1]) || newer(c[1], c[0]) || newer(c[0], c[0]) {
			t.Error(c)
		}
	}
}

func TestReleaseKey(t *testing.T) {
	if k, err := base64.StdEncoding.DecodeString(releaseKey); err != nil || len(k) != ed25519.PublicKeySize {
		t.Fatal("no key to check releases with")
	}
}

func TestUpgrade(t *testing.T) {
	files := fakeReleases(t, "0.2.0", script("lunokod 0.2.0"))
	version = "0.1.0"
	path := installedAs(t, "lunokod 0.1.0")

	refused := func(string) error { return errors.New("it reads only 1 of 2 chats") }
	if _, err := upgrade(path, refused); err == nil || programVersion(path) != "0.1.0" {
		t.Fatalf("a version that fails its trial was installed: %v", err)
	}
	if v, why := newerNow(); v != "0.2.0" || !strings.Contains(why, "chats") {
		t.Fatalf("the app isn't told: %q %q", v, why)
	}
	if v, err := upgrade(path, nil); v != "0.2.0" || err != nil {
		t.Fatal(v, err)
	}
	if programVersion(path) != "0.2.0" || programVersion(oldProgram(path)) != "0.1.0" {
		t.Fatal("not in place, or the old one isn't kept")
	}
	if v, err := upgrade(path, nil); v != "" || err != nil { // the server hasn't restarted yet
		t.Fatal(v, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".lunokod*")); len(left) > 0 {
		t.Fatal(left)
	}

	// A damaged file, somebody else's list, a version that was taken back.
	path = installedAs(t, "lunokod 0.1.0")
	good := files[programFile()]
	files[programFile()] = append([]byte{}, good[:len(good)-1]...)
	if _, err := upgrade(path, nil); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatal(err)
	}
	files[programFile()] = good
	list := files[releaseFile]
	files[releaseFile] = bytes.Replace(list, []byte("0.2.0"), []byte("0.3.0"), 1)
	if _, err := upgrade(path, nil); err == nil || !strings.Contains(err.Error(), "signed") {
		t.Fatal(err)
	}
	files[releaseFile] = list
	os.WriteFile(badReleasePath(), []byte("0.2.0"), 0o600)
	if v, err := upgrade(path, nil); v != "" || err != nil || programVersion(path) != "0.1.0" {
		t.Fatal(v, err)
	}
}

// The user's own Mac: what `make install` put there is never replaced.
func TestUpgradeKeepsBuilt(t *testing.T) {
	fakeReleases(t, "9.0.0", script("lunokod 9.0.0"))
	for _, says := range []string{versionText(), "lunokod: chat with Claude Code on this Mac from the Lunokod app"} {
		path := installedAs(t, says)
		if programVersion(path) != builtHere {
			t.Fatalf("%q isn't taken for a built one", says)
		}
		if _, err := upgrade(path, nil); err == nil || programVersion(path) != builtHere {
			t.Fatalf("a released one replaced it: %v", err)
		}
	}
}

func TestWatchNew(t *testing.T) {
	n := 0
	crashing := func() (int, string) { n++; return n, "x" }
	steady := func() (int, string) { return 7, "x" }
	gone := func() (int, string) { return 0, "" }
	defer os.Remove(badReleasePath())
	for name, c := range map[string]struct {
		job  func() (int, string)
		back bool
	}{"crashing": {crashing, true}, "steady": {steady, false}, "uninstalled": {gone, false}} {
		path := installedAs(t, "lunokod 0.1.0")
		fresh := path + ".new"
		os.WriteFile(fresh, script("lunokod 0.2.0"), 0o755)
		if err := putProgram(fresh, path); err != nil {
			t.Fatal(err)
		}
		if back := watchNew(path, 200*time.Millisecond, 600*time.Millisecond, c.job); back != c.back {
			t.Errorf("%s: taken back: %v", name, back)
		}
		if want := map[bool]string{true: "0.1.0", false: "0.2.0"}[c.back]; programVersion(path) != want {
			t.Errorf("%s: %s is there", name, programVersion(path))
		}
	}
	if badRelease() != "0.2.0" {
		t.Errorf("bad: %q", badRelease())
	}
	// Without an old one beside it (make install) nothing is touched.
	path := installedAs(t, "lunokod 0.2.0")
	if watchNew(path, 50*time.Millisecond, 200*time.Millisecond, crashing) || programVersion(path) != "0.2.0" {
		t.Error("touched")
	}
}

func TestDropState(t *testing.T) {
	state, config, logs := filepath.Join(t.TempDir(), "state"), t.TempDir(), filepath.Join(t.TempDir(), "x.log")
	for _, d := range []string{"trash/work-1", "chats", "files/a"} {
		os.MkdirAll(filepath.Join(state, d), 0o755)
	}
	for _, f := range []string{filepath.Join(config, "config.json"), filepath.Join(config, "somebody.p8"), logs} {
		os.WriteFile(f, nil, 0o600)
	}
	left, err := dropState(state, filepath.Join(config, "config.json"), logs)
	if err != nil || left != filepath.Join(state, "trash") || !isDir(filepath.Join(left, "work-1")) || isDir(filepath.Join(state, "chats")) {
		t.Fatal(left, err)
	}
	if isFile(filepath.Join(config, "config.json")) || !isFile(filepath.Join(config, "somebody.p8")) || isFile(logs) {
		t.Fatal("the config's folder or the log")
	}
}

// A trial never reaches the real service: it needs a name and a home folder of its own.
func TestTrialKept(t *testing.T) {
	was := homeDir
	defer func() { homeDir = was }()
	for _, k := range []string{"LUNOKOD_STATE", "LUNOKOD_CONFIG", "LUNOKOD_SERVICE"} {
		t.Setenv(k, "")
	}
	if err := trialKept(); err != nil {
		t.Error("the real one:", err)
	}
	t.Setenv("LUNOKOD_SERVICE", "x")
	if trialKept() == nil {
		t.Error("a name of its own in the real home")
	}
	homeDir = t.TempDir()
	if err := trialKept(); err != nil {
		t.Error("a trial:", err)
	}
	t.Setenv("LUNOKOD_SERVICE", "")
	if trialKept() == nil {
		t.Error("a scratch home and the real name")
	}
}

func TestShellPath(t *testing.T) {
	sh := filepath.Join(t.TempDir(), "sh")
	os.WriteFile(sh, []byte("#!/bin/sh\necho Welcome!\nPATH=/my/node/bin:$PATH; export PATH\neval \"$4\"\n"), 0o755)
	if p := shellPath(sh, 5*time.Second); !strings.HasPrefix(p, "/my/node/bin:") {
		t.Errorf("%q", p)
	}
	os.WriteFile(sh, []byte("#!/bin/sh\nsleep 30\n"), 0o755)
	if start := time.Now(); shellPath(sh, 300*time.Millisecond) != "" || time.Since(start) > 5*time.Second {
		t.Error("a shell that hangs")
	}
}
