package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// What happens to the folders past Hegemon gives another mark; work in them doesn't.
func TestProjectsRev(t *testing.T) {
	home := placesHome(t)
	mustAdd(t, "~/work/client/api")
	dev := filepath.Join(home, "Dev")
	w := foldersSeen{}
	last := w.rev()
	step := func(what string, change bool, do func() error) {
		t.Helper()
		if err := do(); err != nil {
			t.Fatal(what, err)
		}
		now := w.rev()
		if (now != last) != change {
			t.Errorf("%s: another mark %t, want %t", what, now != last, change)
		}
		if again := (foldersSeen{}).rev(); again != now {
			t.Errorf("%s: a fresh look gives another mark", what)
		}
		last = now
	}
	write := func(p string) func() error { return func() error { return os.WriteFile(p, []byte("y"), 0o644) } }
	mkdir := func(p string) func() error { return func() error { return os.Mkdir(p, 0o755) } }
	step("nothing", false, func() error { return nil })
	step("a file in a project", false, write(dev+"/shop/main.go"))
	step("a folder in a project", false, mkdir(dev+"/shop/src"))
	step("a file beside the projects", false, write(dev+"/notes.txt"))
	step("a hidden folder", false, mkdir(dev+"/.cache"))
	step("a new folder", true, mkdir(dev+"/fresh"))
	step("its first file", true, write(dev+"/fresh/README.md"))
	step("git in it", true, mkdir(dev+"/fresh/.git"))
	step("renamed", true, func() error { return os.Rename(dev+"/fresh", dev+"/newer") })
	step("deleted", true, func() error { return os.RemoveAll(dev + "/newer") })
	step("a connected one moved away", true, func() error { return os.Rename(home+"/work/client/api", home+"/work/client/was") })
	step("and back", true, func() error { return os.Rename(home+"/work/client/was", home+"/work/client/api") })
	step("a connected one's name in the projects' folder", true, mkdir(dev+"/api"))
}

// A guarded folder isn't opened for the first time, nor after a no, and otherwise only now and then.
func TestProjectsRevGuarded(t *testing.T) {
	if !foldersGuarded {
		t.Skip("no guarded folders here")
	}
	home := placesHome(t)
	mustAdd(t, "~/Documents/thesis")
	dir := filepath.Join(home, "Documents/thesis")
	var opened atomic.Int32
	was := lookInside
	lookInside = func(d string) looked { opened.Add(1); return was(d) }
	t.Cleanup(func() { lookInside = was })
	set := func(l *looked, at time.Time) {
		looks.Lock()
		defer looks.Unlock()
		if delete(looks.last, dir); l != nil {
			looks.last[dir], looks.at[dir] = *l, at
		}
	}
	idle := func() {
		for range 200 {
			looks.Lock()
			n := len(looks.now)
			looks.Unlock()
			if n == 0 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("still looking")
	}
	t.Cleanup(idle)
	long := time.Now().Add(-time.Hour)
	for _, c := range []struct {
		what string
		l    *looked
		at   time.Time
		want int32
	}{{"never seen", nil, long, 0}, {"closed", &looked{State: lookClosed}, long, 0}, {"seen just now", &looked{}, time.Now(), 0},
		{"seen long ago", &looked{}, long, 1}, {"gone long ago", &looked{State: lookGone}, long, 1}} {
		idle()
		set(c.l, c.at)
		opened.Store(0)
		w := foldersSeen{}
		w.rev()
		idle()
		w.rev()
		if n := opened.Load(); n != c.want {
			t.Errorf("%s: opened %d times, want %d", c.what, n, c.want)
		}
	}
}

// The app hears of it by the mark alone, and of nothing when nothing changed.
func TestProjectsTold(t *testing.T) {
	home := placesHome(t)
	w := foldersSeen{}
	projectsMark.Store(w.rev())
	got := make(chan []byte, 10)
	s := subscribeList(true, func(b []byte) error { got <- b; return nil })
	s.start()
	defer s.stop()
	<-got
	if w.changed() {
		t.Fatal("changed by nothing")
	}
	os.Mkdir(filepath.Join(home, "Dev/fresh"), 0o755)
	if !w.changed() {
		t.Fatal("a new folder not seen")
	}
	select {
	case b := <-got:
		var m map[string]any
		json.Unmarshal(b, &m)
		if m["t"] != "list+" || m["projects"] != projectsRev() || m["chats"] != nil {
			t.Fatalf("%s", b)
		}
		t.Logf("%d bytes", len(b))
	case <-time.After(5 * time.Second):
		t.Fatal("nothing came")
	}
}

func BenchmarkProjectsRev(b *testing.B) {
	dev := b.TempDir()
	was := conf().ProjectsDir
	cfg.ProjectsDir = dev
	defer func() { cfg.ProjectsDir = was }()
	for i := range 150 {
		os.MkdirAll(filepath.Join(dev, "p"+string(rune('a'+i%26))+time.Duration(i).String(), ".git"), 0o755)
	}
	time.Sleep(2100 * time.Millisecond)
	w := foldersSeen{}
	w.rev()
	for b.Loop() {
		w.rev()
	}
}
