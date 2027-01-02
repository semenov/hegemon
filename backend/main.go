package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mdp/qrterminal/v3"
	"golang.org/x/term"
)

// lunokod: chat with Claude Code on this Mac from the Lunokod iPhone app (`hegemon` is an alias, from before the rename: oldname.go).
//
//	lunokod serve            the background service (relay connection + Claude processes)
//	lunokod install          have `lunokod serve` run by itself (LaunchAgent, systemd); `lunokod uninstall` removes it
//	lunokod update           a newer released version, now (it also looks by itself); `lunokod version`
//	lunokod login [<email>]  sign this computer in on the relay; `lunokod logout`
//	lunokod pair             a QR code and digits for connecting a device
//	lunokod devices [revoke <name> | rename <name> <new name>]
//	lunokod add [<folder>]   make a folder a project, wherever it lies
//	lunokod chats            list chats
//	lunokod send <project>   a program tells a project's chat something, or gives it a task

func main() {
	log.SetFlags(log.LstdFlags)
	if text, asked := helpFor(os.Args[1:]); asked { // before anything is done
		fmt.Println(text)
		return
	}
	cmd := "help"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		serve()
	case "pair":
		err = cmdPair(len(os.Args) > 2 && os.Args[2] == "--no-wait")
	case "web":
		err = cmdWeb(os.Args[2:])
	case "devices":
		err = cmdDevices(os.Args[2:])
	case "login":
		err = cmdLogin(os.Args[2:])
	case "logout":
		if err = nothingAfter(os.Args[1:]); err == nil {
			err = cmdLogout()
		}
	case "install":
		if err = nothingAfter(os.Args[1:]); err == nil {
			err = install()
		}
	case "uninstall":
		err = uninstall(os.Args[2:])
	case "setup": // the one command from the internet ends with it
		err = cmdSetup(os.Args[2:])
	case "update":
		if err = nothingAfter(os.Args[1:]); err == nil {
			err = cmdUpdate()
		}
	case "status": // this one to "log" are what the Mac app's settings run (control.go)
		err = cmdStatus(os.Args[2:])
	case "restart":
		err = cmdRestart(os.Args[2:])
	case "folder":
		err = cmdFolder(os.Args[2:])
	case "log":
		err = cmdLog(os.Args[2:])
	case "version", "--version":
		fmt.Println(versionText())
	case "describe":
		err = cmdDescribe(os.Args[2:])
	case "dictations":
		err = cmdDictations(os.Args[2:])
	case "secret":
		err = cmdSecret(os.Args[2:])
	case "projects":
		err = cmdProjects(os.Args[2:])
	case "add":
		err = cmdAdd(os.Args[2:])
	case "models":
		r := localRequest{Cmd: "models"}
		if len(os.Args) > 2 {
			r.Key = os.Args[2]
		}
		err = askServer(r)
	case "limits":
		r := localRequest{Cmd: "limits"}
		if len(os.Args) > 2 {
			r.Key = os.Args[2]
		}
		err = askServer(r)
	case "handoff":
		err = cmdHandoff(os.Args[2:])
	case "topic":
		err = cmdTopic(os.Args[2:])
	case "task":
		err = cmdTask(os.Args[2:])
	case "send":
		err = cmdSend(os.Args[2:])
	case "parallel":
		err = cmdParallel(os.Args[2:])
	case "repos":
		err = cmdRepos(os.Args[2:])
	case "use":
		err = cmdUse(os.Args[2:])
	case "make":
		err = cmdMake(os.Args[2:])
	case "heavy":
		err = cmdHeavy(os.Args[2:])
	case "load":
		err = cmdLoad(os.Args[2:])
	case "site":
		err = cmdSite(os.Args[2:])
	case "outside":
		err = cmdOutside(os.Args[2:])
	case "beyond": // outside.go; the server starts it
		err = cmdBeyond()
	case "trial": // a new version, tried by the running server (update.go)
		err = cmdTrial()
	case "revive":
		err = cmdRevive(os.Args[2:])
	case "guard": // Claude Code runs it before a command (folders.go)
		if len(os.Args) == 3 && os.Args[2] == "--ask" { // a task's
			guardStep(os.Stdin, os.Stdout)
			break
		}
		if len(os.Args) == 4 && os.Args[2] == "--rules" { // after a compact in a task
			guardRules(os.Args[3])
			break
		}
		guardHook(os.Stdin, os.Stdout)
	case "runner": // long_runner.go; lunokod task run starts it
		err = cmdRunner(os.Args[2:])
	case "push-test":
		err = pushTest(os.Args[2:])
	case "backup":
		err = cmdBackup(os.Args[2:])
	case "chats":
		if len(os.Args) == 3 && os.Args[2] == "whole" {
			err = cmdWhole()
			break
		} else if len(os.Args) == 3 && os.Args[2] == "pages" {
			err = cmdPages()
			break
		}
		readChats() // writes nothing: the server may be at work
		for _, s := range summaries() {
			fmt.Printf("%s  %-20s %s\n", s.ID[:8], s.Project, s.Title)
		}
	default:
		fmt.Println(helpText)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lunokod:", err)
		if errors.As(err, new(tryLater)) {
			os.Exit(75)
		}
		os.Exit(1)
	}
}

func serve() {
	takeName()
	dropOldService()
	os.MkdirAll(stateDir, 0o755)
	if err := lockForServing(); err != nil { // before anything is written
		log.Fatalf("not started: %v", err)
	}
	c := conf()
	ownsState = true
	if err := waitForLeashes(stateDir, leashMost); err != nil {
		log.Print(err)
	}
	if os.Getenv("LUNOKOD_STATE") == "" && os.Getenv("LUNOKOD_CONFIG") == "" {
		if moveFolders() {
			beginAnew()
		}
		settleFolders()
	}
	ownFolder(outsideDir())
	ownFolder(longDir()) // the sandboxes on Linux open only what's there when they start
	if _, err := loadIdentity(); err != nil {
		sayOnScreen(err.Error())
		log.Fatal(err)
	}
	mendDevices()
	beginMembers()
	copyBeforeTails()
	copyBeforePages()
	meter.start(filepath.Join(stateDir, "usage"))
	loadChats()
	backfillSwitched()
	if onCheap() {
		log.Printf("not the real server: where no model is named, a cheap one (cheap.go; LUNOKOD_MODELS=app for the app's own)")
	}
	moveSketches()
	giveAllProjectIDs()
	handleSignals()
	for _, c := range allChats() {
		c.lookAfterStart()
	}
	go func() {
		goOnAfterRestart()
		finishBecoming()
		resumeTalks()
		resumeAnswering()
		for _, c := range allChats() {
			c.signTalks()
			c.learnAuthors()
		}
	}()
	go pickUpAll()
	go serveLocal(socketPath())
	go serveMail(context.Background())
	go serveOutside()
	go watchDirect()
	go watchWeb()
	go reapIdle()
	go watchTraffic()
	go backupLoop()
	go restLoop()
	go watchLog()
	go watchDevices()
	go describeLoop()
	go watchProjects()
	go autoLoop()
	go watchLocks()
	go liveLoop()
	go limitLoop()
	go spareLoop()
	go copiesLoop()
	go watchBackground()
	go watchOutputs()
	go watchLong()
	go watchSites()
	go watchLine()
	go watchHeld()
	go watchRequests()
	go modelsLoop()
	go agentsLoop()
	go goLoop()
	go updateLoop()
	go releaseLoop()
	if useGiga() && os.Getenv("LUNOKOD_STATE") == "" { // so the first dictation doesn't wait for the model; a scratch server loads it when asked
		go ensureGiga()
	}
	log.Printf("lunokod serve: projects in %s, permission mode %s", c.ProjectsDir, c.PermissionMode)
	runRelay(c.Relay)
}

func cmdPair(noWait bool, under ...string) error { // under: more to say below the code
	if err := pairAllowed(stateDir); err != nil {
		return err
	}
	p, err := newPairing(true)
	if err != nil {
		return err
	}
	before := map[string]bool{}
	for _, d := range loadDevices() {
		before[d.ID] = true
	}
	// The code goes last, and what to do with it under it: it's some 30 lines high, and a new window of macOS's Terminal has 24, so
	// what's above it is off the screen.
	fmt.Println("\n  The code as a link, to open on the phone:")
	fmt.Println("  " + p.Link)
	fmt.Println("  " + relayHTTP() + "/pair#" + strings.TrimPrefix(p.Link, "lunokod://pair?"))
	fmt.Println()
	var code strings.Builder
	qrterminal.GenerateWithConfig(p.Link, qrterminal.Config{
		Level: qrterminal.L, Writer: &code, HalfBlocks: true,
		BlackChar: qrterminal.BLACK_BLACK, WhiteChar: qrterminal.WHITE_WHITE,
		BlackWhiteChar: qrterminal.BLACK_WHITE, WhiteBlackChar: qrterminal.WHITE_BLACK, QuietZone: 2,
	})
	fits := roomFor(strings.Count(code.String(), "\n") + 6 + len(under))
	fmt.Print(code.String())
	digits := ""
	if p.Digits != "" {
		digits = " Or type the digits there:  " + inThrees(p.Digits)
	}
	fmt.Println("\n  Open Lunokod on the phone and scan this code." + digits)
	if !fits {
		fmt.Println("  Is the top of the code cut off? Make the window taller, then again: " + calledHere() + " pair")
	}
	fmt.Println("  It works once, for 10 minutes.")
	if len(before) == 0 && p.Digits != "" && strings.Contains(relayHTTP(), "lunokod.semenov.ai") {
		fmt.Println("  No app? Open web.lunokod.app in a browser and type the digits there.")
	}
	for _, l := range under {
		fmt.Println("  " + l)
	}
	if noWait {
		return nil
	}
	for time.Now().Before(p.Until) {
		time.Sleep(time.Second)
		for _, d := range loadDevices() {
			if !before[d.ID] {
				fmt.Println("✓ Connected: " + d.Name)
				return nil
			}
		}
	}
	return errors.New("the code expired; a new one: " + calledHere() + " pair")
}

// roomFor has the terminal's window made at least so many lines high; false if it stays lower, and what's printed will be cut.
func roomFor(lines int) bool {
	out := int(os.Stdout.Fd())
	if !term.IsTerminal(out) {
		return true
	}
	w, h, err := term.GetSize(out)
	if err != nil || h >= lines {
		return true
	}
	fmt.Printf("\x1b[8;%d;%dt", lines, w) // xterm's; macOS's Terminal does it, others may not
	for range 10 {
		time.Sleep(50 * time.Millisecond)
		if _, h, err = term.GetSize(out); err == nil && h >= lines {
			return true
		}
	}
	return false
}

func cmdDevices(args []string) error {
	switch {
	case len(args) == 2 && args[0] == "revoke":
		d, err := revokeDevice(args[1])
		if err != nil {
			if b, _ := removeBrowser(args[1]); b != nil {
				fmt.Println("✓ " + b.Name + " can no longer reach this " + computer)
				return nil
			}
			return err
		}
		fmt.Println("✓ " + d.Name + " can no longer reach this " + computer)
		return nil
	case len(args) == 3 && args[0] == "rename":
		name := deviceName(args[2])
		if name == "" {
			return errors.New("a device needs a name")
		}
		if found, err := changeDevice(func(d *pairedDevice) bool {
			if d.ID != args[1] && d.Name != args[1] {
				return false
			}
			d.Name = name
			return true
		}); err != nil || !found {
			return cmp.Or(err, fmt.Errorf("no device %q (see `lunokod devices`)", args[1]))
		}
		fmt.Println("✓ It's " + name + " now")
		return nil
	case len(args) > 0:
		return errors.New("lunokod devices; lunokod devices revoke <name or ID>; lunokod devices rename <name or ID> <new name>")
	}
	ds := loadDevices()
	for _, b := range webRows() {
		ds = append(ds, pairedDevice{ID: b.ID, Name: b.Name, Kind: b.Kind, AddedAt: b.Added, LastSeen: b.LastSeen})
	}
	if len(ds) == 0 {
		fmt.Println("No devices. To add one: " + calledHere() + " pair")
	}
	for _, d := range ds {
		seen := "never"
		if !d.LastSeen.IsZero() {
			seen = d.LastSeen.Local().Format("2006-01-02 15:04")
		}
		fmt.Printf("%-24s %-7s %s  added %s, last connected %s\n", d.Name, d.Kind, d.ID, d.AddedAt.Format("2006-01-02"), seen)
	}
	return nil
}

// cmdLogin signs this computer in by email: the letter, then waiting for the button behind its link.
func cmdLogin(args []string) error {
	mail := strings.Join(args, "")
	if mail == "" {
		if a, err := refreshAccount(); err == nil && a.Mail != "" {
			fmt.Println("Signed in as " + a.Mail + ". Another address: lunokod login <email>; out: lunokod logout")
			return nil
		}
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("lunokod login <email>")
		}
		fmt.Print("Your email: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if mail = strings.TrimSpace(line); mail == "" {
			return cmp.Or(err, errors.New("no email, not signed in; later: "+calledHere()+" login"))
		}
	}
	lang := ""
	if strings.HasPrefix(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")), "ru") {
		lang = "ru"
	}
	a, err := requestSignIn(mail, lang)
	if err != nil {
		return err
	}
	w := a.Waiting
	if w == nil {
		return errors.New("Lunokod's server didn't take it, try again")
	}
	fmt.Printf("\n  A letter is on its way to %s. Open its link on any device, check that the page shows\n\n      %s\n\n  and press “Let it in”. The link works for 15 minutes.\n\n", w.Mail, w.Check)
	for time.Now().Before(w.Until) {
		time.Sleep(2 * time.Second)
		now, err := refreshAccount()
		switch {
		case err != nil: // the network comes back
		case now.Waiting == nil && now.Mail == w.Mail:
			fmt.Println("✓ This " + computer + " is signed in as " + now.Mail)
			return nil
		case now.Waiting == nil || now.Waiting.Check != w.Check:
			return errors.New("that letter isn't waited for any more; again: " + calledHere() + " login")
		}
	}
	return errors.New("the link expired; again: " + calledHere() + " login")
}

func cmdLogout() error {
	if err := signOut(); err != nil {
		return err
	}
	fmt.Println("✓ This " + computer + " is off Lunokod's server, with its devices' names. They still reach it; lunokod devices revoke <name> ends that")
	return nil
}

// install has this very program run as the service: one built from the sources. A released one comes by setup.go, which ends the same.
func install() error {
	if err := trialKept(); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self, _ = filepath.EvalSymlinks(self)
	// Claude's tools run with the service's PATH: take the one of the shell that installs it (node,
	// cargo and the like), with the usual places after it.
	notes, err := installService(self, setupPath(false), logPath())
	if err != nil {
		return err
	}
	fmt.Println("✓ lunokod serve runs in the background now, " + startsAt + ". Log: " + logPath())
	for _, n := range notes {
		fmt.Println("! " + n.text)
	}
	return firstSteps(self, notes)
}

// dedupPath drops empty and repeated entries, keeping the first of each, and Claude Code's own
// folders: installed from a Claude session (the restart script does it when launchd won't start the
// server), its temporary helpers (~/.claude/rm-guard/<hash>) went into every chat's PATH.
func dedupPath(p string) string {
	seen := map[string]bool{}
	var out []string
	for _, d := range strings.Split(p, ":") {
		if d != "" && !seen[d] && !strings.Contains(d, "/.claude/") {
			seen[d] = true
			out = append(out, d)
		}
	}
	return strings.Join(out, ":")
}
