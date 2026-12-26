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

// using starts `hegemon use` for real; what it does is a line in the file, then it waits for `go-<who>` there.
type useRig struct {
	t        *testing.T
	bin, dir string
}

func newUseRig(t *testing.T) useRig {
	bin, _ := realUse(t)
	return useRig{t, bin, filepath.Dir(bin)}
}

func (r useRig) script(who string) string {
	return "echo " + who + " >> '" + r.dir + "/done'; while [ ! -e '" + r.dir + "/go-" + who + "' ]; do sleep 0.05; done"
}

func (r useRig) use(who, names, chat string) *exec.Cmd {
	r.t.Helper()
	cmd := inSession(r.t, chat, r.bin, "use", names, "--", "sh", "-c", r.script(who))
	r.inLine(who)
	return cmd
}

func (r useRig) inLine(who string) (t ticket) {
	r.t.Helper()
	waitFor(r.t, who+" is in line", func() bool {
		for _, x := range readLine() {
			if strings.Contains(x.Cmd, "echo "+who+" ") {
				t = x
				return true
			}
		}
		return false
	})
	return t
}

func (r useRig) let(who string) { os.WriteFile(filepath.Join(r.dir, "go-"+who), nil, 0o600) }

func (r useRig) done() string {
	b, _ := os.ReadFile(filepath.Join(r.dir, "done"))
	return strings.Join(strings.Fields(string(b)), " ")
}

func (r useRig) begins(all string) {
	r.t.Helper()
	waitFor(r.t, all+" (now: "+r.done()+")", func() bool { return r.done() == all })
}

func (r useRig) still(all string) {
	r.t.Helper()
	time.Sleep(3 * linePoll)
	if r.done() != all {
		r.t.Fatalf("%q, not %q", r.done(), all)
	}
}

func TestLineInOrder(t *testing.T) {
	r := newUseRig(t)
	r.use("a", "mac", "")
	r.begins("a")
	who := strings.Split("b c d e f g", " ")
	var cmds []*exec.Cmd
	for _, w := range who {
		cmds = append(cmds, r.use(w, "mac", ""))
	}
	r.still("a")
	syscall.Kill(cmds[0].Process.Pid, syscall.SIGKILL) // b died
	syscall.Kill(cmds[2].Process.Pid, syscall.SIGTERM) // d was stopped
	for _, w := range who {
		r.let(w)
	}
	r.let("a")
	r.begins("a c e f g")
	waitFor(t, "nothing left", func() bool {
		left, _ := filepath.Glob(filepath.Join(lineDir(), "*"))
		return len(readLine()) == 0 && len(left) == 0
	})
}

// A stopped process keeps its lock and says nothing: the others don't wait for it, and once it goes on it has its place again.
func TestLineAsleep(t *testing.T) {
	r := newUseRig(t)
	r.use("a", "mac", "")
	r.begins("a")
	b := r.use("b", "mac", "")
	syscall.Kill(b.Process.Pid, syscall.SIGSTOP)
	old := time.Now().Add(-lineStale - time.Second)
	os.Chtimes(filepath.Join(lineDir(), r.inLine("b").ID), old, old)
	r.use("c", "mac", "")
	r.use("d", "mac", "")
	r.let("a")
	r.begins("a c")
	syscall.Kill(b.Process.Pid, syscall.SIGCONT)
	time.Sleep(4 * linePoll)
	r.let("c")
	r.begins("a c b")
}

func TestLineSeveralThings(t *testing.T) {
	r := newUseRig(t)
	r.use("a", "mac", "")
	r.use("b", "phone", "")
	waitFor(t, "both", func() bool { return len(strings.Fields(r.done())) == 2 })
	r.use("both", "phone,mac", "")
	r.use("later", "phone", "")
	r.use("other", "disk", "") // nothing to do with them
	waitFor(t, "other", func() bool { return strings.Contains(r.done(), "other") })
	r.let("b") // the phone is free, but it's kept for the one that came first
	time.Sleep(3 * linePoll)
	if strings.Contains(r.done(), "both") || strings.Contains(r.done(), "later") {
		t.Fatal(r.done())
	}
	r.let("a")
	waitFor(t, "both", func() bool { return strings.HasSuffix(r.done(), "both") })
	r.let("both")
	waitFor(t, "later", func() bool { return strings.HasSuffix(r.done(), "later") })
}

// A command that holds one thing asks for another, for which one waits that wants both: it goes first, or neither ever would.
func TestLineNoDeadlock(t *testing.T) {
	r := newUseRig(t)
	inSession(t, "", r.bin, "use", "mac", "--", "sh", "-c", "echo outer >> '"+r.dir+"/done'; while [ ! -e '"+r.dir+"/go-outer' ]; do sleep 0.05; done; '"+r.bin+"' use phone -- sh -c 'echo inner >> \""+r.dir+"/done\"'")
	r.begins("outer")
	r.use("phone", "phone", "")
	r.begins("outer phone")
	r.use("both", "mac,phone", "")
	r.let("outer")
	waitFor(t, "the inner one waits", func() bool { return len(readLine()) == 4 })
	r.let("phone")
	r.begins("outer phone inner both")

	// And over a corner: x holds a and wants c; before it is y, which holds b and wants a and c; z wants b and c, first of all.
	list := []ticket{{ID: "X", Names: []string{"a"}, Held: 1}, {ID: "Y", Names: []string{"b"}, Held: 1},
		{ID: "z", Names: []string{"b", "c"}, At: 1}, {ID: "y", Names: []string{"a", "c"}, At: 2, Within: "Y"}, {ID: "x", Names: []string{"c"}, At: 3, Within: "X"}}
	if n := len(list[4].ahead(list)); n != 0 {
		t.Fatal(n, "before the one all wait for")
	}
	if a := list[3].ahead(list); len(a) != 0 {
		t.Fatal("z waits for y itself", a)
	}
}

// oldUse is what `hegemon use` was before Dec 26: it tries the lock again and again, and knows no tickets.
func (r useRig) old(who, name string) {
	r.t.Helper()
	os.MkdirAll(locksDir(), 0o700)
	f, err := os.OpenFile(filepath.Join(locksDir(), name), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		r.t.Fatal(err)
	}
	for syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		time.Sleep(20 * time.Millisecond)
	}
	f.Truncate(0)
	f.WriteAt([]byte("/x (pid 1) since 10:00: "+who+"\n"), 0)
	r.t.Cleanup(func() { f.Close() })
	go func() {
		for {
			if _, err := os.Stat(filepath.Join(r.dir, "go-"+who)); err == nil {
				f.Close()
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
}

func TestLineWithOlder(t *testing.T) {
	r := newUseRig(t)
	r.old("before", "mac")
	r.use("a", "mac", "")
	r.use("b", "mac", "")
	r.still("")
	if s := lineText("", "mac"); !strings.Contains(s, "held by /x (pid 1) since 10:00: before") || !strings.Contains(s, "2. w-") {
		t.Fatal(s)
	}
	r.let("before")
	r.begins("a")
	got := make(chan bool)
	go func() { r.old("late", "mac"); got <- true }()
	select {
	case <-got:
		t.Fatal("two hold it")
	case <-time.After(3 * linePoll):
	}
	r.let("a")
	r.let("b")
	r.let("late")
	<-got
	r.begins("a b")
}

func (r useRig) moves(c *Chat, id, place, beside string) (string, error) {
	if beside != "" {
		place += " " + r.inLine(beside).ID
	}
	return handleLocal(localRequest{Cmd: "task", Chat: c.meta.ID, To: "move", Key: r.inLine(id).ID, Place: place, Text: "The release waits for it"})
}

func order(name string) string {
	var out []string
	_, waits := sorted(lineNowIn(), name)
	for _, x := range waits {
		out = append(out, strings.Fields(x.Cmd)[1])
	}
	return strings.Join(out, " ")
}

func TestLineMoved(t *testing.T) {
	x := newUseRig(t)
	r, _ := longRig(t, "A", "B")
	r.doing("A")
	room := r.room("A").meta.ID
	other := newChat(ChatMeta{ID: newUUID(), Project: "other"})
	hq := newChat(ChatMeta{ID: newUUID()})
	known(t, other)
	known(t, hq)

	x.use("held", "mac", room)
	x.begins("held")
	x.use("a1", "mac", r.c.meta.ID)
	x.use("o1", "mac", other.meta.ID)
	x.use("a2", "mac", room)
	x.use("a3", "mac", r.c.meta.ID)
	x.use("p1", "phone", other.meta.ID)
	x.use("a4", "mac", r.c.meta.ID)
	if s := order("mac"); s != "a1 o1 a2 a3 a4" {
		t.Fatal(s)
	}
	// Past its own, not past another project's.
	out, err := x.moves(r.c, "a4", "first", "")
	if err != nil || order("mac") != "a1 o1 a4 a2 a3" || !strings.Contains(out, "It stays behind w-") {
		t.Fatal(order("mac"), out, err)
	}
	if out, err = x.moves(r.c, "a1", "after", "a4"); err != nil || order("mac") != "o1 a4 a1 a2 a3" {
		t.Fatal(order("mac"), out, err)
	}
	if out, err = x.moves(r.c, "a2", "before", "a4"); err != nil || order("mac") != "o1 a2 a4 a1 a3" {
		t.Fatal(order("mac"), out, err)
	}
	if !strings.Contains(out, "moved by the project's manager: The release waits for it") {
		t.Fatal(out)
	}
	for _, bad := range [][3]string{{"o1", "last", ""}, {"held", "last", ""}, {"a2", "before", "p1"}, {"a2", "first", ""}, {"a2", "", ""}, {"a4", "before", "held"}} {
		if out, err := x.moves(r.c, bad[0], bad[1], bad[2]); err == nil {
			t.Error(bad, out)
		}
	}
	if _, err := x.moves(r.room("A"), "a3", "first", ""); err == nil {
		t.Error("a task's session changes the order")
	}
	if ev := r.todo("A").Events; !slices.ContainsFunc(ev, func(e TaskEvent) bool {
		return e.Kind == evLine && e.Who == byChat && e.Text == "mac: The release waits for it"
	}) {
		t.Error(ev)
	}
	// What the app shows on the task's page.
	showLines()
	v := r.shown("A").Lines
	if len(v) != 1 || v[0].Name != "mac" || len(v[0].Rows) != 6 || !v[0].Rows[0].Holds || !v[0].Rows[0].Me || v[0].Rows[1].Project == "" || v[0].Rows[2].By != byChat || !v[0].Rows[2].Me || v[0].Rows[3].Key != "" {
		t.Fatalf("%+v", v)
	}
	// HQ moves any.
	if out, err := x.moves(hq, "a3", "first", ""); err != nil || order("mac") != "a3 o1 a2 a4 a1" || !strings.Contains(out, "the chat over all projects") {
		t.Fatal(order("mac"), out, err)
	}
	if s := lineText(other.meta.ID, ""); !strings.Contains(s, "phone") || !strings.Contains(s, "mac") {
		t.Error(s)
	}
	if s := lineText(r.c.meta.ID, ""); strings.Contains(s, "phone") {
		t.Error("what's no business of this project's", s)
	}
	// They go in that order, one who comes later after them, with the server or without.
	x.use("late", "mac", "")
	for _, w := range strings.Fields("held a3 o1 a2 a4 a1 late") {
		x.let(w)
	}
	x.begins2("held", "a3 o1 a2 a4 a1 late")
	showLines()
	if v := r.shown("A").Lines; len(v) != 0 {
		t.Errorf("%+v", v)
	}
}

func (r useRig) begins2(first, then string) {
	r.t.Helper()
	waitFor(r.t, then, func() bool {
		return strings.HasSuffix(r.done(), then) && strings.HasPrefix(strings.Replace(r.done(), "p1 ", "", 1), first)
	})
}

func TestPlaceFlags(t *testing.T) {
	for args, want := range map[string]string{"w-2abc --first": "first", "w-2abc --before w-3abc": "before w-3abc", "w-2abc --after=w-3abc": "after w-3abc", "w-2abc --last": "last",
		"w-2abc": "", "w-2abc --first w-3": "", "w-2abc --before": "", "--first w-2abc": "", "w-2abc first": "", "w-2abc --middle": "", "w-2abc --why x": "", "w-2abc --first --last": "", "w-2abc --why x --first": "first"} {
		var r localRequest
		if ok := r.placeFlags(strings.Fields(args)); ok != (want != "") || ok && r.Place != want {
			t.Error(args, ok, r.Place)
		}
	}
}

func TestLineTold(t *testing.T) {
	newNewsRig(t)
	for rev, times := range map[int]int{lineRev: 0, lineRev - 1: 1, manageRev - 1: 1, managerRev - 1: 1, 2: 1} {
		c := newChat(ChatMeta{Project: "one", Started: true, PromptRev: rev})
		if n := strings.Count(c.promptNote(), "hegemon task line shows who holds what"); n != times {
			t.Error("rev", strconv.Itoa(rev), "hears it", n, "times")
		}
		hq := newChat(ChatMeta{Started: true, PromptRev: rev})
		if n := strings.Count(hq.promptNote(), "hegemon task line shows who holds what"); n != times {
			t.Error("HQ, rev", strconv.Itoa(rev), "hears it", n, "times")
		}
	}
}

func known(t *testing.T, c *Chat) {
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() })
}
