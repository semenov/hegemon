package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mdp/qrterminal/v3"
)

// hegemon: chat with Claude Code on this Mac from the Hegemon iPhone app (`tower` is an alias,
// from before the rename).
//
//	hegemon serve            the background service (relay connection + Claude processes)
//	hegemon pair             QR code for pairing a phone
//	hegemon devices [revoke <name>]
//	hegemon install          run `hegemon serve` at login (LaunchAgent); `hegemon uninstall` removes it
//	hegemon chats            list chats

const agentLabel = "ai.semenov.hegemon"

// oldAgentLabel is the LaunchAgent from before the rename: install replaces it.
const oldAgentLabel = "ai.semenov.tower"

func main() {
	log.SetFlags(log.LstdFlags)
	moveFromTower()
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
	case "devices":
		err = cmdDevices(os.Args[2:])
	case "install":
		err = install()
	case "uninstall":
		err = uninstall()
	case "describe":
		err = cmdDescribe(os.Args[2:])
	case "dictations":
		err = cmdDictations(os.Args[2:])
	case "secret":
		err = cmdSecret(os.Args[2:])
	case "projects":
		err = askServer(localRequest{Cmd: "projects"})
	case "handoff":
		err = cmdHandoff(os.Args[2:])
	case "fresh":
		err = cmdFresh(os.Args[2:])
	case "task":
		err = cmdTask(os.Args[2:])
	case "parallel":
		err = cmdParallel(os.Args[2:])
	case "use":
		err = cmdUse(os.Args[2:])
	case "trial": // a new version, tried by the running server (update.go)
		err = cmdTrial()
	case "revive":
		err = cmdRevive(os.Args[2:])
	case "guard": // Claude Code runs it before a command (folders.go)
		guardHook(os.Stdin, os.Stdout)
	case "push-test":
		err = pushTest(strings.Join(os.Args[2:], " "))
	case "chats":
		loadChats()
		for _, s := range summaries() {
			fmt.Printf("%s  %-20s %s\n", s.ID[:8], s.Project, s.Title)
		}
	default:
		fmt.Println(`hegemon: chat with Claude Code on this Mac from the Hegemon app

  hegemon serve      run the service (usually started by launchd: hegemon install)
  hegemon pair       show a QR code to pair the phone
  hegemon devices    list paired phones; hegemon devices revoke <name>
  hegemon install    start hegemon serve at login; hegemon uninstall
  hegemon chats      list chats
  hegemon describe   describe projects for the picker (those without one, or the named ones)
  hegemon dictations how much was dictated and what it cost, by day; hegemon dictations <days>
  hegemon secret     secrets from the phone, for commands: list, name, run, write, rm
  hegemon projects   list projects
  hegemon handoff    in a chat: move a task to another project's chat (the task on stdin);
                     --new [name]: to a new project, named after the task if you don't
  hegemon fresh      in a chat: start a new session with a task (on stdin) when the turn ends
  hegemon task       in a chat: add (on stdin), show, edit, answer, start, list; in a task's own session, on
                     that task: done, blocked or stop, with why (on stdin), step "<what>", add,
                     and in a copy of the project merge and land
  hegemon parallel   in a chat: how many tasks go at once in this project, and its rules for them
  hegemon use        <name> -- <command>: runs it once nobody else uses that thing
  hegemon push-test  send a test notification to the paired phones`)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hegemon:", err)
		os.Exit(1)
	}
}

func serve() {
	c := conf()
	os.MkdirAll(stateDir, 0o755)
	if _, err := loadIdentity(); err != nil {
		log.Fatal(err)
	}
	loadChats()
	moveSketches()
	handleSignals()
	go goOnAfterRestart()
	go serveLocal(socketPath())
	go serveMail()
	go reapIdle()
	go watchBalance()
	go describeLoop()
	go autoLoop()
	go watchBackground()
	go modelsLoop()
	go codexLoop()
	go antigravityLoop()
	go goLoop()
	go updateLoop()
	if useGiga() && os.Getenv("TOWER_STATE") == "" { // so the first dictation doesn't wait for the model; a scratch server loads it when asked
		go ensureGiga()
	}
	pushSender()
	log.Printf("hegemon serve: projects in %s, permission mode %s", c.ProjectsDir, c.PermissionMode)
	runRelay(c.Relay)
}

func cmdPair(noWait bool) error {
	link, err := newPairing()
	if err != nil {
		return err
	}
	before := len(loadDevices())
	fmt.Print("\n  Scan with the iPhone camera, or paste the link in Hegemon.\n\n")
	qrterminal.GenerateWithConfig(link, qrterminal.Config{
		Level: qrterminal.L, Writer: os.Stdout, HalfBlocks: true,
		BlackChar: qrterminal.BLACK_BLACK, WhiteChar: qrterminal.WHITE_WHITE,
		BlackWhiteChar: qrterminal.BLACK_WHITE, WhiteBlackChar: qrterminal.WHITE_BLACK, QuietZone: 2,
	})
	fmt.Println("  " + link)
	base := strings.Replace(conf().Relay, "wss://", "https://", 1)
	fmt.Println("  " + strings.TrimSuffix(base, "/") + "/pair#" + strings.TrimPrefix(link, "hegemon://pair?") + "  (open on the iPhone)")
	fmt.Println("  The code works once, for 10 minutes.")
	if noWait {
		return nil
	}
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(time.Second)
		if ds := loadDevices(); len(ds) > before {
			fmt.Println("✓ Paired " + ds[len(ds)-1].Name)
			return nil
		}
	}
	return fmt.Errorf("the code expired; run `hegemon pair` again")
}

func cmdDevices(args []string) error {
	if len(args) >= 2 && args[0] == "revoke" {
		d, err := revokeDevice(args[1])
		if err != nil {
			return err
		}
		fmt.Println("✓ " + d.Name + " can no longer reach this Mac")
		return nil
	}
	ds := loadDevices()
	if len(ds) == 0 {
		fmt.Println("No paired phones. `hegemon pair` adds one.")
	}
	for _, d := range ds {
		fmt.Printf("%-24s %s  paired %s\n", d.Name, d.ID, d.AddedAt.Format("2006-01-02"))
	}
	return nil
}

func agentPath() string {
	return filepath.Join(homeDir, "Library", "LaunchAgents", agentLabel+".plist")
}

func install() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self, _ = filepath.EvalSymlinks(self)
	// Claude's tools run with the service's PATH: take the one of the shell that installs it (node,
	// cargo and the like), with the usual places after it.
	path := os.Getenv("PATH") + ":" + filepath.Join(homeDir, ".local", "bin") + ":/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
	logPath := logPath()
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>serve</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>ProcessType</key><string>Interactive</string>
  <key>EnvironmentVariables</key><dict><key>PATH</key><string>%s</string></dict>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, agentLabel, xmlEscape(self), xmlEscape(dedupPath(path)), xmlEscape(logPath), xmlEscape(logPath))
	os.MkdirAll(filepath.Dir(agentPath()), 0o755)
	if err := os.WriteFile(agentPath(), []byte(plist), 0o644); err != nil {
		return err
	}
	if out, err := exec.Command("plutil", "-lint", agentPath()).CombinedOutput(); err != nil {
		return fmt.Errorf("plist doesn't validate: %s", out)
	}
	uid := strconv.Itoa(os.Getuid())
	exec.Command("launchctl", "bootout", "gui/"+uid+"/"+oldAgentLabel).Run()
	os.Remove(filepath.Join(homeDir, "Library", "LaunchAgents", oldAgentLabel+".plist"))
	if err := register(agentLabel, agentPath()); err != nil {
		return err
	}
	fmt.Println("✓ hegemon serve runs in the background now, and at login. Log: " + logPath)
	return nil
}

func uninstall() error {
	uid := strconv.Itoa(os.Getuid())
	exec.Command("launchctl", "bootout", "gui/"+uid+"/"+agentLabel).Run()
	os.Remove(agentPath())
	fmt.Println("✓ removed")
	return nil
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

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
