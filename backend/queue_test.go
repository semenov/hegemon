package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// realUse builds the program, for real `hegemon use` with locks of their own; the name is one that nobody on this computer uses.
func realUse(t *testing.T) (bin, name string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "hegemon")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Skipf("no go here: %v %s", err, out)
	}
	t.Setenv("HEGEMON_LOCKS", filepath.Join(dir, "locks"))
	was := usesKept
	usesKept = 0
	t.Cleanup(func() { usesKept = was })
	return bin, "bench-" + strconv.Itoa(os.Getpid()) + strings.ToLower(t.Name())
}

// inSession starts it as a session's own command.
func inSession(t *testing.T, chat string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "HEGEMON_CHAT="+chat)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go cmd.Wait()
	t.Cleanup(func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
	return cmd
}

func waits(t *testing.T, name string, holding, waiting int) {
	t.Helper()
	waitFor(t, "the line for "+name, func() bool {
		h, w := 0, 0
		for _, u := range usersIn(processes()) {
			if slices.Contains(u.names, name) {
				h, w = h+btoi(u.holds), w+btoi(!u.holds)
			}
		}
		return h == holding && w == waiting
	})
}

func age(l Link, by time.Duration) Link {
	at := time.Now().Add(-by)
	os.Chtimes(filepath.Join(l.Run.Folder, "output"), at, at)
	return editLink(l.ID, func(l *Link) {
		l.Created = at.UnixMilli()
		for i := range l.Replies {
			l.Replies[i].At = at.UnixMilli()
		}
	})
}

// As on Dec 26: a long command is over and doesn't end, others wait for what it holds. Seen in minutes, not in half an hour, and only the one that holds.
func TestQuietWithLine(t *testing.T) {
	bin, name := realUse(t)
	r, _ := longRig(t, "A", "B")
	l := r.run("A", "echo measured; exec "+bin+" use "+name+" -- sleep 7191", false)
	waits(t, name, 1, 0)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	quietOnes := func() int { l, _ := linkByID(l.ID); return len(l.Replies) }
	lookLong(age(l, queueQuiet+time.Minute))
	if quietOnes() != 0 {
		t.Fatal("nobody waits, and it was asked about at once")
	}
	w := r.run("B", "exec "+bin+" use "+name+" -- echo mine", false)
	waits(t, name, 1, 1)
	lookLong(age(l, queueQuiet-time.Minute))
	if quietOnes() != 0 {
		t.Fatal("too early")
	}
	l = age(l, queueQuiet+time.Minute)
	lookLong(l)
	l, _ = linkByID(l.ID)
	if len(l.Replies) != 1 || !strings.Contains(l.Replies[0].Text, "It holds "+name+" (hegemon use), and another command waits for that") {
		t.Fatalf("%+v", l.Replies)
	}
	lookLong(age(w, queueQuiet+time.Minute))
	if w, _ := linkByID(w.ID); len(w.Replies) != 0 {
		t.Fatal("the one in line is taken for the one that holds it up")
	}

	// Its session has no place, so the project's chat hears; and again later, if nothing came of it.
	heard := func() (n int) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range slices.Concat(r.c.meta.News, r.c.meta.Telling) {
			n += btoi(x.What == newsQuiet && strings.Contains(x.words(), "another command waits"))
		}
		return
	}
	l = editLink(l.ID, func(l *Link) { l.Replies[0].At -= unseenQuiet.Milliseconds()/3 + 1000 })
	if lookLong(l); heard() != 1 {
		t.Fatal(heard())
	}
	l, _ = linkByID(l.ID)
	if lookLong(l); heard() != 1 {
		t.Fatal("told twice at once")
	}
	l, _ = linkByID(l.ID)
	lookLong(age(l, 2*queueQuiet+time.Minute))
	l, _ = linkByID(l.ID)
	if len(l.Replies) != 2 || l.Run.Told {
		t.Fatalf("not looked at again: %+v", l.Run)
	}

	out := r.manages("runs", "A", "", "", "another command waits for that")
	r.manages("halt", "A", strconv.Itoa(numberOf(t, l, "sleep 7191")), "It was over", "is ended (sleep 7191)")
	r.ended("B", "done")
	if o, _ := longTail(w.Run.Folder, 1000); !strings.HasSuffix(o, "mine") {
		t.Fatal(o, out)
	}
}

// The same from a session's own command, in the middle of its turn: nobody can ask it, so the project's chat hears, and can end that one process.
func TestSessionHoldsLine(t *testing.T) {
	bin, name := realUse(t)
	r, _ := longRig(t, "A")
	room := r.room("A")
	inSession(t, room.meta.ID, bin, "use", name, "--", "sleep", "7192")
	waits(t, name, 1, 0)
	inSession(t, "", bin, "use", name, "--", "true")
	waits(t, name, 1, 1)
	news := func() (list []TaskNews) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range slices.Concat(r.c.meta.News, r.c.meta.Telling) {
			if x.What == newsHolds {
				list = append(list, x)
			}
		}
		return
	}
	last := func(ago time.Duration) {
		room.mu.Lock()
		room.lastUse = time.Now().Add(-ago)
		room.mu.Unlock()
	}
	last(queueQuiet)
	if lookHeld(processes()); len(news()) != 0 || holdsLine(room.meta.ID) == "" {
		t.Fatal("told too early, or not known", news())
	}
	last(2*queueQuiet + time.Minute)
	lookHeld(processes())
	lookHeld(processes())
	list := news()
	if len(list) != 1 || !strings.Contains(list[0].words(), "another command waits for that") || !strings.Contains(list[0].words(), "Nothing has been heard of it for 11m") {
		t.Fatalf("%+v", list)
	}
	pid := 0
	for _, u := range sessionUses(room.meta.ID, processes()) {
		for _, p := range treeOf(u.process, processes()) {
			if p.cmd == "sleep 7192" {
				pid = p.pid
			}
		}
	}
	r.manages("runs", "A", "", "", "in its session itself", strconv.Itoa(pid)+"  ", "sleep 7192")
	if _, err := r.from("halt", "A", strconv.Itoa(os.Getpid()), "x"); err == nil {
		t.Fatal("any process can be ended")
	}
	r.manages("halt", "A", strconv.Itoa(pid), "It was over", "is ended (sleep 7192)", "hegemon task answer")
	waits(t, name, 0, 0)
	if lookHeld(processes()); holdsLine(room.meta.ID) != "" {
		t.Fatal("it holds nothing any more")
	}
}

func TestAsleepIsNotQuiet(t *testing.T) {
	t.Cleanup(func() {
		woke.Lock()
		woke.last, woke.at = time.Time{}, time.Time{}
		woke.Unlock()
	})
	r, _ := longRig(t, "A")
	l := r.run("A", "sleep 7193", false)
	now := time.Now()
	noteAwake(now.Add(-time.Hour))
	noteAwake(now)
	lookLong(age(l, 2*runQuiet))
	if l, _ := linkByID(l.ID); len(l.Replies) != 0 {
		t.Fatal("it slept, it wasn't quiet")
	}
	if hanging([]BgTask{{}}, now.Add(-time.Hour), 0, true) {
		t.Fatal("nor what a session has in the background")
	}
}

func TestHangsSoonerWithLine(t *testing.T) {
	bg, last := []BgTask{{Start: 1}}, time.Now().Add(-queueQuiet-time.Minute)
	if hanging(bg, last, 0, false) || !hanging(bg, last, 0, true) || hanging(bg, last, 1, true) {
		t.Fatal()
	}
	if n := hangNote(bg, "It holds x"); !strings.Contains(n, "It holds x. Look whether") {
		t.Fatal(n)
	}
}

func TestUsersIn(t *testing.T) {
	table := []process{
		{pid: 10, parent: 1, cmd: "/a/b/hegemon use mac,phone -- sh x"}, {pid: 11, parent: 10, cmd: "sh x"},
		{pid: 12, parent: 1, cmd: "hegemon use phone -- y"}, {pid: 13, parent: 1, cmd: "hegemon use other -- y"},
		{pid: 14, parent: 1, cmd: "/bin/sh -c hegemon use phone -- y"}, {pid: 15, parent: 12, cmd: "(y)", stat: "Z"},
	}
	all := usersIn(table)
	if len(all) != 3 || !all[0].holds || all[1].holds {
		t.Fatalf("%+v", all)
	}
	if names, n := all[0].line(all); n != 1 || !slices.Equal(names, []string{"phone"}) {
		t.Fatal(names, n)
	}
	if _, n := all[1].line(all); n != 0 {
		t.Fatal("one in line holds nobody up")
	}
}
