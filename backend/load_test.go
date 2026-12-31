package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// idle is the computer that all the tests see: 32 GB and nothing to do. None of them loads the real one.
var idle = machine{Memory: 32 * gb, Free: 24 * gb, Disk: 1000 * gb, DiskFree: 500 * gb, Load: 1, Cores: 8}

// setMachine: how it stands from now on, for this process and those it starts.
func setMachine(t *testing.T, change func(m *machine)) {
	t.Helper()
	m := idle
	if change != nil {
		change(&m)
	}
	if err := writeAside(os.Getenv(machineEnv), mustJSON(m)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writeAside(os.Getenv(machineEnv), mustJSON(idle)) })
}

func TestRoomFits(t *testing.T) {
	keep := idle.keep()
	with := func(change func(m *machine)) machine { m := idle; change(&m); return m }
	starts := grant{need: need{CPU: true}, At: time.Now().UnixMilli()}
	small, vm := need{Memory: gb}, need{Memory: 8 * gb, Disk: 20 * gb}
	for name, x := range map[string]struct {
		m     machine
		n     need
		given []grant
		want  string
	}{
		"room":                {idle, vm, nil, ""},
		"little memory":       {with(func(m *machine) { m.Free = keep + 5*gb }), vm, nil, "memory"},
		"just enough":         {with(func(m *machine) { m.Free = keep + 8*gb }), vm, nil, ""},
		"taken by another":    {with(func(m *machine) { m.Free = keep + 12*gb }), vm, []grant{{need: vm}}, "memory"},
		"pressed":             {with(func(m *machine) { m.Pressed = true }), small, nil, "memory"},
		"warned, room":        {with(func(m *machine) { m.Warned, m.Free = true, 2*keep+8*gb }), vm, nil, ""},
		"warned, less":        {with(func(m *machine) { m.Warned, m.Free = true, keep+8*gb }), vm, nil, "memory"},
		"warned, taken":       {with(func(m *machine) { m.Warned, m.Free = true, 2*keep+8*gb }), small, []grant{{need: vm}}, "memory"},
		"warned, full":        {with(func(m *machine) { m.Warned, m.Free = true, 0 }), small, nil, "memory"},
		"little disk":         {with(func(m *machine) { m.DiskFree = 24 * gb }), vm, nil, "disk"},
		"disk, by another":    {with(func(m *machine) { m.DiskFree = 40 * gb }), vm, []grant{{need: need{Disk: 20 * gb}}}, "disk"},
		"busy":                {with(func(m *machine) { m.Load = 17 }), need{CPU: true}, nil, "cpu"},
		"busy by those now":   {with(func(m *machine) { m.Load = 1 }), need{CPU: true}, []grant{starts, starts}, "cpu"},
		"one just started":    {with(func(m *machine) { m.Load = 1 }), need{CPU: true}, []grant{starts}, ""},
		"busy beside a start": {with(func(m *machine) { m.Load = 6 }), need{CPU: true}, []grant{starts}, "cpu"},
		"it shows by now":     {with(func(m *machine) { m.Load = 6 }), need{CPU: true}, []grant{{need: need{CPU: true}}, {need: need{CPU: true}}}, ""},
		"busy, but no work":   {with(func(m *machine) { m.Load = 90 }), small, nil, ""},
		"can't be told":       {with(func(m *machine) { m.Free, m.Load, m.NoMemory, m.NoLoad = 0, 0, true, true }), need{Memory: 8 * gb, CPU: true}, nil, ""},
	} {
		got := ""
		if l := x.m.short(x.n, x.given); l != nil {
			got = l.What
		}
		if got != x.want {
			t.Errorf("%s: %q, not %q", name, got, x.want)
		}
	}
	if l := with(func(m *machine) { m.Free = 0 }).short(need{Memory: 2 * gb}, nil); (l == nil) != memoryGives {
		t.Errorf("something small while the system doesn't complain: %v", l)
	}
	warned := with(func(m *machine) { m.Warned, m.Free = true, keep/2+gb })
	for name, x := range map[string]struct {
		n     need
		given []grant
		want  bool
	}{
		"small":           {small, nil, memoryGives},
		"not so small":    {need{Memory: 3 * gb}, nil, false},
		"one at a time":   {small, []grant{{need: small}}, false},
		"more than there": {need{Memory: 2 * gb}, nil, false},
	} {
		if l := warned.short(x.n, x.given); (l == nil) != x.want {
			t.Errorf("little left at a warning, %s: %v", name, l)
		}
	}
	for name, x := range map[string]struct {
		m    machine
		want bool
	}{
		"idle":           {idle, false},
		"warned, room":   {with(func(m *machine) { m.Warned = true }), false},
		"warned, little": {with(func(m *machine) { m.Warned, m.Free = true, 2*keep+gb/2 }), true},
		"little":         {with(func(m *machine) { m.Free = 0 }), false},
		"critical":       {with(func(m *machine) { m.Pressed = true }), true},
	} {
		if x.m.overloaded() != x.want {
			t.Errorf("a new task, %s: held %v", name, !x.want)
		}
	}
	if idle.never(vm) != nil || idle.never(need{Memory: 31 * gb}) == nil || idle.never(need{Disk: 998 * gb}) == nil {
		t.Error("what never fits")
	}
}

func TestNeedOf(t *testing.T) {
	for line, want := range map[string]need{
		"multipass launch --name a --memory 4G --disk 20G":      {4 * gb, 20 * gb, false},
		"multipass launch -m 512M":                              {gb / 2, 5 * gb, false},
		"multipass delete a":                                    {},
		"limactl start --memory=8 a":                            {8 * gb, 5 * gb, false},
		"xcrun simctl create a b":                               {4 * gb, 3 * gb, false},
		"xcrun simctl list":                                     {},
		"docker run -d -m 2g --name a nginx":                    {2 * gb, gb, false},
		"docker run -d nginx":                                   {gb / 2, gb, false},
		"docker build -t a .":                                   {2 * gb, 5 * gb, true},
		"docker volume create a":                                {},
		"docker-compose up -d":                                  {gb, gb, false},
		"docker compose up -d":                                  {gb, gb, false},
		"cd x && sudo docker run -m 1g a && docker run -m 1g b": {2 * gb, 2 * gb, false},
		"npm run dev":                                           {},
	} {
		if got := needOf(wholeLine([]string{line})); got != want {
			t.Errorf("%s: %+v, not %+v", line, got, want)
		}
	}
	for s, want := range map[string]int64{"4G": 4 * gb, "512M": gb / 2, "2.5GiB": gb * 5 / 2, "3": 3 * gb, "x": 0, "-1G": 0, "4Q": 0, "": 0} {
		if got, _ := bytesOf(s, gb); got != want {
			t.Errorf("%q: %d, not %d", s, got, want)
		}
	}
	if n, argv, err := roomFlags([]string{"--memory", "4G", "--disk=1G", "--", "a", "--memory", "1G"}, need{CPU: true}); err != nil || n != (need{4 * gb, gb, true}) || len(argv) != 3 {
		t.Errorf("%+v %q %v", n, argv, err)
	}
	for _, bad := range []string{"make", "--memory", "--memory 4G", "--memory x -- a", "--cpu 2 -- a", "--"} {
		if _, _, err := roomFlags(strings.Fields(bad), need{}); err == nil {
			t.Errorf("%q went through", bad)
		}
	}
}

// heavyRig runs the real command; what each does goes into files of its folder.
type heavyRig struct {
	t        *testing.T
	bin, dir string
}

func newHeavyRig(t *testing.T) *heavyRig {
	bin, _ := realUse(t)
	return &heavyRig{t, bin, t.TempDir()}
}

func (r *heavyRig) path(name string) string { return filepath.Join(r.dir, name) }

// start: it says that it runs, and goes on until it's let end.
func (r *heavyRig) start(name string, args ...string) *exec.Cmd {
	r.t.Helper()
	script := "touch '" + r.path(name+".on") + "'; while [ ! -e '" + r.path(name+".end") + "' ]; do sleep 0.05; done # " + name
	return inSession(r.t, "chat-"+name, append(append([]string{r.bin, "heavy"}, args...), "--", "sh", "-c", script)...)
}

func (r *heavyRig) runs(name string) bool { _, err := os.Stat(r.path(name + ".on")); return err == nil }
func (r *heavyRig) end(name string)       { os.WriteFile(r.path(name+".end"), nil, 0o600) }
func (r *heavyRig) lacks(name string) string {
	for _, x := range readLine() {
		if x.Chat == "chat-"+name && x.Lacks != nil {
			return x.Lacks.What
		}
	}
	return ""
}

func TestHeavyWaits(t *testing.T) {
	r := newHeavyRig(t)
	setMachine(t, func(m *machine) { m.Free = m.keep() + 5*gb })
	// Two at once: each fits, both don't.
	r.start("a", "--memory", "4G")
	r.start("b", "--memory", "4G")
	waitFor(t, "one of the two", func() bool { return r.runs("a") != r.runs("b") && r.lacks("a")+r.lacks("b") == "memory" })
	first, second := "a", "b"
	if r.runs("b") {
		first, second = "b", "a"
	}
	time.Sleep(2 * roomPoll)
	if r.runs(second) {
		t.Fatal("both took the same room")
	}
	// A small one goes past it, and the line says who has what.
	r.start("small", "--memory", "512M")
	waitFor(t, "the small one", func() bool { return r.runs("small") })
	if s := lineText("", ""); !strings.Contains(s, "room for what's heavy") || strings.Count(s, "held for") != 2 || !strings.Contains(s, "not enough memory: it needs 4 GB") {
		t.Error(s)
	}
	out, _ := exec.Command(r.bin, "load").Output()
	if s := string(out); !strings.Contains(s, "Heavy commands that run:") || !strings.Contains(s, "Heavy commands that wait:") || !strings.Contains(s, "5 GB of 32 GB can still be used") {
		t.Error(s)
	}
	// What it took is free again as it ends.
	r.end(first)
	r.end("small")
	waitFor(t, "the second", func() bool { return r.runs(second) })
	r.end(second)
	waitFor(t, "an empty line", func() bool { return len(readLine()) == 0 })

	// Room came free on the computer itself.
	setMachine(t, func(m *machine) { m.DiskFree = 6 * gb })
	r.start("c", "--disk", "10G")
	waitFor(t, "it to wait for disk", func() bool { return r.lacks("c") == "disk" })
	setMachine(t, nil)
	waitFor(t, "it to go", func() bool { return r.runs("c") })
	r.end("c")
}

func TestHeavyAtOnce(t *testing.T) {
	r := newHeavyRig(t)
	run := func(chat string, args ...string) (string, error) {
		cmd := exec.Command(r.bin, args...)
		cmd.Env = append(os.Environ(), "HEGEMON_CHAT="+chat)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("x", "heavy", "--memory", "64G", "--", "echo", "ran"); err == nil || !strings.Contains(out, "will never fit") || strings.Contains(out, "ran") {
		t.Errorf("one that never fits: %v %s", err, out)
	}
	if out, err := run("x", "make", "--", "multipass", "launch", "--memory", "64G"); err == nil || !strings.Contains(out, "will never fit") {
		t.Errorf("a machine that never fits: %v %s", err, out)
	}
	setMachine(t, func(m *machine) { m.Free, m.Pressed, m.DiskFree, m.Load = 0, true, 0, 100 })
	for name, args := range map[string][]string{
		"the user's own":     {"", "heavy", "--", "echo", "ran"},
		"what isn't heavy":   {"x", "make", "--", "echo", "ran"},
		"a volume, a script": {"x", "make", "--", "sh", "-c", "echo ran # docker volume create"},
	} {
		if out, err := run(args[0], args[1:]...); err != nil || !strings.Contains(out, "ran") {
			t.Errorf("%s: %v %s", name, err, out)
		}
	}
	setMachine(t, nil)
	if out, err := run("x", "heavy", "--", r.bin, "heavy", "--memory", "64G", "--", "sh", "-c", "echo ran; exit 3"); err == nil || !strings.Contains(err.Error(), "status 3") || !strings.Contains(out, "ran") {
		t.Errorf("one in another: %v %s", err, out)
	}
	if out, err := run("x", "use", roomName, "--", "true"); err == nil {
		t.Error("its name was taken", out)
	}
	if left := readLine(); len(left) > 0 {
		t.Errorf("still in line: %+v", left)
	}
}

// in has it stand in line in this process.
func inRoomLine(t *testing.T, n need, ago time.Duration) *ownTicket {
	t.Helper()
	os.MkdirAll(locksDir(), 0o700)
	me, err := enterLine(ticket{Names: []string{roomName}, At: time.Now().Add(-ago).UnixNano(), Need: &n, Cmd: "x"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(me.leave)
	return me
}

func TestRoomEnds(t *testing.T) {
	t.Setenv("HEGEMON_LOCKS", filepath.Join(t.TempDir(), "locks"))
	quiet := func(string, ...any) {}
	setMachine(t, func(m *machine) { m.Load, m.Free = 100, m.keep()+4*gb })
	// The processors: ten minutes and no longer.
	if l, err := inRoomLine(t, need{CPU: true}, cpuWait-time.Minute).takeRoom(); err != nil || l == nil || l.What != "cpu" {
		t.Fatalf("%v %v", l, err)
	}
	if l, err := inRoomLine(t, need{CPU: true}, cpuWait+time.Second).takeRoom(); err != nil || l != nil {
		t.Fatalf("%v %v", l, err)
	}
	// Nor do those that have waited so long go all at once.
	os.WriteFile(grantsFile(), mustJSON([]grant{{need{CPU: true}, "w-now", time.Now().UnixMilli(), true}}), 0o600)
	late := inRoomLine(t, need{CPU: true}, cpuWait+time.Second)
	if l, err := late.takeRoom(); err != nil || l == nil || l.What != "cpu" {
		t.Fatalf("beside one that has just started: %v %v", l, err)
	}
	os.WriteFile(grantsFile(), mustJSON([]grant{{need{CPU: true}, "w-now", time.Now().Add(-cpuFor).UnixMilli(), true}}), 0o600)
	if l, err := late.takeRoom(); err != nil || l != nil {
		t.Fatalf("half a minute later: %v %v", l, err)
	}
	// Memory: half an hour, then it isn't run.
	err := inRoomLine(t, need{Memory: 8 * gb}, roomWait+time.Second).waitRoom(quiet)
	if _, is := err.(tryLater); !is || !strings.Contains(err.Error(), "it needs 8 GB, 4 GB can be given") {
		t.Fatal(err)
	}
}

func TestRoomOrder(t *testing.T) {
	t.Setenv("HEGEMON_LOCKS", filepath.Join(t.TempDir(), "locks"))
	setMachine(t, func(m *machine) { m.Free = m.keep() + 4*gb })
	big := inRoomLine(t, need{Memory: 8 * gb}, time.Minute)
	if l, _ := inRoomLine(t, need{Memory: gb}, 0).takeRoom(); l != nil {
		t.Fatal("it could have gone past one that doesn't fit yet", l)
	}
	big.leave()
	// One that has waited long isn't passed any more, if those that run are what it waits for.
	inRoomLine(t, need{Memory: 8 * gb}, passFor+time.Second)
	small := inRoomLine(t, need{Memory: gb}, 0)
	runs := inRoomLine(t, need{Memory: 5 * gb}, time.Hour)
	runs.Held = time.Now().Add(-time.Hour).UnixMilli()
	runs.write()
	if l, _ := small.takeRoom(); l == nil || l.What != "memory" {
		t.Fatal("it went past one that has waited long", l)
	}
	if l, _ := inRoomLine(t, need{Disk: gb}, 0).takeRoom(); l != nil {
		t.Fatal("it takes nothing of what the other lacks", l)
	}
	runs.leave()
	if l, _ := small.takeRoom(); l != nil {
		t.Fatal("holding it back brings the big one nothing", l)
	}
	small.leave()
	setMachine(t, nil)
	late := inRoomLine(t, need{Memory: gb}, 0)
	if l, _ := late.takeRoom(); l == nil || l.What != "turn" {
		t.Fatal("one that fits now, and came first, goes first", l)
	}
	// What a machine takes is counted on after its command, for as long as it may not show yet.
	was := grantFor
	t.Cleanup(func() { grantFor = was })
	now := time.Now()
	writeAside(grantsFile(), mustJSON([]grant{{need{Memory: gb}, "w-gone", now.UnixMilli(), true}, {need{Memory: gb}, "w-gone", now.UnixMilli(), false}}))
	if g := grantsNow(now, readLine()); len(g) != 1 || !g[0].Stays {
		t.Errorf("%+v", g)
	}
	if g := grantsNow(now.Add(grantFor), readLine()); len(g) != 0 {
		t.Errorf("%+v", g)
	}
}

func TestTaskHeldWhileOverloaded(t *testing.T) {
	r := newAutoRig(t)
	reset := func() {
		overload.Lock()
		defer overload.Unlock()
		overload.at, overload.since, overload.calm, overload.held = time.Time{}, time.Time{}, time.Time{}, nil
	}
	reset()
	was := loadAfter
	loadAfter = 0
	r.c.autoMu.Lock() // the steps that adding leaves behind (`go autoStep`) wait here: they look at the load too, and would start a task before we do
	t.Cleanup(func() {
		r.c.mu.Lock()
		r.c.deleted = true // and then find nothing to do
		r.c.mu.Unlock()
		r.c.autoMu.Unlock()
		loadAfter = was
		reset()
	})
	setMachine(t, func(m *machine) { m.Load = 100 })
	r.look("a")
	r.look("b")
	if r.c.startNext() {
		t.Fatal("it began on an overloaded computer")
	}
	stands := func(id string) string {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range r.c.todoList() {
			if x.ID == id {
				return x.Stands
			}
		}
		return "none"
	}
	if s := stands("a") + "," + stands("b"); s != "busy," {
		t.Fatal(s)
	}
	// Ten minutes later they go, overloaded or not, and the next one doesn't wait anew.
	overload.Lock()
	overload.since = time.Now().Add(-taskWait)
	overload.Unlock()
	if !r.c.startNext() || stands("a") == "busy" {
		t.Fatal("it's held for ever")
	}
	if tooBusy("another", time.Now()) {
		t.Fatal("the next one waits anew")
	}
	// It has been calm for a minute: a new overload counts from its own beginning.
	setMachine(t, nil)
	now := time.Now()
	lookAtLoad(now)
	lookAtLoad(now.Add(time.Minute))
	setMachine(t, func(m *machine) { m.Pressed = true })
	lookAtLoad(now.Add(2 * time.Minute))
	if !tooBusy("another", now.Add(2*time.Minute)) || tooBusy("another", now.Add(12*time.Minute)) {
		t.Fatal("a new overload")
	}
	lookAtLoad(now.Add(3 * time.Hour)) // nobody has looked meanwhile
	if !tooBusy("another", now.Add(3*time.Hour)) {
		t.Fatal("counted from an overload long over")
	}
}

func TestRoomShown(t *testing.T) {
	x := func(task string, held int64, l *lacks) inLine {
		return inLine{ticket: ticket{ID: "w-" + task, Names: []string{roomName}, Held: held, Lacks: l}, task: task}
	}
	of := viewsOf([]inLine{x("a", 1, nil), x("b", 1, nil), x("c", 0, &lacks{"memory", 8 * gb, 3 * gb})})
	if len(of) != 1 || len(of["c"]) != 1 {
		t.Fatalf("only the one that waits hears of it: %+v", of)
	}
	if v := of["c"][0]; !v.Room || v.Lacks == nil || v.Lacks.Free != 3*gb || len(v.Rows) != 3 || !v.Rows[1].Holds {
		t.Errorf("%+v", v)
	}
}

// The task that has the turn to merge gets its room before its project's others, not before another project's.
func TestMergeGoesFirst(t *testing.T) {
	r := newAutoRig(t)
	t.Setenv("HEGEMON_LOCKS", filepath.Join(t.TempDir(), "locks"))
	makeRepo(t, r.c.projectDir())
	r.call("POST", "auto", map[string]any{"at_once": 2})
	r.add("A", "B")
	r.doing("A", "B")
	setMachine(t, func(m *machine) { m.Free = m.keep() + 4*gb })
	enter := func(chat string, n need, waited time.Duration) *ownTicket {
		me := inRoomLine(t, n, waited)
		me.Chat = chat
		me.write()
		return me
	}
	a, b := r.room("A"), r.room("B")
	other := enter("", need{Memory: 8 * gb}, 3*time.Minute)
	first := enter(a.meta.ID, need{Memory: 8 * gb}, 2*time.Minute)
	mine := enter(b.meta.ID, need{Memory: 6 * gb}, time.Minute)
	order := func() (ids []string) {
		for _, x := range readLine() {
			ids = append(ids, x.ID)
		}
		return ids
	}
	if s := goesFirst(b, mine.ID); s != "" || !slices.Equal(order(), []string{other.ID, first.ID, mine.ID}) {
		t.Fatal("it doesn't merge yet", s, order())
	}
	r.mustSay("B", "merge", "", "your turn")
	if s := goesFirst(b, mine.ID); s == "" || !slices.Equal(order(), []string{other.ID, mine.ID, first.ID}) {
		t.Fatal(s, order())
	}
	// Nothing smaller goes past it, from the start.
	small := need{Memory: gb}
	if l, _ := inRoomLine(t, small, 0).takeRoom(); l != nil {
		t.Fatal("not marked yet", l)
	}
	mine.Merging = true
	mine.write()
	if l, _ := inRoomLine(t, small, 0).takeRoom(); l == nil || l.What != "memory" {
		t.Fatal("it went past the one that merges", l)
	}
}

// A command that installs the project's finished work goes before its project's others too, whoever started it.
func TestDeployGoesFirst(t *testing.T) {
	r := newAutoRig(t)
	t.Setenv("HEGEMON_LOCKS", t.TempDir())
	setMachine(t, func(m *machine) { m.Free = m.keep() + 4*gb })
	enter := func(names []string, within string, held int64, n *need, waited time.Duration) *ownTicket {
		me, err := enterLine(ticket{Names: names, At: time.Now().Add(-waited).UnixNano(), Held: held, Within: within, Need: n, Chat: r.c.meta.ID})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(me.leave)
		return me
	}
	big := &need{Memory: 8 * gb}
	build := enter([]string{roomName}, "", 0, big, 3*time.Minute)
	for _, x := range []struct {
		name  string
		first bool
	}{{"hegemon-deliver-mac", false}, {"hegemon-deliver", true}, {"shop-deploy", true}} {
		holds := enter([]string{x.name}, "", 1, nil, time.Minute)
		mine := enter([]string{roomName}, holds.ID, 0, big, time.Minute)
		if s := goesFirst(r.c, mine.ID); (s == byDeploy) != x.first {
			t.Errorf("%s: %q", x.name, s)
		}
		line := slices.DeleteFunc(readLine(), func(o ticket) bool { return o.Need == nil })
		if (line[0].ID == mine.ID) != x.first {
			t.Errorf("%s: its place", x.name)
		}
		mine.leave()
		holds.leave()
	}
	if s := goesFirst(r.c, build.ID); s != "" {
		t.Error("one that installs nothing", s)
	}
}
