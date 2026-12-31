package main

// The server as the person at this computer runs it, without a terminal: the Mac app's settings start these commands of the
// program itself (docs/control.md). They need no relay and no internet, and all but the folder's change no server either:
// it's when it doesn't answer that they're needed most.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// What the server is doing, seen from outside.
const (
	stateNone     = "none"     // no service is installed
	stateStopped  = "stopped"  // the service is there, and the system doesn't run it: switched off in Login Items, say
	stateFailing  = "failing"  // the system starts it, and it ends again
	stateStarting = "starting" // it has just been started and doesn't answer yet
	stateSilent   = "silent"   // it runs, and doesn't answer
	stateRunning  = "running"
)

const (
	startTime  = time.Minute     // reading the chats may take that long before it answers
	silentWait = 5 * time.Second // for one answer
)

// serverNow is the server's own part of the status.
type serverNow struct {
	Version  string   `json:"version"` // "" for one built from the sources
	Since    int64    `json:"since"`   // unix ms
	Online   bool     `json:"online"`  // connected to the relay, so the phone reaches it
	Working  []string `json:"working"` // what a restart would interrupt: projects' and tasks' names
	Until    int64    `json:"until,omitempty"`
	Newer    string   `json:"newer,omitempty"` // is out, and couldn't be installed by itself
	NewerWhy string   `json:"newer_why,omitempty"`
}

type controlStatus struct {
	State   string     `json:"state"`
	Program string     `json:"program,omitempty"`
	Version string     `json:"version"` // the installed program's: after an update it may be ahead of the server's
	Built   bool       `json:"built"`   // from the sources: updated and removed by hand
	Folder  string     `json:"folder"`  // of the projects
	Log     string     `json:"log"`
	Latest  string     `json:"latest,omitempty"` // --check: what's out
	Update  bool       `json:"update"`           // and it's newer than the installed one
	Offline bool       `json:"offline,omitempty"`
	Server  *serverNow `json:"server,omitempty"`
}

var startedAt = time.Now()

func serverStatus() serverNow {
	s := serverNow{Version: version, Since: startedAt.UnixMilli(), Working: workNames(atWork())}
	relayStatus.Lock()
	s.Online = relayStatus.connected
	relayStatus.Unlock()
	if since := updateSince.Load(); since != 0 { // a new version waits: it restarts by itself, by then
		s.Until = time.Unix(0, since).Add(updateMost).UnixMilli()
	}
	s.Newer, s.NewerWhy = newerNow()
	return s
}

// workNames is what a person would miss: not what's over in seconds.
func workNames(ws []work) []string {
	out := []string{}
	for _, w := range ws {
		name, _, _ := strings.Cut(w.what, ", in the background: ")
		name = strings.TrimPrefix(strings.TrimPrefix(name, "the chat of "), "the task ")
		if !w.soon && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// controlLocal answers what only the person's own programs ask, on the socket itself: not by an agent's mail (codex_tasks.go), and
// not held up by a stop under way.
func controlLocal(r localRequest) (a localReply, mine bool) {
	switch r.Cmd {
	case "status":
		data, _ := json.Marshal(serverStatus())
		return localReply{Out: string(data)}, true
	case "root":
		n, err := moveRoot(r.Text, r.Hold)
		if err != nil {
			return localReply{Error: err.Error()}, true
		}
		return localReply{Out: strconv.Itoa(n)}, true
	}
	return a, false
}

func askSoon(r localRequest, wait time.Duration) (a localReply, err error) {
	conn, err := net.DialTimeout("unix", socketPath(), wait)
	if err != nil {
		return a, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(wait))
	if err := json.NewEncoder(conn).Encode(r); err != nil {
		return a, err
	}
	return a, json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&a)
}

func askStatus(wait time.Duration) (*serverNow, bool) {
	a, err := askSoon(localRequest{Cmd: "status"}, wait)
	if err != nil {
		return nil, false
	}
	var s serverNow
	if json.Unmarshal([]byte(a.Out), &s) != nil {
		return nil, true // it answers, but it's from before this: it says "no such chat"
	}
	return &s, true
}

// serviceState puts together what the system says of the service and whether the server answers.
func serviceState(program string, pid int, registered, answers bool, age time.Duration) string {
	switch {
	case answers:
		return stateRunning
	case pid != 0 && age < startTime:
		return stateStarting
	case pid != 0:
		return stateSilent
	case registered:
		return stateFailing
	case program != "":
		return stateStopped
	}
	return stateNone
}

func statusNow(check bool) controlStatus {
	s := controlStatus{Program: serviceProgram(), Folder: tildePath(conf().ProjectsDir), Log: logPath()}
	at := s.Program
	if at == "" {
		at, _ = os.Executable()
	}
	if s.Version = programVersion(at); s.Version == builtHere {
		s.Version, s.Built = "", true
	}
	var answers bool
	s.Server, answers = askStatus(silentWait)
	pid, file := serviceJob(serviceName())
	s.State = serviceState(s.Program, pid, file != "", answers, processAge(pid))
	if check && !s.Built {
		if r, err := latestRelease(); err != nil {
			s.Offline = true
		} else {
			s.Latest, s.Update = r.version, s.Version == "" || newer(r.version, s.Version)
		}
	}
	return s
}

// processAge is 0 for one that isn't there.
func processAge(pid int) time.Duration {
	if pid == 0 {
		return 0
	}
	out, _ := exec.Command("/bin/ps", "-o", "etime=", "-p", strconv.Itoa(pid)).Output()
	return parseAge(strings.TrimSpace(string(out)))
}

// parseAge reads what ps says: [[days-]hours:]minutes:seconds.
func parseAge(s string) time.Duration {
	days, rest, ok := strings.Cut(s, "-")
	if !ok {
		days, rest = "0", s
	}
	n, _ := strconv.Atoi(days)
	total := time.Duration(n) * 24 * time.Hour
	part, unit := strings.Split(rest, ":"), time.Second
	for i := len(part) - 1; i >= 0; i-- {
		n, _ := strconv.Atoi(part[i])
		total += time.Duration(n) * unit
		unit *= 60
	}
	return total
}

func takeFlag(args []string, name string) ([]string, bool) {
	left := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == name })
	return left, len(left) < len(args)
}

func cmdStatus(args []string) error {
	args, asJSON := takeFlag(args, "--json")
	args, check := takeFlag(args, "--check")
	if len(args) > 0 {
		return errors.New("usage: hegemon status [--check] [--json]; --check asks whether a newer version is out")
	}
	s := statusNow(check)
	if asJSON {
		setupSay{true, os.Stdout}.object(s)
		return nil
	}
	words := map[string]string{
		stateNone: "isn't installed as a service (hegemon install)", stateStopped: "doesn't run (hegemon restart starts it)",
		stateFailing: "ends as soon as it's started; its log says why: " + s.Log, stateStarting: "is starting",
		stateSilent: "runs, but doesn't answer (hegemon restart)", stateRunning: "runs",
	}
	fmt.Println("The server " + words[s.State])
	if s.Built {
		fmt.Println("Version: built from the sources")
	} else {
		fmt.Println("Version: " + s.Version)
	}
	if n := s.Server; n != nil {
		fmt.Println("Since: " + time.UnixMilli(n.Since).Format("2006-01-02 15:04"))
		if !n.Online {
			fmt.Println("No connection to the relay: only devices in the same network reach it now")
		}
		if len(n.Working) > 0 {
			fmt.Println("At work: " + strings.Join(n.Working, ", "))
		}
	}
	if s.Update {
		fmt.Println(s.Latest + " is out: hegemon update")
	}
	fmt.Println("New projects go to: " + s.Folder)
	fmt.Println("Log: " + s.Log)
	return nil
}

func (s setupSay) object(v any) {
	data, _ := json.Marshal(v)
	fmt.Fprintf(s.to, "%s\n", data)
}

// ---- restarting ----

// cmdRestart restarts the server the way the rest does it (docs/restart.md): what's at work is stopped between two commands if it can be,
// within a minute, and goes on by itself. One that doesn't answer is ended, one that doesn't run is started.
func cmdRestart(args []string) error {
	args, asJSON := takeFlag(args, "--json")
	if len(args) > 0 {
		return errors.New("usage: hegemon restart [--json]")
	}
	os.Unsetenv("HEGEMON_SOCKET") // of the chat it may be run from
	os.Unsetenv("HEGEMON_MAIL")
	say := setupSay{asJSON, os.Stdout}
	err := restartServer(say)
	if err != nil && asJSON {
		code := "other"
		var se setupError
		if errors.As(err, &se) {
			code = se.code
		}
		say.line(map[string]any{"error": code, "text": err.Error()})
		os.Exit(1)
	}
	return err
}

func restartServer(say setupSay) error {
	if err := trialKept(); err != nil {
		return setupFails("trial", "%v", err)
	}
	program := serviceProgram()
	if program == "" {
		return setupFails("none", "no service is installed here: hegemon install")
	}
	label := serviceName()
	pid, file := serviceJob(label)
	if pid == 0 {
		say.step("starting", "Starting the server")
		if _, err := installService(program, setupPath(say.json), logPath()); err != nil {
			return setupFails("service", "%v", err)
		}
	} else {
		_, answers := askStatus(silentWait)
		if !answers && processAge(pid) < startTime { // it's reading the chats: ending it would only begin that anew
			say.step("starting", "The server is just starting")
			if awaitServer(startTime) == nil {
				say.step("running", "✓ It runs")
				return nil
			}
		}
		if answers {
			say.step("waiting", "Waiting for a good moment, a minute at most. What's cut off goes on by itself after the start")
			syscall.Kill(pid, syscall.SIGUSR1)
			if !gone(pid, 90*time.Second) {
				answers = false
			}
		}
		if !answers {
			say.step("ending", "It doesn't answer: ending it")
			syscall.Kill(pid, syscall.SIGTERM) // saves the chats, if it still can
			if !gone(pid, 15*time.Second) {
				syscall.Kill(pid, syscall.SIGKILL)
				gone(pid, 5*time.Second)
			}
		}
		say.step("starting", "Starting it again")
		if err := revive(pid, 15*time.Second, func() int { p, _ := serviceJob(label); return p }, func() error { return registerService(label, file) }); err != nil {
			return setupFails("service", "%v", err)
		}
	}
	if !comesUp(label) {
		// A new version just put in place, and not tried by a server at work: the one before is still beside it.
		if watchNew(program, 20*time.Second, 25*time.Second, func() (int, string) { return serviceJob(label) }) {
			registerService(label, file)
			if comesUp(label) {
				return setupFails("back", "the new version doesn't start, so the one before is back and runs")
			}
		}
		return setupFails("start", "the server doesn't start; its log: %s", logPath())
	}
	say.step("running", "✓ It runs")
	return nil
}

// comesUp waits for the server's first answer: for as long as it reads the chats, but not when it ends again and again.
func comesUp(label string) bool {
	for start := time.Now(); time.Since(start) < startTime; time.Sleep(300 * time.Millisecond) {
		if _, answers := askStatus(silentWait); answers {
			return true
		}
		if pid, _ := serviceJob(label); time.Since(start) > 15*time.Second && processAge(pid) < 5*time.Second {
			return false
		}
	}
	return false
}

func gone(pid int, wait time.Duration) bool {
	for end := time.Now().Add(wait); syscall.Kill(pid, 0) == nil; time.Sleep(200 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

// ---- the folder for new projects ----

// cmdFolder shows the projects' folder, or makes another one that.
func cmdFolder(args []string) error {
	args, asJSON := takeFlag(args, "--json")
	args, check := takeFlag(args, "--check") // whether it could be, and how many projects would stay; for the app's question
	if len(args) > 1 || check && len(args) == 0 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
		return errors.New("usage: hegemon folder [<folder>]")
	}
	say := setupSay{asJSON, os.Stdout}
	if len(args) == 0 {
		say.folder(-1)
		return nil
	}
	if os.Getenv("HEGEMON_CHAT") != "" {
		return errors.New("where new projects go is the user's to change, not an agent's")
	}
	dir := expandHome(args[0])
	if !filepath.IsAbs(dir) {
		here, err := os.Getwd()
		if err != nil {
			return err
		}
		dir = filepath.Join(here, dir)
	}
	a, err := askSoon(localRequest{Cmd: "root", Text: dir, Hold: check}, time.Minute)
	switch {
	case err != nil:
		err = errors.New("the server doesn't answer, and it's the one that changes the folder: hegemon restart, then again")
	case a.Error != "":
		err = errors.New(a.Error)
	}
	if err != nil {
		if asJSON {
			say.line(map[string]any{"error": "folder", "text": err.Error()})
			os.Exit(1)
		}
		return err
	}
	n, _ := strconv.Atoi(a.Out)
	if check {
		say.line(map[string]any{"folder": tildePath(dir), "kept": n})
		return nil
	}
	say.folder(n)
	return nil
}

func (s setupSay) folder(kept int) {
	dir := tildePath(readConfig().ProjectsDir)
	switch {
	case s.json:
		s.line(map[string]any{"folder": dir, "kept": max(kept, 0)})
	case kept < 0:
		fmt.Fprintln(s.to, dir)
	default:
		fmt.Fprintln(s.to, "✓ New projects go to "+dir+" from now on")
		if kept > 0 {
			fmt.Fprintf(s.to, "  The projects there were until now stay on the list, and their folders where they are (%d)\n", kept)
		}
	}
}

// notRoot is why new projects can't go there.
func notRoot(dir string) string {
	home := realPath(homeDir)
	switch {
	case !filepath.IsAbs(dir):
		return "The path has to begin with / or ~"
	case dir == "/" || inFolder(home, dir):
		return tildePath(dir) + " is too much: every folder in it would be a project"
	case guardedFolder(dir):
		return "macOS guards " + tildePath(dir) + " and would keep asking about it: pick a folder outside Documents, the Desktop, iCloud and other disks. One project from there can be connected by itself"
	case inFolder(dir, realPath(stateDir)), inFolder(dir, realPath(copiesRoot())), inFolder(dir, filepath.Join(home, homeOfPrograms)),
		!inFolder(dir, home) && slices.ContainsFunc(foldersOfSystem, func(d string) bool { return inFolder(dir, d) }):
		return "That's a folder for programs, not for projects"
	}
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		return tildePath(dir) + " is a project itself: connect it, and pick the folder it's in, or another"
	}
	return ""
}

// moveRoot: new projects go to that folder from now on, and what's in it is on the list. Those of the folder before are connected
// where they lie (places.go), so nothing leaves the list and nothing is moved. Returns how many those are; with only, that's all it does.
func moveRoot(path string, only bool) (int, error) {
	to := wholePath(path)
	if why := notRoot(to); why != "" {
		return 0, errors.New(why)
	}
	from := conf().ProjectsDir
	if to == realPath(from) {
		return 0, nil
	}
	if fi, err := os.Stat(to); err == nil && !fi.IsDir() {
		return 0, errors.New(tildePath(to) + " isn't a folder")
	} else if err != nil && only {
		return 0, errors.New("There's no folder " + tildePath(to))
	} else if err != nil {
		if err := os.Mkdir(to, 0o755); err != nil {
			return 0, errors.New("There's no folder " + tildePath(to) + ", and it can't be made")
		}
	}
	if syscall.Access(to, 2) != nil {
		return 0, errors.New("Hegemon may not make folders in " + tildePath(to))
	}
	nameDoubles() // each has a name of its own before they're written down

	planning, chatted := chatOf(""), map[string]bool{}
	for _, c := range allChats() {
		c.mu.Lock()
		if !c.meta.Idea && c.meta.Project != "" {
			chatted[c.meta.Project] = true
		}
		c.mu.Unlock()
	}
	if planning != nil {
		planning.mu.Lock()
		defer planning.mu.Unlock()
		if planning.busy() {
			return 0, errors.New(planningName + " is at work in that folder: wait for it, or stop it first")
		}
	}
	stay := map[string]string{}
	for _, p := range allProjects() {
		if _, placed := placeOf(p.Name); !placed {
			stay[p.Name] = realPath(p.Dir)
		}
	}
	for name := range chatted { // whose folder is gone: else one of that name in the new place would be taken for it
		if _, placed := placeOf(name); !placed && stay[name] == "" {
			stay[name] = filepath.Join(realPath(from), name)
		}
	}
	add := map[string]place{}
	for name, dir := range stay {
		if inFolder(to, dir) && !chatted[name] { // the new folder was in it: a folder of projects, no project
			continue
		}
		add[name] = place{Path: dir, Copies: copiesName(dir), File: fileNumber(dir)} // no Added: these were on the list, not new
	}
	if only {
		return len(add), nil
	}
	if err := changePlaces(func(m map[string]place) {
		for n, p := range add {
			m[n] = p
		}
	}); err != nil {
		return 0, err
	}
	if err := setProjectsDir(to); err != nil { // the places do no harm: they're where they'd be anyway
		return 0, err
	}
	if c := planning; c != nil { // it lives in the folder itself
		if c.proc != nil {
			c.proc.stop()
			c.proc = nil
			c.endBackground()
		}
		c.letGo()
		moveClaudeFiles(claudeProjectDir(from), claudeProjectDir(to))
		c.movedFrom(from)
		c.emitMeta()
		c.scheduleSave()
	}
	logRoot(from, to, len(add))
	listChanged()
	return len(add), nil
}
