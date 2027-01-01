package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"debug/macho"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// All that ties the server to macOS; what each is for: platform.go.

// ---- words ----

const (
	computer       = "Mac"
	computerKind   = "mac" // for the relay's list and the app's icon
	serviceManager = "launchd"
	serviceTool    = "launchctl"
	outsideKinds   = `a browser, headless too (Playwright, Chromium, Chrome, WebKit: "bootstrap_check_in ... Permission denied", "Abort trap"); starting, stopping or restarting a service of the system (launchctl, and any program that calls it: "Bootstrap failed: 5: Input/output error"); a build tool with a sandbox of its own (xcodebuild, swift build: "sandbox_apply: Operation not permitted")`
	startsAt       = "and at login"
	madeThings     = "containers and their images, simulators, virtual machines"
	madeOnes       = "a simulator, a virtual machine"
	madeKinds      = "container | image | volume | network | simulator | vm | process"
	whisperInstall = "brew install whisper-cpp"
)

// ---- the folders macOS guards (folders.go) ----

const foldersPrompt = `Folders macOS guards. When a command opens one of these, macOS puts a question on the Mac's screen in the user's way, and the command hangs until it's answered: ~/Desktop, ~/Documents, ~/Downloads, ~/Pictures (Photos), ~/Music, ~/Movies, iCloud Drive (~/Library/Mobile Documents), other apps' data (~/Library/Containers, ~/Library/Group Containers), removable and network disks (/Volumes). Keep out of them, listing included, unless the user asked for something that is there; then go straight to that path. So never search the whole home folder or the disk (find ~, grep -r or du on ~ or /): search the project's folder{projects}, or the exact folders where the thing can be. Tell subagents the same.`

// homeOfPrograms is the folder in the home folder that's the programs' own, foldersOfSystem those of the disk: nobody's projects.
const homeOfPrograms = "Library"

var foldersOfSystem = []string{"/private", "/System", "/Library", "/Applications"}

// guardedFolders are those of them somebody may keep projects in.
var guardedFolders = []string{"~/Desktop", "~/Documents", "~/Downloads", "~/Pictures", "~/Music", "~/Movies", "~/Library/Mobile Documents", "/Volumes"}

const searchRefused = "` goes through the user's whole home folder, Documents, Photos and other guarded folders included; macOS would ask the user about each, and the command would hang until they answer. Search the folders where it can be, by name: the project's{projects}, ~/.config, ~/Library/Logs. A guarded folder (Documents, Downloads...) only if the user asked for something in it, by its path."

// ---- places ----

const (
	packagesBin = "/opt/homebrew/bin"
	usualPath   = packagesBin + ":/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
)

// buildCaches are the system's own, in the home folder, beside those that are the same everywhere (cxCaches).
var buildCaches = []string{"Library/Caches"}

func stateHome() string { return filepath.Join(homeDir, "Library", "Application Support") }
func logsDir() string   { return filepath.Join(homeDir, "Library", "Logs") }

// systemName is the computer's name as the user gave it, "" if unknown.
func systemName() string {
	out, _ := exec.Command("scutil", "--get", "ComputerName").Output()
	return strings.TrimSpace(string(out))
}

// ---- the network ----

// lanName is the name by which others in the same network find this computer whatever its address is; macOS itself answers for it. Announcing
// anything of ours there would need the user's permission, which taking connections doesn't (Apple's TN3179).
func lanName() string {
	out, _ := exec.Command("scutil", "--get", "LocalHostName").Output()
	if n := strings.TrimSpace(string(out)); n != "" {
		return n + ".local"
	}
	return ""
}

// madeNet: a network that a program here has made, for virtual machines or a shared connection.
func madeNet(name string) bool {
	return strings.HasPrefix(name, "bridge") || strings.HasPrefix(name, "vmenet") || strings.HasPrefix(name, "awdl") || strings.HasPrefix(name, "llw")
}

func inCloud() bool { return false }

// removeWindow: the Mac's app is installed, and deleted, by itself.
func removeWindow(drop bool) (string, error) { return "", nil }

// ---- small services ----

// trashPlace is where a deleted project is to be looked for, "" for the Trash everybody knows.
func trashPlace() string { return "" }

// trashTool is macOS's own since 15; before that its Foundation is asked by a script, which moves a thing in the same way (Put Back works too).
// No question comes up: the Finder isn't asked, so no permission for "Automation" is needed. In AppleScript, not JavaScript: there osascript
// crashed after the folder had gone.
var trashTool = "/usr/bin/trash"

const trashScript = `use framework "Foundation"
use scripting additions
on run argv
	set u to current application's NSURL's fileURLWithPath:(item 1 of argv)
	set {ok, gone, why} to current application's NSFileManager's defaultManager()'s trashItemAtURL:u resultingItemURL:(reference) |error|:(reference)
	if not (ok as boolean) then error (why's |description|() as text)
	if gone is missing value then return ""
	return gone's |path|() as text
end run`

// moveToTrash says where it lies there, "" if the program doesn't tell. What can't go there stays where it is: nothing is ever erased instead.
func moveToTrash(path string) (string, error) {
	if _, err := os.Lstat(path); err != nil {
		return "", err
	}
	move := func() (string, string, error) { // where to, what it said
		if _, err := os.Stat(trashTool); err != nil {
			var said strings.Builder
			cmd := exec.Command("/usr/bin/osascript", "-e", trashScript, path)
			cmd.Stderr = &said
			out, err := cmd.Output()
			return strings.TrimSuffix(string(out), "\n"), said.String(), err
		}
		out, err := exec.Command(trashTool, "-v", path).CombinedOutput()
		return trashedTo(string(out)), string(out), err
	}
	to, said, err := move()
	// "File is busy" (fBsyErr): what worked in the folder has ended a moment ago, and the system hasn't let go of it yet.
	for i := 0; i < 10 && err != nil && strings.Contains(said, "Code=-47 "); i++ {
		time.Sleep(500 * time.Millisecond)
		to, said, err = move()
	}
	if err != nil {
		if _, gone := os.Lstat(path); errors.Is(gone, os.ErrNotExist) {
			return "", nil // it went, and the program failed after that
		}
		return "", fmt.Errorf("%v %s", err, strings.TrimSpace(said))
	}
	return to, nil
}

// trashedTo reads its line: # Moved "/a/b" to "/Users/x/.Trash/b"
func trashedTo(out string) string {
	line := strings.TrimSuffix(strings.TrimSpace(out), `"`)
	if i := strings.LastIndex(line, `" to "/`); i >= 0 {
		return line[i+len(`" to "`):]
	}
	return ""
}

// takeFromTrash: the system lets us take a thing whose path we know, though not list the Trash.
func takeFromTrash(from, to string) error { return os.Rename(from, to) }

// stayAwake holds the Mac from idle sleep until stop, or until we end. A closed lid still puts a laptop to sleep.
func stayAwake() (stop func(), err error) {
	cmd := exec.Command("/usr/bin/caffeinate", "-i", "-w", fmt.Sprint(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("caffeinate: %v", err)
	}
	return func() { cmd.Process.Kill(); cmd.Wait() }, nil
}

// awakeOnPower holds the Mac from sleep while it's plugged in, until stop, or until we end; ended is closed when it holds no more.
// That it's only then is the system's own doing (-s in caffeinate's man page), so a charger pulled out counts at once. The display
// may go off. A closed lid still puts a laptop to sleep (AppleClamshellCausesSleep stays Yes); only `sudo pmset disablesleep` changes that.
func awakeOnPower() (stop func(), ended <-chan struct{}, err error) {
	cmd := exec.Command("/usr/bin/caffeinate", "-s", "-w", fmt.Sprint(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("caffeinate: %v", err)
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	return func() { cmd.Process.Kill(); <-done }, done, nil
}

// sleepNow is what the app says beside the switch: whether there's a lid to close, and whether sleep is switched off altogether by
// something else (`pmset disablesleep`, Amphetamine's helper). nil: the switch isn't there.
func sleepNow() *sleepState {
	batt, err := exec.Command("/usr/bin/pmset", "-g", "batt").Output()
	if err != nil {
		return &sleepState{}
	}
	all, _ := exec.Command("/usr/bin/pmset", "-g").Output()
	return &sleepState{Laptop: strings.Contains(string(batt), "InternalBattery"), Off: sleepDisabled(string(all))}
}

func sleepDisabled(pmset string) bool {
	for _, l := range strings.Split(pmset, "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "SleepDisabled" {
			return f[1] == "1"
		}
	}
	return false
}

// toJPEG writes a picture as a JPEG at most side pixels on a side; sips reads HEIC, TIFF and the rest.
func toJPEG(from, to, side string) error {
	out, err := exec.Command("sips", "-s", "format", "jpeg", "-s", "formatOptions", "80", "-Z", side, from, "--out", to).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(lastLines(string(out), 1)))
	}
	return nil
}

// cloneHint is how a folder is copied at once and takes no room.
const cloneHint = "cp -Rc copies a folder from there at once and takes no room, if it doesn't have its own path written into it"

const gitInstall = "xcode-select --install"

// gitThere: /usr/bin/git alone is only a stub that offers Apple's tools in a window.
func gitThere() bool {
	p, err := exec.LookPath("git")
	return err == nil && (p != "/usr/bin/git" || exec.Command("/usr/bin/xcode-select", "-p").Run() == nil)
}

// offerGit has macOS offer them in its own window, in front: begun by xcode-select alone it stays behind. False when nobody sits at this Mac.
func offerGit() bool {
	if os.Getenv("SSH_CONNECTION") != "" || exec.Command("/usr/bin/xcode-select", "--install").Run() != nil {
		return false
	}
	time.Sleep(time.Second)
	exec.Command("/usr/bin/open", "/System/Library/CoreServices/Install Command Line Developer Tools.app").Run()
	return true
}

// ---- files and processes ----

// copyTree copies a file or a folder into a folder, dates kept. An APFS clone takes no time and no room.
func copyTree(from, into string) error {
	if exec.Command("/bin/cp", "-cRp", from, into).Run() == nil {
		return nil
	}
	if out, err := exec.Command("/bin/cp", "-Rp", from, into).CombinedOutput(); err != nil {
		return fmt.Errorf("%s", lastLines(string(out), 2))
	}
	return nil
}

// processEnvs is the environment of every process of the user's, in one text.
func processEnvs() (string, error) {
	out, err := exec.Command("/bin/ps", "-Eww", "-axo", "command=").Output()
	return string(out), err
}

// processEnv is that of one, with its command.
func processEnv(pid int) string {
	out, _ := exec.Command("/bin/ps", "-Eww", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	return string(out)
}

// programs is what the user's running programs have to do with folders. lsof asks the kernel only (-b), it opens nothing itself.
func programs() ([]procFiles, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nPbwl", "-u", strconv.Itoa(os.Getuid()), "-F", "pcfn", "+c", "0")
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // else it spells out other letters
	out, err := cmd.Output()
	ps := readLsof(out)
	if ctx.Err() != nil || !slices.ContainsFunc(ps, func(p procFiles) bool { return p.Pid == os.Getpid() && p.Cwd != "" }) {
		return nil, fmt.Errorf("lsof: %d programs, %v", len(ps), cmp.Or(ctx.Err(), err))
	}
	args, err := exec.CommandContext(ctx, "/bin/ps", "-axww", "-o", "pid=,command=").Output()
	if err != nil {
		return nil, err
	}
	by := map[int]string{}
	for _, l := range strings.Split(string(args), "\n") {
		pid, rest, _ := strings.Cut(strings.TrimSpace(l), " ")
		if n, err := strconv.Atoi(pid); err == nil {
			by[n] = rest
		}
	}
	for i := range ps {
		ps[i].Args = by[ps[i].Pid]
	}
	return ps, nil
}

// writersOf is the user's programs that have one of the files open for writing.
func writersOf(paths ...string) (pids []int, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", append([]string{"-nPwl", "-F", "pa", "--"}, paths...)...).Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("lsof: %v", ctx.Err())
	}
	if _, none := err.(*exec.ExitError); err != nil && !none { // it also fails when there are none
		return nil, err
	}
	pid := 0
	for _, l := range strings.Fields(string(out)) {
		switch {
		case l[0] == 'p':
			pid, _ = strconv.Atoi(l[1:])
		case (l == "aw" || l == "au") && pid > 0 && !slices.Contains(pids, pid):
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// insideSandbox: sandbox-exec becomes the program it runs.
func insideSandbox(pid int) int { return pid }

// listenersOn is the user's programs that take connections on this port of the computer.
func listenersOn(port int) (all []listener, err error) {
	return tcpPrograms("-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN")
}

// connectedTo: somebody is connected to a server on this port.
func connectedTo(port int) bool {
	all, err := tcpPrograms("-iTCP:"+strconv.Itoa(port), "-sTCP:ESTABLISHED")
	return err != nil || len(all) > 0
}

func tcpPrograms(what ...string) (all []listener, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", append([]string{"-nP", "-a", "-w", "-Fptn"}, what...)...).Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("lsof: %v", ctx.Err())
	}
	if _, none := err.(*exec.ExitError); err != nil && !none { // it also fails when there are none
		return nil, err
	}
	pid, six := 0, false
	for _, l := range strings.Split(string(out), "\n") {
		switch {
		case l == "":
		case l[0] == 'p':
			pid, _ = strconv.Atoi(l[1:])
		case l[0] == 't':
			six = l == "tIPv6"
		case l[0] == 'n' && pid > 0:
			addr := l[1:]
			if port, any := strings.CutPrefix(addr, "*:"); any {
				if addr = "127.0.0.1:" + port; six {
					addr = "[::1]:" + port
				}
			}
			all = append(all, listener{pid, addr})
		}
	}
	return all, nil
}

// folderOfProcess is where it works.
func folderOfProcess(pid int) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nPbw", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn").Output()
	for _, l := range strings.Split(string(out), "\n") {
		if dir, ok := strings.CutPrefix(l, "n/"); ok {
			return "/" + dir
		}
	}
	return ""
}

// byXcode: xcodebuild was given the folder as -derivedDataPath.
func byXcode(dir string) bool {
	return strings.Contains(headOf(filepath.Join(dir, "info.plist")), "<key>WorkspacePath</key>")
}

// codePrint is the program's own, without its signature, which has the time in it: the same code
// installed again is no new version.
func codePrint(path string) (string, error) {
	f, err := macho.Open(path)
	if err != nil {
		return fileHash(path)
	}
	defer f.Close()
	h := sha256.New()
	for _, s := range f.Sections {
		if s.Offset == 0 { // takes no place in the file
			continue
		}
		if _, err := io.Copy(h, s.Open()); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// ---- the sandbox (lanes.go) ----

const sandboxExec = "/usr/bin/sandbox-exec"

// trySandbox: whether this Mac runs a program under a profile of ours.
func trySandbox() error {
	out, err := exec.Command(sandboxExec, "-p", guardProfile([]string{"/nowhere"}, nil), "/usr/bin/true").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// guardProfile closes folders for writing, and keys for anything. Nor can the folders the keys are in be moved, up to
// the home folder: under another name they'd be open.
func guardProfile(dirs, keys []string) string {
	var b strings.Builder
	b.WriteString("(version 1)(allow default)(deny file-write*")
	esc := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	for _, d := range dirs {
		fmt.Fprintf(&b, ` (subpath "%s")`, esc.Replace(d))
	}
	b.WriteString(")")
	for _, k := range keys {
		fmt.Fprintf(&b, `(deny file-read* file-write* (subpath "%s") (literal "%s.tmp"))`, esc.Replace(k), esc.Replace(k))
		for d := filepath.Dir(k); len(d) > 1; d = filepath.Dir(d) {
			fmt.Fprintf(&b, `(deny file-write-unlink (literal "%s"))`, esc.Replace(d))
		}
	}
	return b.String()
}

// sandboxed is the command run so that it can write nothing in these folders, given by their real paths, nor get at the keys (keyFiles).
func sandboxed(dirs []string, bin string, args []string) (string, []string, error) {
	return sandboxExec, append([]string{"-p", guardProfile(dirs, keyFiles()), bin}, args...), nil
}

// ---- who asks on the socket (keys_closed.go) ----

// oldAppID was the Mac app's until Jan 1, 2027; it's let in as long as it may still be there.
const appID, oldAppID, appTeam = "app.lunokod", "ai.semenov.hegemon", "5453DCJL87"

var appJob = regexp.MustCompile(`(?m)^(\d+)\s+\S+\s+application\.` + `(?:` + regexp.QuoteMeta(appID) + `|` + regexp.QuoteMeta(oldAppID) + `)\.[\d.]+$`)

// askedByApp: at the other end is our Mac app. Its signature alone doesn't say so: a program can connect, leave the connection to
// a child of its own and turn into the app (exec). So it's also the one that launchd started as the app.
func askedByApp(conn net.Conn) error {
	c, ok := conn.(*net.UnixConn)
	if !ok {
		return errors.New("not a local connection")
	}
	raw, err := c.SyscallConn()
	if err != nil {
		return err
	}
	var pid int
	const solLocal, peerPID = 0, 2 // SOL_LOCAL, LOCAL_PEERPID of sys/un.h
	if e := raw.Control(func(fd uintptr) { pid, err = syscall.GetsockoptInt(int(fd), solLocal, peerPID) }); e != nil || err != nil {
		return cmp.Or(e, err)
	}
	return isApp(pid)
}

func isApp(pid int) error {
	out, err := exec.Command("/bin/launchctl", "list").Output()
	if err != nil {
		return fmt.Errorf("launchctl: %v", err)
	}
	if !slices.ContainsFunc(appJob.FindAllSubmatch(out, -1), func(m [][]byte) bool { return string(m[1]) == strconv.Itoa(pid) }) {
		return fmt.Errorf("process %d isn't the app", pid)
	}
	signed := `-R=anchor apple generic and (identifier "` + appID + `" or identifier "` + oldAppID + `") and certificate leaf[subject.OU] = "` + appTeam + `"`
	if out, err := exec.Command("/usr/bin/codesign", "--verify", signed, strconv.Itoa(pid)).CombinedOutput(); err != nil {
		return fmt.Errorf("process %d isn't signed as the app: %s", pid, strings.TrimSpace(string(out)))
	}
	return nil
}

// ---- launchd ----

// serviceLabel isn't the app's own id: launchd has a job for that too.
var serviceLabel = envOr("LUNOKOD_SERVICE", "app.lunokod.server")

const oldServiceName = "ai.semenov.hegemon"

func launchAgents() string { return filepath.Join(homeDir, "Library", "LaunchAgents") }

func serviceFile(label string) string { return filepath.Join(launchAgents(), label+".plist") }

// swapPaths has two paths change places in one step.
func swapPaths(a, b string) error { return unix.RenamexNp(a, b, unix.RENAME_SWAP) }

// installService has `<self> serve` run in the background now, at login, and again whenever it ends.
func installService(self, path, logPath string) (notes []serviceNote, err error) {
	env := "<key>PATH</key><string>" + xmlEscape(path) + "</string>"
	for _, kv := range trialEnv() {
		k, v, _ := strings.Cut(kv, "=")
		env += "<key>" + k + "</key><string>" + xmlEscape(v) + "</string>"
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>serve</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>ProcessType</key><string>Interactive</string>
  <key>EnvironmentVariables</key><dict>%s</dict>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, serviceLabel, xmlEscape(self), env, xmlEscape(logPath), xmlEscape(logPath))
	os.MkdirAll(launchAgents(), 0o755)
	os.MkdirAll(filepath.Dir(logPath), 0o755)
	if err := os.WriteFile(serviceFile(serviceLabel), []byte(plist), 0o644); err != nil {
		return nil, err
	}
	if out, err := exec.Command("plutil", "-lint", serviceFile(serviceLabel)).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("plist doesn't validate: %s", out)
	}
	return nil, registerService(serviceLabel, serviceFile(serviceLabel))
}

// serviceReady: launchd is always there to ask.
func serviceReady() error { return nil }

// programOf is the file that the job starts, "" if there's no such job.
func programOf(label string) string {
	data, _ := os.ReadFile(serviceFile(label))
	m := regexp.MustCompile(`<array><string>([^<]+)</string><string>serve</string>`).FindSubmatch(data)
	if m == nil {
		return ""
	}
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&").Replace(string(m[1]))
}

func uninstallService() error { return dropService(serviceName()) }

// dropService ends the job and forgets it. Ending our own, it may not come back from it: so the file goes first.
func dropService(label string) error {
	os.Remove(serviceFile(label))
	exec.Command("launchctl", "bootout", launchdDomain()+"/"+label).Run()
	return nil
}

// stopService ends the server until registerService.
func stopService() error {
	exec.Command("launchctl", "bootout", launchdDomain()+"/"+serviceName()).Run()
	return nil
}

// openLink opens the user's own browser. The link goes by stdin, so that it isn't in the list of processes, which other users see.
func openLink(link string) bool {
	if os.Getenv("SSH_CONNECTION") != "" {
		return false
	}
	cmd := exec.Command("/usr/bin/osascript", "-")
	cmd.Stdin = strings.NewReader(`open location "` + link + `"`)
	return cmd.Run() == nil
}

// sayOnScreen is for when the server can't even start, so no phone can be told. Not from a scratch server.
func sayOnScreen(text string) {
	if os.Getenv("LUNOKOD_STATE") != "" {
		return
	}
	note := filepath.Join(stateDir, "said-on-screen") // launchd starts us again every ten seconds
	if st, err := os.Stat(note); err == nil && time.Since(st.ModTime()) < 6*time.Hour {
		return
	}
	os.WriteFile(note, []byte(text), 0o600)
	exec.Command("osascript", "-e", "on run a", "-e", `display notification (item 1 of a) with title "Lunokod doesn't start"`, "-e", "end run", text).Run()
}

func launchdDomain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

// serviceJob is what launchd says of a job: its process (0: none now) and its plist.
func serviceJob(label string) (pid int, plist string) {
	out, _ := exec.Command("launchctl", "print", launchdDomain()+"/"+label).Output()
	return parseJob(string(out))
}

func parseJob(out string) (pid int, plist string) {
	for _, l := range strings.Split(out, "\n") {
		if !strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "\t\t") { // of the job itself
			continue
		}
		switch k, v, _ := strings.Cut(strings.TrimSpace(l), " = "); k {
		case "pid":
			pid, _ = strconv.Atoi(v)
		case "path":
			plist = v
		}
	}
	return pid, plist
}

// ownService is the job this process is, "" if launchd doesn't run it: children inherit the variable.
func ownService() string {
	label := os.Getenv("XPC_SERVICE_NAME")
	if label == "" || label == "0" {
		return ""
	}
	if pid, _ := serviceJob(label); pid != os.Getpid() {
		return ""
	}
	return label
}

// registerService gives launchd the job anew, in place of what it has under that name.
func registerService(label, plist string) error {
	exec.Command("launchctl", "bootout", launchdDomain()+"/"+label).Run()
	var err error
	for range 5 { // right after the bootout it may refuse
		var out []byte
		if out, err = exec.Command("launchctl", "bootstrap", launchdDomain(), plist).CombinedOutput(); err == nil {
			return nil
		}
		err = fmt.Errorf("launchctl: %v %s", err, out)
		time.Sleep(time.Second)
	}
	return err
}

// servicesNaming is the user's launchd job that names this folder or something in it, "" if none does.
func servicesNaming(dir string) string {
	names := regexp.MustCompile(regexp.QuoteMeta(xmlEscape(dir)) + `(/|<|\s|"|')`)
	jobs, _ := filepath.Glob(filepath.Join(launchAgents(), "*.plist"))
	for _, j := range jobs {
		if data, err := os.ReadFile(j); err == nil && names.Match(data) {
			return strings.TrimSuffix(filepath.Base(j), ".plist")
		}
	}
	return ""
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// dupTo makes the open file `to` the same as `from` (logsize.go).
func dupTo(from, to int) error { return syscall.Dup2(from, to) }

func ownPids() string { return "" }

const hasSimulators = true

// folderBorn is when it was made, unix ms, 0 if that can't be told.
func folderBorn(dir string) int64 {
	var st syscall.Stat_t
	if syscall.Stat(dir, &st) != nil {
		return 0
	}
	return time.Unix(st.Birthtimespec.Unix()).UnixMilli()
}

// ---- how busy it is (load.go) ----

// memoryGives: macOS makes room by itself, packing what lies unused, and complains when it can't.
const memoryGives = true

// memoryNow counts as Activity Monitor does: used is what programs have (but for what they've marked as not needed), what the system holds
// fast, and what's packed. The rest, files kept in memory say, is given back at once.
func memoryNow() (total, free int64, warned, pressed bool, err error) {
	sizes, err := shortly("/usr/sbin/sysctl", "-n", "hw.memsize", "kern.memorystatus_vm_pressure_level")
	if err != nil {
		return 0, 0, false, false, err
	}
	pages, err := shortly("/usr/bin/vm_stat")
	if err != nil {
		return 0, 0, false, false, err
	}
	return readMemory(sizes, pages)
}

// processMemory is what Activity Monitor calls a program's memory, packed or not; 0 for another user's or one that's gone.
func processMemory(pid int) int64 {
	var usage [12]uint64 // struct rusage_info_v0: ri_uuid, then ri_user_time...; ri_phys_footprint is the eighth after the uuid
	const procInfo, pidRusage = 336, 9
	if _, _, e := syscall.Syscall6(procInfo, pidRusage, uintptr(pid), 0, 0, uintptr(unsafe.Pointer(&usage)), unsafe.Sizeof(usage)); e != 0 {
		return 0
	}
	return int64(usage[9])
}

var pageSizeRe = regexp.MustCompile(`page size of (\d+) bytes`)

// readMemory: the level is 1 when all is well, 2 for a warning, 4 when it's critical. The warning stays on long after memory has come free.
func readMemory(sizes, pages string) (total, free int64, warned, pressed bool, err error) {
	w := strings.Fields(sizes)
	size := pageSizeRe.FindStringSubmatch(pages)
	if len(w) != 2 || size == nil {
		return 0, 0, false, false, errors.New("the memory can't be told")
	}
	total, _ = strconv.ParseInt(w[0], 10, 64)
	page, _ := strconv.ParseInt(size[1], 10, 64)
	count := map[string]int64{}
	for l := range strings.Lines(pages) {
		if name, n, ok := strings.Cut(l, ":"); ok {
			count[name], _ = strconv.ParseInt(strings.Trim(n, " .\n"), 10, 64)
		}
	}
	used := count["Anonymous pages"] - count["Pages purgeable"] + count["Pages wired down"] + count["Pages occupied by compressor"]
	if used <= 0 {
		return 0, 0, false, false, errors.New("the memory can't be told")
	}
	return total, max(total-used*page, 0), w[1] == "2", w[1] == "4", nil
}

func loadNow() (float64, error) {
	s, err := shortly("/usr/sbin/sysctl", "-n", "vm.loadavg") // { 3.21 2.80 2.61 }
	w := strings.Fields(s)
	if err != nil || len(w) < 2 {
		return 0, errors.New("the load can't be told")
	}
	load, err := strconv.ParseFloat(strings.ReplaceAll(w[1], ",", "."), 64)
	if cores := float64(runtime.NumCPU()); err == nil && load > 2*cores {
		if s, err := shortly("/usr/sbin/iostat", "-n", "0", "-c", "3", "-w", "1"); err == nil {
			load = trueLoad(load, cores, s)
		}
	}
	return load, err
}

// trueLoad: a high load average isn't always work. A simulator that starts brings hundreds of programs that mostly wait, for the disk or for
// compressed memory: on Dec 31 it was 137 for 14 cores while two thirds of the processors' time was idle, and builds stood for ten minutes
// "overloaded". So then it goes by how busy the processors really are, by iostat's last two seconds.
func trueLoad(load, cores float64, iostat string) float64 {
	busy, n := 0.0, 0.0
	lines := strings.Split(strings.TrimSpace(iostat), "\n")
	for _, l := range lines[min(3, len(lines)):] { // two of headings, and the first line is since the Mac was started
		if w := strings.Fields(l); len(w) >= 3 {
			if idle, err := strconv.ParseFloat(w[2], 64); err == nil {
				busy, n = busy+1-idle/100, n+1
			}
		}
	}
	if n == 0 || busy/n >= 0.85 {
		return load
	}
	return min(load, busy/n*cores)
}

func shortly(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	return string(out), err
}

// fileNumber knows a folder again wherever it's moved to: APFS never gives its number to another. 0: it isn't there.
func fileNumber(dir string) uint64 {
	if fi, err := os.Stat(dir); err == nil {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			return st.Ino
		}
	}
	return 0
}
