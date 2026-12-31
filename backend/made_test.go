package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// madeRig is a task being done, r-made its session, and Docker as a list here.
type madeRig struct {
	*autoRig
	room *Chat
	has  map[string]string // "container c1": what inspect says
	cmds []string
	on   func(filter string) string // docker ps
}

func newMadeRig(t *testing.T) *madeRig {
	r := &madeRig{autoRig: newAutoRig(t), has: map[string]string{}}
	r.look("a")
	r.doing("a")
	r.room = r.autoRig.room("a")
	was := madeRun
	t.Cleanup(func() {
		madeSoon.Wait()
		madeRun = was
	})
	madeRun = func(limit time.Duration, env []string, name string, args ...string) (string, error) {
		if name != "docker" {
			return was(limit, env, name, args...)
		}
		args = args[2:] // -H <host>
		id := args[len(args)-1]
		switch {
		case args[0] == "ps":
			if r.on != nil {
				return r.on(args[4]), nil
			}
		case args[0] == "stop":
			r.cmds = append(r.cmds, "stop "+id)
			r.has["container "+id] = strings.Replace(r.has["container "+id], "\ttrue\t", "\tfalse\t", 1)
		case args[1] == "inspect":
			if s, ok := r.has[args[0]+" "+id]; ok {
				return s, nil
			}
			return "", errors.New("Error: No such object: " + id)
		case args[0] == "rm":
			r.cmds = append(r.cmds, "container "+id)
			delete(r.has, "container "+id)
		case args[1] == "rm":
			r.cmds = append(r.cmds, args[0]+" "+id)
			if strings.HasPrefix(id, "busy") {
				return "", errors.New("volume is in use")
			}
			delete(r.has, args[0]+" "+id)
		}
		return "", nil
	}
	return r
}

const testHost = "unix:///x.sock"

func iso(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func (r *madeRig) container(id, name string, made, started time.Time) {
	r.has["container "+id] = fmt.Sprintf("%s\t/%s\t%s\t%s\t\t\tfalse\t0001-01-01T00:00:00Z\t", id, name, iso(made), iso(started))
}

func (r *madeRig) notes(fresh bool, things ...MadeThing) error {
	_, err := handleLocal(localRequest{Cmd: "task", Chat: r.room.meta.ID, To: "made", Made: &madeAsk{Things: things, Fresh: fresh, Pids: ownPids()}})
	return err
}

func (r *madeRig) states() string {
	var out []string
	for _, m := range r.anyTodo("a").Made {
		out = append(out, m.ID+":"+m.State)
	}
	return strings.Join(out, " ")
}

func (r *madeRig) anyTodo(id string) Todo {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return *r.c.anyTask(id)
}

func (r *madeRig) over() {
	r.reportIn("a", "done", "All is well.")
	for end := time.Now().Add(5 * time.Second); r.anyTodo("a").Done == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			r.t.Fatal("not over")
		}
	}
	r.room.mu.Lock()
	r.room.proc, r.room.lastUse = nil, time.Now()
	r.room.mu.Unlock()
	madeSoon.Wait() // it reads what the test changes next
}

// What a task made goes a day after it, by its ID; the rest, somebody else's above all, stays.
func TestMade(t *testing.T) {
	r := newMadeRig(t)
	now := time.Now()
	thing := func(kind, id string) MadeThing { return MadeThing{Kind: kind, ID: id, Host: testHost} }
	for _, id := range []string{"c-mine", "c-used", "c-again", "c-gone", "c-kept", "c-theirs"} {
		r.container(id, "name-"+id, now, now)
	}
	r.container("c-old", "old", now.Add(-time.Hour), now)
	r.has["volume v1"] = "v1\t" + iso(now) + "\t"
	r.has["volume busy"] = "busy\t" + iso(now) + "\t"
	r.has["image shop:latest"] = "sha256:aaa\t" + iso(now.Add(-time.Hour))
	r.has["image web:latest"] = "sha256:bbb\t" + iso(now)
	if err := r.notes(true, thing(mkContainer, "c-mine"), thing(mkContainer, "c-used"), thing(mkContainer, "c-gone"), thing(mkContainer, "c-kept"),
		thing(mkVolume, "v1"), thing(mkVolume, "busy"), thing(mkImage, "shop:latest"), thing(mkImage, "web:latest")); err != nil {
		t.Fatal(err)
	}
	if err := r.notes(false, thing(mkContainer, "c-old")); err == nil || !strings.Contains(err.Error(), "before this task") {
		t.Error("somebody else's older one is noted: ", err)
	}
	if err := r.notes(false, MadeThing{Kind: mkContainer, ID: "c-theirs", Host: "ssh://far"}); err == nil {
		t.Error("another computer's")
	}
	if err := r.notes(false, MadeThing{Kind: mkElsewhere, ID: "droplet 42 at DigitalOcean"}); err != nil {
		t.Fatal(err)
	}
	if out, err := handleLocal(localRequest{Cmd: "task", Chat: r.room.meta.ID, To: "keep", Key: "name-c-kept", Text: "the user asked for it"}); err != nil {
		t.Fatal(out, err)
	}
	delete(r.has, "container c-gone")
	tidyMade(now.Add(1000 * time.Hour))
	if len(r.cmds) > 0 {
		t.Fatal("removed while the task goes on: ", r.cmds)
	}
	r.over()
	tidyMade(time.Now().Add(scratchIdle - time.Hour))
	if s := r.states(); len(r.cmds) > 0 || !strings.Contains(s, "c-gone:gone") || !strings.Contains(s, "c-mine: ") {
		t.Fatal(r.cmds, s)
	}
	r.container("c-used", "name-c-used", now, now.Add(3*time.Hour))
	r.has["image web:latest"] = "sha256:ccc\t" + iso(now) // built anew by somebody
	r.room.mu.Lock()
	r.room.lastUse = now.Add(-time.Hour)
	r.room.mu.Unlock()
	due := time.Now().Add(scratchIdle + time.Hour)
	tidyMade(due)
	want := "c-mine:removed c-used:used c-gone:gone c-kept:kept v1:removed busy: shop:latest:removed web:latest:other droplet 42 at DigitalOcean:"
	if s := r.states(); s != want {
		t.Errorf("\n%s\n%s", s, want)
	}
	if s := strings.Join(r.cmds, ", "); s != "container c-mine, volume v1, volume busy, image shop:latest" {
		t.Error(s)
	}
	made := r.anyTodo("a").Made
	if i := slices.IndexFunc(made, func(m MadeThing) bool { return m.ID == "busy" }); made[i].Trouble != "volume is in use" {
		t.Error(made[i])
	}
	for _, id := range []string{"c-theirs", "c-old", "c-used", "c-kept"} {
		if r.has["container "+id] == "" {
			t.Error("gone: ", id)
		}
	}
	if s := r.anyTodo("a").short(); s.Made != nil {
		t.Error("in every row of the list")
	}
}

// Not while a task that goes on from it is there, nor while another works in the same copy.
func TestMadeNeeded(t *testing.T) {
	r := newMadeRig(t)
	now := time.Now()
	r.container("c1", "one", now, now)
	if err := r.notes(true, MadeThing{Kind: mkContainer, ID: "c1", Host: testHost}); err != nil {
		t.Fatal(err)
	}
	r.over()
	room := r.anyTodo("a").Room
	r.c.mu.Lock()
	m := r.c.anyTask("a").Made[0]
	m.Copy = 2
	r.c.setMade("a", m) // never in place: tidyMade, begun by the report, reads the same list without the lock
	r.c.todos = append(r.c.todos, Todo{ID: "next", Room: room, Skipped: "which?"})
	r.c.mu.Unlock()
	due := time.Now().Add(scratchIdle + time.Hour)
	if tidyMade(due); len(r.cmds) > 0 {
		t.Fatal("the next one needs it")
	}
	r.c.mu.Lock()
	r.c.todos = r.c.todos[:len(r.c.todos)-1]
	r.c.mu.Unlock()
	other := newChat(ChatMeta{ID: newUUID(), Of: r.c.meta.ID, Copy: 2})
	other.state.Status = "working"
	chatsMu.Lock()
	rooms[other.meta.ID] = other
	chatsMu.Unlock()
	if tidyMade(due); len(r.cmds) > 0 {
		t.Fatal("another works in that copy")
	}
	chatsMu.Lock()
	delete(rooms, other.meta.ID)
	chatsMu.Unlock()
	if tidyMade(due); len(r.cmds) != 1 {
		t.Fatal(r.cmds, r.states())
	}
}

// A process: only from the session itself, and never by a number that somebody else has got.
func TestMadeProcess(t *testing.T) {
	r := newMadeRig(t)
	t.Setenv("MADE_AGENT", "1")
	start := func(chat string) int { // under a program, as an agent's are: what the server starts itself is a part of the app
		shell := inSession(t, chat, os.Args[0], "-test.run", "^TestMadeAgent$")
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if kids := under(shell.Process.Pid, 1, processes()); len(kids) == 3 {
				return kids[0].pid
			}
		}
		t.Fatal("it doesn't start")
		return 0
	}
	mine, theirs := start(r.room.meta.ID), start("bbbbbbbb-2222-4333-8444-555555555555")
	of := func(pid int) MadeThing { return MadeThing{Kind: mkProcess, ID: strconv.Itoa(pid)} }
	if err := r.notes(true, of(theirs)); err == nil {
		t.Error("another session's is noted")
	}
	if err := r.notes(false, MadeThing{Kind: mkProcess, ID: strconv.Itoa(os.Getpid())}); err == nil {
		t.Error("the server itself is noted")
	}
	m, _, err := of(mine).look()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.notes(true, of(mine)); err != nil {
		t.Fatal(err)
	}
	kids := under(mine, 1, processes())
	if len(kids) == 0 {
		t.Fatal("no children")
	}
	other := m
	other.Born -= 60_000
	if now, _, _ := m.look(); other.same(now) || !m.same(now) {
		t.Error("told apart wrongly")
	}
	r.over()
	r.room.mu.Lock()
	r.room.lastUse = time.Now().Add(-time.Hour)
	r.room.mu.Unlock()
	tidyMade(time.Now().Add(scratchIdle + time.Hour))
	if s := r.states(); !strings.HasSuffix(s, ":removed") {
		t.Error(s)
	}
	for _, p := range processes() {
		if (p.pid == mine || p.pid == kids[0].pid) && !strings.HasPrefix(p.stat, "Z") {
			t.Error("still runs: ", p)
		}
	}
	if _, _, err := of(theirs).look(); err != nil {
		t.Error("the other one is gone: ", err)
	}
}

// Not a test: the agent of TestMadeProcess. macOS shows the environment of this one, and not of its own sh.
func TestMadeAgent(t *testing.T) {
	if os.Getenv("MADE_AGENT") != "" {
		exec.Command("/bin/sh", "-c", "sleep 71 & sleep 71; true").Run()
	}
}

func TestMadeNow(t *testing.T) {
	none := func(string) bool { return false }
	all := func(string) bool { return true }
	id := strings.Repeat("ab", 32)
	set := func(kind, tool string, ids ...string) map[string]map[string]MadeThing {
		m := map[string]MadeThing{}
		for _, s := range ids {
			id, name, _ := strings.Cut(s, " ")
			m[id] = MadeThing{Kind: kind, Tool: tool, ID: id, Name: name}
		}
		return map[string]map[string]MadeThing{kind + " " + tool: m}
	}
	for _, x := range []struct {
		cmd, out      string
		before, after map[string]map[string]MadeThing
		fails         bool
		own           func(string) bool
		ours, unsure  int
	}{
		{"docker run -d redis", id + "\n", set(mkContainer, ""), set(mkContainer, "", id+" odd_name", "ffff theirs"), false, none, 1, 1},
		{"docker run -d redis", id + "\n", nil, set(mkContainer, "", id+" odd_name"), false, none, 0, 0}, // nobody knows what was there before
		{"docker run --name web --link db nginx", "", set(mkContainer, ""), set(mkContainer, "", id+" web", "ffff db"), false, none, 1, 1},
		{"docker run -d --name web nginx", "name /web is in use by " + id, set(mkContainer, ""), set(mkContainer, "", id+" web"), true, none, 0, 1},
		{"docker volume create data", "data\n", set(mkVolume, "", "data"), set(mkVolume, "", "data"), false, none, 0, 0}, // it was there
		{"docker volume create data", "data\n", set(mkVolume, ""), set(mkVolume, "", "data", "other"), false, none, 1, 1},
		{"docker run --rm -v data:/d -v /etc:/e x", "", set(mkVolume, ""), set(mkVolume, "", "data"), false, none, 1, 0},
		{"docker build -t shop .", "", set(mkImage, ""), set(mkImage, "", "shop:latest", "sha256:12", "other:latest"), false, none, 1, 1},
		{"sh -c 'cd x && docker build --tag=reg.io:5000/shop:2 .'", "", set(mkImage, ""), set(mkImage, "", "reg.io:5000/shop:2"), false, none, 1, 0},
		{"docker compose up -d", ` Volume "shop_db"  Created` + "\n", set(mkVolume, ""), set(mkVolume, "", "shop_db"), false, none, 0, 1}, // the project's own data
		{"docker compose up -d", " Volume shop_db  Created\n", set(mkVolume, ""), set(mkVolume, "", "shop_db"), false, all, 1, 0},
		{"docker compose up -d", " Container shop-db-1  Created\n Container shop-web-1  Running\n", set(mkContainer, ""), set(mkContainer, "", "aa shop-db-1", "bb shop-web-1"), false, none, 1, 1},
		{"xcrun simctl create test iPhone-17", "EC6346C4-53F9-4513-8C08-724FF4AFEF4A\n", set(mkSimulator, ""), set(mkSimulator, "", "EC6346C4-53F9-4513-8C08-724FF4AFEF4A test", "AAAA test"), false, none, 1, 1},
		{"multipass launch 24.04 --name lab", "", set(mkVM, "multipass"), set(mkVM, "multipass", "lab", "bench"), false, none, 1, 1},
		{"multipass launch", "Launched: keen-yak\n", set(mkVM, "multipass"), set(mkVM, "multipass", "keen-yak"), false, none, 1, 0},
		{"tart clone base lab", "", set(mkVM, "tart"), set(mkVM, "tart", "/h/vms/lab lab"), false, none, 1, 0},
		{"./setup.sh", "", set(mkContainer, ""), set(mkContainer, "", id+" web"), false, none, 0, 1},
	} {
		argv := strings.Fields(x.cmd)
		if strings.HasPrefix(x.cmd, "sh -c '") {
			argv = []string{"sh", "-c", strings.Trim(x.cmd[len("sh -c "):], "'")}
		}
		ours, unsure := madeNow(x.before, x.after, argv, x.out, !x.fails, x.own)
		if len(ours) != x.ours || len(unsure) != x.unsure {
			t.Errorf("%s: %v, unsure %v", x.cmd, ours, unsure)
		}
	}
}

// A machine of multipass is known by its ssh key. Its age only `multipass exec` tells, which may be shut out: then what hegemon make
// has seen appear is noted all the same, and what an agent only names isn't.
func TestMadeMultipass(t *testing.T) {
	r := newMadeRig(t)
	const off = `{"list":[{"name":"lab","state":"Stopped","ipv4":[]}]}`
	const on = `{"list":[{"name":"old","state":"Deleted","ipv4":[]},{"name":"lab","state":"Running","ipv4":["10.0.0.5","172.17.0.1"]}]}`
	list, key, born := on, "AAAAkey1", ""
	var did []string
	madeRun = func(_ time.Duration, _ []string, name string, args ...string) (string, error) {
		switch {
		case name == "/usr/bin/ssh-keyscan" && args[len(args)-1] == "10.0.0.5":
			return "10.0.0.5 ssh-ed25519 " + key, nil
		case name == "multipass" && args[0] == "list":
			return list, nil
		case name == "multipass" && args[0] == "exec" && slices.Contains(args, "journalctl"):
			return "-1 a Sat 2025-12-20 10:00:00 UTC Sat 2025-12-20 11:00:00 UTC\n 0 b Sun 2025-12-21 10:00:00 UTC Sun 2025-12-21 10:01:00 UTC", nil
		case name == "multipass" && args[0] == "exec" && born != "":
			return born, nil
		case name == "multipass" && args[0] == "start":
			list = on
			return "", nil
		case name == "multipass" && args[0] == "delete":
			did = append(did, args[len(args)-1])
			list = `{"list":[]}`
			return "", nil
		}
		return "", errors.New("No route to host")
	}
	lab := MadeThing{Kind: mkVM, Tool: "multipass", ID: "lab"}
	if err := r.notes(false, lab); err == nil || !strings.Contains(err.Error(), "remove it yourself") {
		t.Fatal(err)
	}
	born = strconv.FormatInt(time.Now().Add(-48*time.Hour).Unix(), 10)
	if err := r.notes(false, lab); err == nil || !strings.Contains(err.Error(), "before this task's work") {
		t.Fatal(err)
	}
	born = strconv.FormatInt(time.Now().Unix(), 10)
	if err := r.notes(false, lab); err != nil {
		t.Fatal(err)
	}
	born = ""
	if err := r.notes(true, lab); err != nil {
		t.Fatal(err)
	}
	if err := r.notes(true, MadeThing{Kind: mkVM, Tool: "multipass", ID: "old"}); err == nil {
		t.Fatal("a deleted one is noted")
	}
	r.c.mu.Lock()
	r.c.finishTask(r.c.anyTask("a").ID, "Done.")
	m := r.c.anyTask("a").Made[0]
	m.Power = "off"
	r.c.mu.Unlock()
	r.room.mu.Lock()
	r.room.proc, r.room.state.Status = nil, "idle"
	r.room.mu.Unlock()
	madeSoon.Wait() // it reads what the test changes next
	again := func() {
		r.c.mu.Lock()
		r.c.setMade(r.c.anyTask("a").ID, m)
		r.c.mu.Unlock()
	}
	later := time.Now().Add(scratchLong + time.Hour)
	again()
	list, key = off, "AAAAkey2" // another machine under its name
	if tidyMade(later); r.states() != "lab:other" || did != nil {
		t.Fatal(r.states(), did)
	}
	again()
	list, key = off, ""
	if tidyMade(later); r.states() != "lab:unsure" || did != nil { // it doesn't say who it is
		t.Fatal(r.states(), did)
	}
	again()
	list, key = off, "AAAAkey1"
	if tidyMade(later); r.states() != "lab:removed" || !slices.Equal(did, []string{"lab"}) {
		t.Fatal(r.states(), did)
	}
}

// With the real programs, where they're there: made by one task and forgotten, another's of the same kind beside it.
// HEGEMON_MADE=docker,simulator,vm; the machine takes minutes, and an image of 600 MB the first time.
func TestMadeDocker(t *testing.T)    { madeReal(t, "docker") }
func TestMadeSimulator(t *testing.T) { madeReal(t, "simulator") }
func TestMadeVM(t *testing.T)        { madeReal(t, "vm") }

func madeReal(t *testing.T, what string) {
	if !strings.Contains(os.Getenv("HEGEMON_MADE"), what) {
		t.Skip("HEGEMON_MADE=" + what)
	}
	bin, _ := realUse(t)
	path := os.Getenv("PATH")
	r := newAutoRig(t)
	t.Setenv("PATH", path)
	r.look("a")
	r.doing("a")
	room := r.room("a")
	r.c.mu.Lock()
	r.c.anyTask("a").Runs = []TaskRun{{Started: time.Now().UnixMilli()}}
	r.c.mu.Unlock()
	go serveLocal(socketPath())
	for end := time.Now().Add(5 * time.Second); !there(socketPath()) && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
	}
	run := func(args ...string) string {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = append(os.Environ(), room.localEnv()...)
		began := time.Now()
		out, err := cmd.CombinedOutput()
		t.Logf("%v: %v, %s\n%s", args, err, time.Since(began).Round(time.Millisecond), out)
		if err != nil {
			t.Fatal(args, err)
		}
		return strings.TrimSpace(string(out))
	}
	tag := "hgm-made-" + strconv.Itoa(os.Getpid())
	var kinds, theirs []string
	shut := "" // while it's there, multipass exec doesn't get in
	is := func(args ...string) bool { return exec.Command(args[0], args[1:]...).Run() == nil }
	if what == "docker" && is("docker", "image", "inspect", "debian:trixie-slim") {
		t.Cleanup(func() {
			for _, args := range [][]string{{"rm", "-f", tag + "-theirs", tag + "-c"}, {"network", "rm", tag + "-n"}, {"volume", "rm", tag + "-theirs", tag + "-v"}, {"image", "rm", tag + ":1"}} {
				exec.Command("docker", args...).Run()
			}
		})
		dir := t.TempDir()
		write(t, filepath.Join(dir, "Dockerfile"), "FROM debian:trixie-slim\nRUN echo "+tag+" > /x\n")
		run("docker", "run", "-d", "--name", tag+"-theirs", "debian:trixie-slim", "sleep", "600")
		run("docker", "volume", "create", tag+"-theirs")
		run(bin, "make", "--", "docker", "build", "-q", "-t", tag+":1", dir)
		run(bin, "make", "--", "docker", "volume", "create", tag+"-v")
		run(bin, "make", "--", "docker", "network", "create", tag+"-n")
		run(bin, "make", "--", "docker", "run", "-d", "--name", tag+"-c", "-v", tag+"-v:/v", "--network", tag+"-n", tag+":1", "sleep", "600")
		run(bin, "make", "--", "docker", "volume", "create", tag+"-theirs") // there already: not its own
		kinds = append(kinds, mkImage, mkVolume, mkNetwork, mkContainer)
		theirs = append(theirs, "docker container inspect "+tag+"-theirs", "docker volume inspect "+tag+"-theirs")
	}
	if out, err := exec.Command("xcrun", "simctl", "list", "devicetypes").Output(); what == "simulator" && err == nil && strings.Contains(string(out), "iPhone-17)") {
		const kind = "com.apple.CoreSimulator.SimDeviceType.iPhone-17"
		other := run("sh", "-c", "xcrun simctl create "+tag+" "+kind+" 2>/dev/null")
		t.Cleanup(func() { exec.Command("xcrun", "simctl", "delete", other).Run() })
		mine := run("sh", "-c", "'"+bin+"' make -- xcrun simctl create "+tag+" "+kind+" 2>/dev/null")
		t.Cleanup(func() { exec.Command("xcrun", "simctl", "delete", mine).Run() })
		run("xcrun", "simctl", "boot", mine)
		kinds = append(kinds, mkSimulator)
		theirs = append(theirs, "xcrun simctl list devices | grep -q "+other)
	}
	if what == "vm" {
		// macOS doesn't always let it into the machine from under the server: all has to go without.
		real, err := exec.LookPath("multipass")
		if err != nil {
			t.Skip("no multipass here")
		}
		dir := t.TempDir()
		shut = filepath.Join(dir, "shut")
		write(t, shut, "")
		write(t, filepath.Join(dir, "multipass"), "#!/bin/sh\n[ \"$1\" = exec ] && [ -e '"+shut+"' ] && { echo \"exec failed: ssh connection failed: 'Failed to connect: No route to host'\" >&2; exit 2; }\nexec '"+real+"' \"$@\"\n")
		os.Chmod(filepath.Join(dir, "multipass"), 0o755)
		t.Setenv("PATH", dir+":"+path)
		run(bin, "make", "--", "multipass", "launch", "--name", tag, "--disk", "5G", "--memory", "1G", "--cpus", "1")
		t.Cleanup(func() { exec.Command("multipass", "delete", "--purge", tag).Run() })
		run("multipass", "stop", tag) // it has to be started again to say who it is
		kinds = append(kinds, mkVM)
	}
	if len(kinds) == 0 {
		t.Skip("no " + what + " here")
	}
	kinds = append(kinds, mkProcess)
	stays := exec.Command(bin, "make", "--", "/bin/sleep", "600")
	stays.Env = append(os.Environ(), room.localEnv()...)
	if err := stays.Start(); err != nil {
		t.Fatal(err)
	}
	go stays.Wait()
	made := func() (l []MadeThing) {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.c.anyTask("a").Made
	}
	for end := time.Now().Add(20 * time.Second); len(made()) < len(kinds) && time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
	}
	var got []string
	for _, m := range made() {
		got = append(got, m.Kind)
	}
	if !slices.Equal(got, kinds) {
		t.Fatalf("noted %v, not %v", got, kinds)
	}
	r.c.mu.Lock() // not by a report: Claude in it is long quiet by now, so the task may stand as asking
	r.c.finishTask(r.c.anyTask("a").ID, "Done.")
	r.c.mu.Unlock()
	time.Sleep(time.Second)
	room.mu.Lock()
	room.proc, room.state.Status = nil, "idle"
	room.mu.Unlock()
	tidyMade(time.Now().Add(scratchLong + time.Hour))
	if shut != "" {
		m := made()[0]
		if m.State != madeUnsure {
			t.Errorf("%+v", m)
		}
		os.Remove(shut)
		m.State = ""
		r.c.mu.Lock()
		r.c.setMade(r.c.anyTask("a").ID, m)
		r.c.mu.Unlock()
	}
	tidyMade(time.Now().Add(3 * scratchLong)) // what ran was only turned off
	for _, m := range made() {
		if m.State != madeRemoved {
			t.Errorf("%+v", m)
		}
		if _, _, err := m.look(); !errors.Is(err, errGone) {
			t.Error("it's there: ", m.label(), err)
		}
	}
	for _, s := range theirs {
		if out, err := exec.Command("/bin/sh", "-c", s).CombinedOutput(); err != nil {
			t.Errorf("somebody else's is gone: %s: %s", s, out)
		}
	}
}
