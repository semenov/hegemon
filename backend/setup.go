package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	goflag "flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

// `lunokod setup` is the second half of the one command that installs Lunokod (relay/install.sh downloads and checks, then runs it
// from the downloaded file): it puts the program in place, has the service run, and goes on with the code. Run again it
// updates. With --json it asks nothing and prints a line of JSON for each step, for the app (docs/release.md).

// setupError carries a word a program can go by; the words are in docs/release.md.
type setupError struct {
	code string
	err  error
}

func (e setupError) Error() string { return e.err.Error() }

func setupFails(code, format string, args ...any) error {
	return setupError{code, fmt.Errorf(format, args...)}
}

type setupSay struct {
	json bool
	to   io.Writer
}

// step says what's done now; text is for a person, "" for nothing.
func (s setupSay) step(name, text string) {
	if s.json {
		s.line(map[string]any{"step": name})
	} else if text != "" {
		fmt.Fprintln(s.to, text)
	}
}

func (s setupSay) line(m map[string]any) {
	data, _ := json.Marshal(m)
	fmt.Fprintf(s.to, "%s\n", data)
}

func cmdSetup(args []string) error {
	fs := goflag.NewFlagSet("setup", goflag.ContinueOnError)
	asJSON := fs.Bool("json", false, "ask nothing, print JSON")
	replace := fs.Bool("replace", false, "put it over a program built from the sources")
	if err := fs.Parse(args); err != nil {
		return err
	}
	unsetEnv("SOCKET", "MAIL") // run from a chat, it would ask that chat's server instead of the one it starts
	say := setupSay{*asJSON, os.Stdout}
	err := setup(say, *replace)
	if err != nil && say.json {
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

func setup(say setupSay, replace bool) error {
	if os.Getuid() == 0 && (os.Getenv("SUDO_USER") != "" || computerKind == "mac") {
		return setupFails("root", "run it without sudo, as the user whose projects and agents these are")
	}
	if err := trialKept(); err != nil {
		return setupFails("trial", "%v", err)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return err
	}
	path := serviceProgram()
	if path == "" {
		path = filepath.Join(homeDir, ".local", "bin", "lunokod")
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	was := programVersion(path)
	pid, _ := serviceJob(serviceName())
	if pid == 0 {
		if err := serviceReady(); err != nil { // nothing is put in place then
			return setupFails("login", "%v", err)
		}
	}
	installed := version
	switch {
	case self == path:
	case was == builtHere && !replace:
		return setupFails("built", "%s was built from the sources: it's updated by `make install`. To put the released one over it, add --replace", path)
	case was == version && version != "":
	case numberRE.MatchString(was) && newer(was, version):
		installed = was // an old copy of the command, say
	default:
		say.step("place", "")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return setupFails("write", "%v", err)
		}
		if err := errors.Join(freeCommand(path), putProgram(self, path)); err != nil {
			return setupFails("write", "%v", err)
		}
		os.Remove(badReleasePath()) // the person asks for it
	}

	var notes []serviceNote
	offered := false
	if pid != 0 {
		// It's at work, perhaps in the middle of a task: it goes over to the new file by itself (update.go).
		if was == installed {
			say.step("running", "✓ Lunokod "+installed+" is installed already, and runs")
		} else {
			say.step("running", "✓ Lunokod "+installed+" is installed. The server goes over to it by itself, in 10 minutes at most")
		}
	} else {
		say.step("service", "")
		if notes, err = installService(path, setupPath(say.json), logPath()); err != nil {
			return setupFails("service", "%v", err)
		}
		if err := awaitServer(30 * time.Second); err != nil {
			return setupFails("start", "the server doesn't start; its log: %s", logPath())
		}
		say.step("running", "✓ Lunokod "+cmp.Or(installed, "built from the sources")+" runs in the background now, "+startsAt+". Log: "+logPath())
	}
	if !gitThere() {
		how := "To install it: " + gitInstall
		if !say.json && term.IsTerminal(int(os.Stdin.Fd())) && offerGit() {
			offered = true
			how = "macOS offers it in a window now: press Install there. It takes some minutes; begin the first project after that"
		}
		notes = append(notes, serviceNote{"git", "git isn't installed. The agents keep their work in it, and without it a project's tasks go one at a time. " + how})
	}
	if say.json {
		out := []map[string]string{}
		for _, n := range notes {
			out = append(out, map[string]string{"code": n.code, "text": n.text})
		}
		say.line(map[string]any{"done": installed, "was": was, "program": path, "later": pid != 0 && was != installed, "signed_in": signedIn(), "notes": out})
		return nil
	}
	for _, n := range notes {
		fmt.Println("! " + n.text)
	}
	var under []string
	if offered { // or nobody would know what that window is about
		under = append(under, "macOS asks about developer tools now: that's git, which the agents keep their work in. Press Install.")
	}
	return firstSteps(path, notes, under...)
}

// firstSteps is for the first time: the first device. The email isn't asked for, everything works without it (the user, Dec 25:
// "started it and off we go"): `lunokod login`, or Settings, Email.
func firstSteps(path string, notes []serviceNote, under ...string) error {
	name := calledAs(path)
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		if len(loadDevices()) == 0 {
			fmt.Println("\nNext, in a terminal: " + name + " pair")
		}
		return nil
	}
	if len(loadDevices()) == 0 {
		if err := cmdPair(false, under...); err != nil {
			return fmt.Errorf("no device is connected yet; a new code: %s pair", name)
		}
		fmt.Println("  Go on there. This window can be closed: Lunokod works in the background.")
		for _, n := range notes { // they were above the code, off the screen
			if n.code == "git" && gitThere() { // installed meanwhile
				continue
			}
			fmt.Println("! " + n.text)
		}
	}
	return nil
}

// calledAs is what to type in this terminal for our program: its name, if that finds it. ~/.local/bin isn't in PATH on a new Mac, and on
// Linux only after the next login.
func calledAs(path string) string {
	if p, err := exec.LookPath("lunokod"); err == nil {
		if p, _ = filepath.EvalSymlinks(p); p == path {
			return "lunokod"
		}
	}
	return tildePath(path)
}

// calledHere is that for the installed program.
func calledHere() string {
	p := serviceProgram() // not this one's own path: at the installation that's the downloaded file's
	if p == "" {
		p, _ = os.Executable()
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	return calledAs(p)
}

func signedIn() bool { return accountNow().Mail != "" }

// trialKept keeps a trial apart from the real server: scratch folders go with a service's name of their own (LUNOKOD_SERVICE), and such a
// name with a home folder of its own (HOME), or the trial would overwrite, or delete, what's the real one's.
func trialKept() error {
	u, err := user.Current()
	if err != nil {
		return err
	}
	ownHome := filepath.Clean(u.HomeDir) != filepath.Clean(homeDir)
	switch named := os.Getenv("LUNOKOD_SERVICE") != ""; {
	case named && !ownHome:
		return errors.New("LUNOKOD_SERVICE is for a trial, and that needs a scratch HOME too")
	case !named && (ownHome || os.Getenv("LUNOKOD_STATE") != "" || os.Getenv("LUNOKOD_CONFIG") != ""):
		return errors.New("scratch folders, but the service would be the real one: give it a name of its own in LUNOKOD_SERVICE")
	}
	return nil
}

// awaitServer waits until the server answers on its socket.
func awaitServer(wait time.Duration) error {
	for end := time.Now().Add(wait); ; time.Sleep(300 * time.Millisecond) {
		_, err := askLocal(localRequest{Cmd: "hello"})
		if err == nil || time.Now().After(end) {
			return err
		}
	}
}

// setupPath is the PATH for the service. In a terminal it's the shell's own; the app has only the system's bare one, so there the
// user's shell is asked, started as in a new window: node, cargo and the like are where its settings say.
func setupPath(ask bool) string {
	p := os.Getenv("PATH")
	if ask {
		p = cmp.Or(shellPath(os.Getenv("SHELL"), 10*time.Second), p)
	}
	return dedupPath(p + ":" + servicePath())
}

func shellPath(shell string, wait time.Duration) string {
	if shell == "" {
		return ""
	}
	const mark = "lunokod-path:"
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	// printenv, not $PATH: in fish that's a list.
	cmd := exec.CommandContext(ctx, shell, "-l", "-i", "-c", "echo; echo "+mark+"; printenv PATH")
	cmd.Dir = homeDir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // it mustn't take the terminal
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output()
	_, rest, ok := bytes.Cut(out, []byte("\n"+mark+"\n"))
	if !ok {
		return ""
	}
	line, _, _ := strings.Cut(string(rest), "\n")
	return strings.TrimSpace(line)
}

// ---- removing it ----

// uninstall takes the service and the program away. The projects stay; the chats go only if that's said.
func uninstall(args []string) error {
	fs := goflag.NewFlagSet("uninstall", goflag.ContinueOnError)
	drop := fs.Bool("delete-chats", false, "delete the chats, tasks and settings too")
	keep := fs.Bool("keep-chats", false, "keep them, without asking")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *drop && *keep {
		return errors.New("either --delete-chats or --keep-chats")
	}
	if err := trialKept(); err != nil {
		return err
	}
	if !*drop && !*keep && term.IsTerminal(int(os.Stdin.Fd())) {
		chats, _ := filepath.Glob(filepath.Join(chatsDir(), "*.json"))
		fmt.Printf("Lunokod will be removed from this "+computer+". Your projects stay.\nDelete its chats too (%d), with the tasks, the settings, saved secrets and the connected devices? That can't be undone.\n[y: delete them, Enter: keep them, Ctrl-C: remove nothing] ", len(chats))
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return errors.New("nothing was removed")
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y", "yes", "д", "да":
			*drop = true
		}
	}
	path, copiesAt := serviceProgram(), copiesRoot() // before the config may go
	pid, _ := serviceJob(serviceName())
	if err := uninstallService(); err != nil {
		return err
	}
	for end := time.Now().Add(time.Minute); pid != 0 && syscall.Kill(pid, 0) == nil; time.Sleep(200 * time.Millisecond) {
		if time.Now().After(end) {
			return fmt.Errorf("the service is removed, but the server (%d) hasn't ended yet; try again in a minute", pid)
		}
	}
	fmt.Println("✓ The service is removed")
	if *drop {
		if err := lockState("lunokod uninstall", lockWait); err != nil && !errors.Is(err, os.ErrNotExist) { // no folder: never started
			return fmt.Errorf("the service is removed, but the chats aren't deleted: %w. Stop it, then once more: lunokod uninstall --delete-chats", err)
		}
		defer unlockState()
		if signedIn() {
			if err := signOut(); err != nil {
				fmt.Printf("! Lunokod's server still has this %s's name and your email: %v\n", computer, err)
			}
		}
		left, err := dropState(stateDir, configPath(), logPath())
		if err != nil {
			return err
		}
		fmt.Println("✓ The chats, tasks and settings are deleted")
		if left != "" {
			fmt.Println("! Deleted projects are still in " + left)
		}
	} else {
		fmt.Println("  The chats and settings stay in " + stateDir)
	}
	self, _ := os.Executable()
	self, _ = filepath.EvalSymlinks(self)
	path = cmp.Or(path, self)
	switch programVersion(path) {
	case "":
	case builtHere:
		fmt.Println("  The program, built from the sources, stays: " + path)
	default:
		if err := os.Remove(path); err != nil {
			return err
		}
		os.Remove(oldProgram(path))
		fmt.Println("✓ The program is removed: " + path)
	}
	dropOldLinks(filepath.Dir(path))
	if out, err := removeWindow(*drop); err != nil {
		fmt.Printf("! The window couldn't be removed: %v %s\n", err, out)
	} else if out != "" {
		fmt.Println(out)
	}
	if copies, _ := os.ReadDir(copiesAt); len(copies) > 0 {
		fmt.Println("  Copies of projects that tasks worked in stay in " + copiesAt)
	}
	return nil
}

// dropState deletes what Lunokod keeps. Projects deleted in the app, where there's no Trash, are in the state folder too: they
// stay, and left says where. In the config's folder there may be others' files.
func dropState(state, config, logFile string) (left string, err error) {
	entries, err := os.ReadDir(state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		p := filepath.Join(state, e.Name())
		if e.Name() == "trash" {
			if inside, _ := os.ReadDir(p); len(inside) > 0 {
				left = p
				continue
			}
		}
		if err := os.RemoveAll(p); err != nil {
			return left, err
		}
	}
	os.Remove(state)
	os.Remove(config)
	os.Remove(filepath.Join(filepath.Dir(config), "steno.key"))
	os.Remove(filepath.Dir(config)) // if nothing else is there
	os.Remove(logFile)
	os.Remove(logFile + ".1") // logsize.go
	return left, nil
}
