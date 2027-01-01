package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Room on the computer for what's heavy (hgm-ubqr36; the user, Dec 31: "they should also take into account how far the machine's resources are
// used up. Say, they want to start so many virtual machines that it doesn't fit into the memory"). A big build or a whole test run goes by
// `lunokod heavy -- <command>`, a machine, a simulator or a container by `lunokod make` (make.go): both look at the memory, the disk and
// the processors, and wait in the line of `lunokod use` (line.go) while there's no room. All else runs as ever, and nothing that runs is stopped.
//
// Two at once can't both take the same room: who goes is decided under one lock, and what it's going to take is written down (grant) and
// counted until it can be measured. No server is needed, as with the line. docs/computer-room.md, Room on the computer.

const heavyUsage = `usage: lunokod heavy [--memory 4G] [--disk 10G] -- <command>: runs a big build or a whole test run once the computer has room for it
  without the numbers it counts on 2G of memory and 5G of disk; how things are now: lunokod load`

// roomName is what the line calls it. The app has words of its own for that.
const roomName = "this-computer"

// loadPrompt is an item of its own after madePrompt: at the end of that long one DeepSeek missed it, twice of two.
const loadPrompt = `A big build or a whole test run is never started directly, but by lunokod heavy [--memory 4G] [--disk 10G] -- <the command>: other tasks work on this ` + computer + ` at the same time, and it runs as usual once there's room for it. What lunokod make starts waits for room by itself; if a machine or a container needs more than its command says, lunokod make takes --memory and --disk too. That can take minutes: run both in the background or with a long timeout, and don't go around the wait. Small things, one test or a quick build, run as they are. What's free, and what heavy things run: lunokod load.`

const heavyEnv = "LUNOKOD_HEAVY" // inside one: what it starts has its room already

const (
	gb       = int64(1) << 30
	diskKeep = 5 * gb // never filled further than that by what's heavy
)

// Variables for the tests.
var (
	grantFor  = 2 * time.Minute  // so long what was let go is counted by its word; after that it's in what's measured
	cpuFor    = 30 * time.Second // so long a start's work may not show in the load yet: the next ones go one after another
	passFor   = 5 * time.Minute  // so long a smaller one may go past one that doesn't fit yet
	roomPoll  = time.Second
	cpuWait   = 10 * time.Minute // the processors are only slow, never full
	roomWait  = 30 * time.Minute // for memory and disk
	taskWait  = 10 * time.Minute // a task isn't held longer
	loadAfter = 5 * time.Second  // the server doesn't look more often
	loadGood  = 30 * time.Second // what it saw counts for so long
)

// machine is how the computer stands. Memory is what could still be used without pushing others out, not what's called free: macOS keeps
// that near nothing always.
type machine struct {
	Memory, Free     int64
	Warned           bool // the system warns of its memory, and goes on doing so when it has come free: what's measured counts, with twice the reserve
	Pressed          bool // the system itself says that memory is short: nothing is given
	Disk, DiskFree   int64
	Load             float64 // over the last minute
	Cores            int
	NoMemory, NoLoad bool // couldn't be told (in a sandbox, say): then it keeps nobody waiting
}

// need is what something heavy takes.
type need struct {
	Memory int64 `json:"memory,omitempty"`
	Disk   int64 `json:"disk,omitempty"`
	CPU    bool  `json:"cpu,omitempty"`
}

// lacks is what there isn't enough of, in bytes; for the processors the load in percent of what they do at once.
type lacks struct {
	What string `json:"what"` // memory, disk, cpu
	Need int64  `json:"need,omitempty"`
	Free int64  `json:"free"`
}

// grant is what was let go and may not show in the measures yet.
type grant struct {
	need
	ID    string `json:"id"`
	At    int64  `json:"at"`              // unix ms
	Stays bool   `json:"stays,omitempty"` // what it starts outlives the command: a machine, a container
}

// starts: its work isn't in the measured load yet.
func (g grant) starts(now time.Time) bool {
	return g.CPU && now.Sub(time.UnixMilli(g.At)) < cpuFor
}

// machineEnv names a file with the numbers to go by instead, for tests: none of them loads the computer.
const machineEnv = "LUNOKOD_MACHINE"

func machineIs() (m machine) {
	if path := os.Getenv(machineEnv); path != "" {
		data, _ := os.ReadFile(path)
		if json.Unmarshal(data, &m) != nil {
			return machine{Cores: 1, NoMemory: true, NoLoad: true, Disk: 1 << 62, DiskFree: 1 << 62}
		}
		return m
	}
	m.Cores = runtime.NumCPU()
	var err error
	if m.Memory, m.Free, m.Warned, m.Pressed, err = memoryNow(); err != nil || m.Memory <= 0 {
		m.NoMemory = true
	}
	if m.Load, err = loadNow(); err != nil {
		m.NoLoad = true
	}
	var st syscall.Statfs_t
	if syscall.Statfs(homeDir, &st) == nil {
		m.Disk, m.DiskFree = int64(st.Blocks)*int64(st.Bsize), int64(st.Bavail)*int64(st.Bsize)
	} else {
		m.Disk, m.DiskFree = 1<<62, 1<<62
	}
	return m
}

// loadBeside: the look runs programs, which may take seconds; not where a file is read instead.
func loadBeside() bool { return os.Getenv(machineEnv) == "" }

// keep is the memory that's left to everything else.
func (m machine) keep() int64 { return min(max(m.Memory/20, gb/4), 2*gb) }

// spare is the memory that what's heavy may have.
func (m machine) spare() int64 {
	switch {
	case m.Pressed:
		return 0
	case m.Warned:
		return max(m.Free-2*m.keep(), 0)
	}
	return max(m.Free-m.keep(), 0)
}

// never says that it can't fit even on the empty computer.
func (m machine) never(n need) error {
	if most := m.Memory - m.keep(); !m.NoMemory && n.Memory > most {
		return fmt.Errorf("it wants %s of memory, and this %s has %s in all, %s of it for such things: it will never fit. Give it less, or do it another way", inGB(n.Memory), computer, inGB(m.Memory), inGB(most))
	}
	if most := m.Disk - diskKeep; n.Disk > most {
		return fmt.Errorf("it wants %s of disk, and the whole disk of this %s is %s: it will never fit. Give it less, or do it another way", inGB(n.Disk), computer, inGB(m.Disk))
	}
	return nil
}

// short is what's missing for it now, nil if it fits. given: let go just now, and not in the measures yet.
func (m machine) short(n need, given []grant) *lacks {
	var memory, disk int64
	load, most := m.Load, 2*float64(m.Cores)
	for _, g := range given {
		memory, disk = memory+g.Memory, disk+g.Disk
		if g.starts(time.Now()) { // beside one that only starts there has to be room really
			load, most = load+float64(m.Cores)/2, float64(m.Cores)
		}
	}
	if n.Memory > 0 && !m.NoMemory {
		free := m.spare()
		if memoryGives && !m.Warned && !m.Pressed { // while macOS doesn't complain, it finds room for something small
			free = max(free, 2*gb)
		}
		if memoryGives && m.Warned && memory == 0 && n.Memory <= 2*gb { // something small goes into the reserve, one at a time: else all stand with 2.4 GB free
			free = max(free, m.Free)
		}
		if free -= memory; n.Memory > free {
			return &lacks{"memory", n.Memory, max(free, 0)}
		}
	}
	if free := m.DiskFree - diskKeep - disk; n.Disk > 0 && n.Disk > free {
		return &lacks{"disk", n.Disk, max(free, 0)}
	}
	if n.CPU && !m.NoLoad && load > most {
		return &lacks{"cpu", 0, int64(100 * load / float64(m.Cores))}
	}
	return nil
}

// takes: of what the other one lacks.
func (n need) takes(what string) bool {
	switch what {
	case "memory":
		return n.Memory > 0
	case "disk":
		return n.Disk > 0
	}
	return n.CPU
}

// fitsLater: there will be room for it once the heavy commands that run now are over. If not, it waits for something else (the user's own
// programs, say), and holding others back wouldn't bring that closer.
func (m machine) fitsLater(n need, given []grant, line []ticket) bool {
	m.NoLoad = true // the processors come free in any case
	var stay []grant
	for _, g := range given {
		if g.Stays {
			stay = append(stay, g)
		}
	}
	for _, o := range line {
		if o.Held > 0 && o.Need != nil && !slices.ContainsFunc(given, func(g grant) bool { return g.ID == o.ID }) {
			m.Free += o.Need.Memory // it's in what's measured by now; what a build wrote to the disk stays there
		}
	}
	return m.short(n, stay) == nil
}

func (l lacks) String() string {
	switch l.What {
	case "cpu":
		return fmt.Sprintf("the processors are overloaded, %d%%", l.Free)
	case "disk":
		return fmt.Sprintf("not enough disk: it needs %s, %s can be given", inGB(l.Need), inGB(l.Free))
	}
	return fmt.Sprintf("not enough memory: it needs %s, %s can be given", inGB(l.Need), inGB(l.Free))
}

func inGB(n int64) string {
	if n < 10*gb && n%gb != 0 {
		return strconv.FormatFloat(float64(n)/float64(gb), 'f', 1, 64) + " GB"
	}
	return strconv.FormatInt((n+gb/2)/gb, 10) + " GB"
}

// bytesOf reads "4G", "512M", "2.5GiB"; a bare number is in `bare`.
func bytesOf(s string, bare int64) (int64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	at := strings.IndexFunc(s, func(r rune) bool { return (r < '0' || r > '9') && r != '.' })
	unit := bare
	if at >= 0 {
		switch strings.TrimSpace(s[at:]) {
		case "b":
			unit = 1
		case "k", "kb", "kib":
			unit = 1 << 10
		case "m", "mb", "mib":
			unit = 1 << 20
		case "g", "gb", "gib":
			unit = gb
		case "t", "tb", "tib":
			unit = 1 << 40
		default:
			return 0, false
		}
		s = s[:at]
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 || f*float64(unit) > 1<<60 {
		return 0, false
	}
	return int64(f * float64(unit)), true
}

// ---- the line ----

func roomLock() string   { return filepath.Join(lineDir(), "room.lock") }
func grantsFile() string { return filepath.Join(lineDir(), "room.json") }

// grantsNow leaves out those that are over: what they took is free again.
func grantsNow(now time.Time, line []ticket) (list []grant) {
	data, err := os.ReadFile(grantsFile())
	if err != nil || json.Unmarshal(data, &list) != nil {
		return nil
	}
	return slices.DeleteFunc(list, func(g grant) bool {
		age := now.Sub(time.UnixMilli(g.At))
		return age < 0 || age >= grantFor || !g.Stays && !slices.ContainsFunc(line, func(t ticket) bool { return t.ID == g.ID })
	})
}

// takeRoom lets it go if it's its turn and there's room; else what it waits for.
func (t *ownTicket) takeRoom() (*lacks, error) {
	m := machineIs() // before the lock: it takes a moment, and what's let go meanwhile is in the grants
	f, err := os.OpenFile(roomLock(), os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil { // held for a moment only
		return nil, err
	}
	now := time.Now()
	list := readLine()
	given := grantsNow(now, list)
	for _, o := range list {
		if o.ID == t.ID {
			t.move = o.move
		}
	}
	waited := func(o ticket) time.Duration { return now.Sub(time.Unix(0, o.At)) }
	short := func(o ticket) *lacks {
		if o.Need == nil {
			return nil
		}
		s := m.short(*o.Need, given)
		// Those that have waited long enough go too, but not all of them in one moment: on Dec 31 five did, and the load was 141 for 14 cores.
		if s != nil && s.What == "cpu" && waited(o) >= cpuWait && !slices.ContainsFunc(given, func(g grant) bool { return g.starts(now) }) {
			return nil
		}
		return s
	}
	seen := map[string]*lacks{}
	var stops func(o ticket) *lacks // what it waits for, nil if it goes now
	stops = func(o ticket) *lacks {
		if s, was := seen[o.ID]; was {
			return s
		}
		seen[o.ID] = nil
		s := short(o)
		if s == nil && o.Need != nil {
			for _, a := range o.ahead(list) {
				w := stops(a)
				if w == nil || w.What == "turn" { // that one goes in a moment
					s = &lacks{What: "turn"}
					break
				}
				// The one that merges is never passed, one that has waited long isn't any more where that helps it.
				if l := short(a); l != nil && o.Need.takes(l.What) && (a.Merging || waited(a) >= passFor && m.fitsLater(*a.Need, given, list)) {
					s = l
					break
				}
			}
		}
		seen[o.ID] = s
		return s
	}
	mine := stops(t.ticket)
	if mine != nil {
		return mine, nil
	}
	data, _ := json.Marshal(append(given, grant{*t.Need, t.ID, now.UnixMilli(), t.stays}))
	if err := writeAside(grantsFile(), data); err != nil {
		return nil, err
	}
	t.Held, t.Lacks = now.UnixMilli(), nil
	return nil, t.write()
}

// waitRoom returns once it may start. Never for ever: the processors are waited for for ten minutes, and where memory or disk doesn't come
// free in half an hour the command isn't run at all, and its agent hears why.
func (t *ownTicket) waitRoom(say func(string, ...any)) error {
	said, saidAt, wrote := "", time.Time{}, time.Time{}
	merging := make(chan bool, 1)
	last, lastAt := "", time.Now()
	count := func(what string) { // what it waited for since the look before
		if d := int64(time.Since(lastAt).Seconds()); d > 0 && t.waited != nil {
			if last != "" {
				t.waited[last] += d
			}
			lastAt = lastAt.Add(time.Duration(d) * time.Second)
		}
		last = what
	}
	for ; ; time.Sleep(roomPoll) {
		if !t.alive() {
			continue
		}
		l, err := t.takeRoom()
		if err != nil || l == nil {
			count("")
			return err
		}
		count(l.What)
		if t.Lacks == nil || t.Lacks.What != l.What || *t.Lacks != *l && time.Since(wrote) > 15*time.Second { // the numbers never stand still
			t.Lacks, wrote = l, time.Now()
			t.write()
		}
		s := l.String()
		if l.What == "turn" {
			s = "others that came first go first"
		}
		if time.Since(time.Unix(0, t.At)) >= roomWait {
			return later("not run: no room on this %s for %s: %s. Something smaller, or say what it really needs with --memory and --disk; what's heavy now: lunokod load", computer, inWords(roomWait), s)
		}
		if said == "" { // the server knows whether others wait for it to merge or to install, and puts it first then (goesFirst)
			go func(id string) {
				a, err := askLocal(localRequest{Cmd: "merging", Chat: t.Chat, Key: id})
				merging <- err == nil && a.Error == "" && a.Out != ""
			}(t.ID)
		}
		select {
		case t.Merging = <-merging:
			t.write()
		default:
		}
		if l.What != said || time.Since(saidAt) > 30*time.Second {
			say("waiting for room on this %s, %s (it waits by itself, %s at most; lunokod load shows what's heavy)", computer, s, inWords(roomWait))
			said, saidAt = l.What, time.Now()
		}
	}
}

// enterRoom is for a session's command: it waits, if it has to, and returns what to do when the command is over. Somebody's own terminal
// never waits, nor what runs inside something heavy.
// waited, if it isn't nil, gets the seconds it waited by what was missing.
func enterRoom(n need, stays bool, argv []string, say func(string, ...any), waited map[string]int64) (leave func(), err error) {
	leave = func() {}
	if n == (need{}) || os.Getenv("LUNOKOD_CHAT") == "" || os.Getenv(heavyEnv) != "" {
		return leave, nil
	}
	if err := machineIs().never(n); err != nil {
		return leave, err
	}
	here, _ := os.Getwd()
	os.MkdirAll(locksDir(), 0o700) // of the first one here
	me, err := enterLine(ticket{Names: []string{roomName}, At: time.Now().UnixNano(), Pid: os.Getpid(), Pids: ownPids(), Dir: here, Cmd: clip(oneLine(shellLine(argv)), 200),
		Chat: os.Getenv("LUNOKOD_CHAT"), Run: os.Getenv(runEnv), Within: os.Getenv(usingEnv), Need: &n})
	if err != nil { // a sandbox that closes the line: rather without it than not at all
		say("can't wait in line here (%v), so it runs at once", err)
		return leave, nil
	}
	me.stays, me.waited = stays, waited
	if err := me.waitRoom(say); err != nil {
		me.leave()
		return leave, err
	}
	return me.leave, nil
}

func inWords(d time.Duration) string { return fmt.Sprintf("%d minutes", int(d.Minutes())) }

func sayErr(format string, a ...any) { fmt.Fprintf(os.Stderr, "lunokod: "+format+"\n", a...) }

// roomFlags takes --memory and --disk off, up to the --.
func roomFlags(args []string, n need) (need, []string, error) {
	for len(args) > 0 && args[0] != "--" {
		name, v, has := strings.Cut(args[0], "=")
		if name != "--memory" && name != "--disk" {
			return n, nil, errors.New("only --memory and --disk go before the --, and the command after it")
		}
		if args = args[1:]; !has {
			if len(args) == 0 {
				return n, nil, errors.New("a value for " + name + "?")
			}
			v, args = args[0], args[1:]
		}
		size, ok := bytesOf(v, gb)
		switch {
		case !ok:
			return n, nil, fmt.Errorf("%q isn't a size: 4G, 512M", v)
		case name == "--memory":
			n.Memory = size
		default:
			n.Disk = size
		}
	}
	if len(args) < 2 {
		return n, nil, errors.New("-- and a command are missing")
	}
	return n, args[1:], nil
}

func cmdHeavy(args []string) error {
	n, argv, err := roomFlags(args, need{Memory: 2 * gb, Disk: 5 * gb, CPU: true})
	if err != nil {
		return fmt.Errorf("%v\n%s", err, heavyUsage)
	}
	argv = wholeLine(argv)
	x := needOf(argv) // a simulator's boot ends, and the simulator takes its memory after that
	came := time.Now()
	here, _ := os.Getwd()
	run := heavyRun{At: came.Format(time.RFC3339), Cmd: clip(oneLine(shellLine(argv)), 300), Dir: here, Asked: n.Memory >> 20, Code: -1, For: map[string]int64{}}
	inside := os.Getenv(heavyEnv) != "" // the outer one writes it down
	leave, err := enterRoom(n, x.Memory > 0 && !x.CPU, argv, sayErr, run.For)
	run.Waited = int64(time.Since(came).Seconds())
	if err != nil {
		if !inside {
			run.write()
		}
		return err
	}
	defer leave()
	mark := cmp.Or(os.Getenv(heavyEnv), strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(came.UnixMilli(), 36))
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), heavyEnv+"="+mark)
	var before []process
	if !inside {
		before = processes()
	}
	began := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	passSignals(cmd)
	var watch *memoryWatch
	if !inside {
		watch = watchMemory(cmd.Process.Pid, mark, before)
	}
	err = cmd.Wait()
	if watch != nil {
		run.Ran, run.Code = int64(time.Since(began).Seconds()), cmd.ProcessState.ExitCode()
		watch.end()
		run.Peak, run.Beside, run.Most = watch.peak>>20, watch.beside>>20, watch.most
		run.write()
	}
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		leave()
		os.Exit(max(ended.ExitCode(), 1))
	}
	return err
}

// wholeLine: a line in quotes is the shell's.
func wholeLine(argv []string) []string {
	if len(argv) == 1 && strings.ContainsAny(argv[0], " \t\n;|&<>$") {
		return []string{"/bin/sh", "-c", argv[0]}
	}
	return argv
}

func passSignals(cmd *exec.Cmd) {
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for s := range sig {
			cmd.Process.Signal(s)
		}
	}()
}

// needOf is what a command of `lunokod make` is going to take, by the programs it calls; nothing for one that only makes a volume, say.
func needOf(argv []string) (n need) {
	line := shellLine(argv)
	if len(argv) == 3 && argv[1] == "-c" { // a whole line (wholeLine)
		line = argv[2]
	}
	for _, c := range shellCommands(line) {
		w := c.words
		for len(w) > 0 && (toolName(w[0]) == "sudo" || strings.Contains(w[0], "=")) {
			w = w[1:]
		}
		if len(w) < 2 {
			continue
		}
		size := func(usual, bare int64, flags ...string) int64 {
			for i := range w {
				for _, f := range flags {
					v, ok := strings.CutPrefix(w[i], f+"=")
					if !ok && w[i] == f && i+1 < len(w) {
						v, ok = w[i+1], true
					}
					if b, good := bytesOf(v, bare); ok && good {
						return b
					}
				}
			}
			return usual
		}
		is := func(words ...string) bool { return slices.Contains(words, w[1]) }
		var x need
		switch toolName(w[0]) {
		case "multipass":
			if is("launch") {
				x = need{Memory: size(gb, 1, "--memory", "-m", "--mem"), Disk: size(5*gb, 1, "--disk", "-d")}
			} else if is("start") {
				x = need{Memory: gb}
			}
		case "limactl":
			if is("start", "create") { // its disk grows as it's filled
				x = need{Memory: size(4*gb, gb, "--memory"), Disk: 5 * gb}
			}
		case "tart":
			if is("run") {
				x = need{Memory: tartMemory(w[len(w)-1])}
			} else if is("clone", "create", "import", "pull") {
				x = need{Disk: 5 * gb}
			}
		case "xcrun":
			if is("simctl") && len(w) > 2 && slices.Contains([]string{"create", "clone", "boot", "bootstatus"}, w[2]) {
				x = need{Memory: 4 * gb, Disk: 3 * gb} // measured with iOS 27: 9 to 13 GB by its programs' own count, most of it compressed
			}
		case "docker":
			switch {
			case is("build", "buildx") || is("compose") && slices.Contains(w, "build"):
				x = need{Memory: 2 * gb, Disk: 5 * gb, CPU: true}
			case is("run", "create"):
				x = need{Memory: size(gb/2, 1, "--memory", "-m"), Disk: gb}
			case is("compose") && (slices.Contains(w, "up") || slices.Contains(w, "run")) || filepath.Base(w[0]) == "docker-compose" && is("up", "run"):
				x = need{Memory: gb, Disk: gb}
			}
		}
		n.Memory, n.Disk, n.CPU = n.Memory+x.Memory, n.Disk+x.Disk, n.CPU || x.CPU
	}
	return n
}

// tartMemory is what the machine is set to.
func tartMemory(name string) int64 {
	var in struct {
		Memory int64 `json:"memorySize"`
	}
	data, _ := os.ReadFile(filepath.Join(vmHome("tart"), filepath.Base(name), "config.json"))
	if json.Unmarshal(data, &in) != nil || in.Memory <= 0 {
		return 4 * gb
	}
	return in.Memory
}

// ---- how things are ----

func cmdLoad(args []string) error {
	if len(args) == 1 && args[0] == "past" {
		fmt.Println(heavyLogText())
		return nil
	}
	if len(args) > 0 {
		return errors.New("usage: lunokod load: free memory, disk and processors, and what heavy things run; lunokod load past: what those that are over really took")
	}
	list := readLine()
	fmt.Println(loadText(machineIs(), grantsNow(time.Now(), list), list))
	r := localRequest{Cmd: "load", Chat: os.Getenv("LUNOKOD_CHAT")}
	if a, err := askLocal(r); err == nil && a.Out != "" { // what tasks have made only the server knows
		fmt.Println(a.Out)
	}
	return nil
}

func loadText(m machine, given []grant, list []ticket) string {
	var b strings.Builder
	memory := "can't be told here"
	if !m.NoMemory {
		memory = fmt.Sprintf("%s of %s can still be used", inGB(m.spare()), inGB(m.Memory))
		switch {
		case m.Pressed:
			memory += "; the system says it's short"
		case m.Warned:
			memory += "; the system warns of its memory, so more is kept back"
		}
	}
	load := "can't be told here"
	if !m.NoLoad {
		load = fmt.Sprintf("%d cores, load %.1f (%.0f%%)", m.Cores, m.Load, 100*m.Load/float64(m.Cores))
	}
	fmt.Fprintf(&b, "Memory: %s\nDisk: %s of %s free\nProcessors: %s\n", memory, inGB(m.DiskFree), inGB(m.Disk), load)
	var g need
	for _, x := range given {
		g.Memory, g.Disk = g.Memory+x.Memory, g.Disk+x.Disk
	}
	if g.Memory+g.Disk > 0 {
		fmt.Fprintf(&b, "Of that, started just now and still to take its own: %s of memory, %s of disk\n", inGB(g.Memory), inGB(g.Disk))
	}
	for _, held := range []bool{true, false} {
		head := map[bool]string{true: "Heavy commands that run:", false: "Heavy commands that wait:"}[held]
		for _, t := range list {
			if t.Need == nil || (t.Held > 0) != held {
				continue
			}
			if head != "" {
				b.WriteString(head + "\n")
				head = ""
			}
			fmt.Fprintf(&b, "- %s\n", t.who())
		}
	}
	return strings.TrimSpace(b.String())
}

// madeNowText is the machines, simulators, containers and servers that tasks have made and that are there, as far as is known.
func madeNowText() string {
	var lines []string
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		name := c.name()
		for _, list := range [][]Todo{c.todos, c.doneTodos} {
			for _, t := range list {
				for _, m := range t.Made {
					if (m.State == "" || m.State == madeKept) && slices.Contains([]string{mkVM, mkSimulator, mkContainer, mkProcess}, m.Kind) {
						lines = append(lines, fmt.Sprintf("- %s, by %s in %s", clip(m.label(), 120), t.Key, name))
					}
				}
			}
		}
		c.mu.Unlock()
	}
	if len(lines) == 0 {
		return ""
	}
	slices.Sort(lines)
	if more := len(lines) - 30; more > 0 {
		lines = append(lines[:30], fmt.Sprintf("- and %d more", more))
	}
	return "Made by tasks, and not known to be gone:\n" + strings.Join(lines, "\n")
}

// ---- tasks ----

// overloaded: so much that a new session would only slow all down. Well above what heavy commands wait at: those are what fills it. A mere
// warning of the system counts only if there's little left by our own measure too.
func (m machine) overloaded() bool {
	return !m.NoMemory && (m.Pressed || m.Warned && m.spare() < gb) || !m.NoLoad && m.Load > 4*float64(m.Cores) || m.DiskFree < diskKeep/2
}

var overload struct {
	sync.Mutex
	at    time.Time // looked
	since time.Time // it's so; zero: it isn't
	calm  time.Time // since when it isn't
	held  map[string]time.Time

	seen    time.Time // the last look that has ended
	looking bool      // one is under way (loadKnown)
}

// lookAtLoad: once every few seconds, for all the projects. It runs programs, so never with a lock of a chat.
func lookAtLoad(now time.Time) {
	o := &overload
	o.Lock()
	if age := now.Sub(o.at); age >= 0 && age < loadAfter {
		o.Unlock()
		return
	}
	if now.Sub(o.at) > taskWait { // nobody has looked for long: what was then is over
		o.since, o.calm, o.held = time.Time{}, time.Time{}, nil
	}
	o.at = now
	o.Unlock()
	over := machineIs().overloaded()
	o.Lock()
	defer o.Unlock()
	o.seen = now
	if over {
		if o.calm = (time.Time{}); o.since.IsZero() {
			o.since = now
		}
	} else if o.calm.IsZero() {
		o.calm = now
	}
	if !o.calm.IsZero() && now.Sub(o.calm) >= time.Minute { // a dip isn't the end of it
		o.since, o.held = time.Time{}, nil
	}
}

// tooBusy: the task waits, since the computer is overloaded: ten minutes at most, by its own count and by that of the overload, so that one
// after another doesn't wait anew.
func tooBusy(id string, now time.Time) bool {
	o := &overload
	o.Lock()
	defer o.Unlock()
	if o.since.IsZero() || !o.calm.IsZero() || now.Sub(o.since) >= taskWait {
		return false
	}
	first, was := o.held[id]
	if !was {
		if o.held == nil {
			o.held = map[string]time.Time{}
		}
		first, o.held[id] = now, now
	}
	return now.Sub(first) < taskWait
}
