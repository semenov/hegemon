package main

// Installing an agent and signing in to it from the app, without a terminal (hgm-65uzfd). Only when the person asks, and only
// the agent's own way: its official install script, its own sign-in command. The program itself signs in and keeps its login; no token
// is read here. The link and the code are in memory while the sign-in goes on, for whoever asks with GET /agents/setup:
// never in the log, in a file or in what's sent to all devices.
//
// What may pass through us differs. Codex and OpenCode give a link and a code to type on *their* page: nothing comes back, so any
// device will do (signInApp). Claude and Antigravity, away from their computer, give a code on the page that has to be put into the
// program. Anthropic's terms let nobody "collect, store, or intermediate" its credentials, so we don't carry it: they sign in in the browser of
// the computer they're on (signInHere), or in a terminal (docs/engines.md).

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

type agentSetup struct {
	Agent   string `json:"agent"`
	Kind    string `json:"kind"`  // install | signin
	State   string `json:"state"` // working | open (it's the person's turn) | done | failed
	URL     string `json:"url,omitempty"`
	Code    string `json:"code,omitempty"`    // to type on the page
	Until   int64  `json:"until,omitempty"`   // the code's end, unix ms
	Browser bool   `json:"browser,omitempty"` // the program opened the browser on its computer
	Error   string `json:"error,omitempty"`
	Detail  string `json:"detail,omitempty"` // the program's own words
	Began   int64  `json:"began"`

	stop context.CancelFunc
}

const (
	setupInstall = "install"
	setupSignIn  = "signin"

	signInApp  = "app"  // from any device
	signInHere = "here" // only with that computer's own browser
)

var (
	setupMu    sync.Mutex
	setups     = map[string]*agentSetup{} // the last one of each agent
	setupKeeps = 10 * time.Minute         // how long one that's over is told of
	signInMost = 15 * time.Minute         // the person's time in the browser
	installMax = 20 * time.Minute
)

const (
	errSetupNet     = "No connection to where it's downloaded from. Check the internet on the " + computer + " and try again"
	errSetupInstall = "The installation didn't work"
	errSetupMissing = "It was installed, but Lunokod can't find it"
	errSetupSignIn  = "The sign-in didn't work"
	errSetupLate    = "The time for signing in is over. Begin again"
	errSetupStill   = "The browser is done, but the agent still says it's signed out. Try again"
)

type agentWay struct {
	script, shell string // its official installer
	signIn        string
	bin           func() string
}

// From their own pages, Dec 24. A var: the tests have their own.
var agentWays = map[string]agentWay{
	agentClaude:       {"https://claude.ai/install.sh", "bash", signInHere, claudeBin},
	engineCodex:       {"https://chatgpt.com/codex/install.sh", "sh", signInApp, codexBin},
	engineOpenCode:    {"https://opencode.ai/v2/install", "bash", signInApp, opencodeBin},
	engineAntigravity: {"https://antigravity.google/cli/install.sh", "bash", signInHere, agyBin},
}

// setupsNow is what goes on, and which way each agent signs in.
func setupsNow() any {
	setupMu.Lock()
	defer setupMu.Unlock()
	list, ways := []agentSetup{}, map[string]string{}
	for _, c := range agentChecks {
		ways[c.id] = agentWays[c.id].signIn
		if s := setups[c.id]; s != nil {
			list = append(list, *s)
		}
	}
	return map[string]any{"setups": list, "signin": ways, "agents": currentAgents()}
}

func settingUp() bool {
	setupMu.Lock()
	defer setupMu.Unlock()
	for _, s := range setups {
		if !s.over() {
			return true
		}
	}
	return false
}

func (s *agentSetup) over() bool { return s.State == "done" || s.State == "failed" }

// setUpAgent begins one, or finds the same one going on: a button pressed on two devices.
func setUpAgent(id, kind string, body []byte) (int, any) {
	way, ok := agentWays[id]
	if !ok {
		return 404, errBody("no such agent")
	}
	var in struct {
		Here bool `json:"here"` // asked on that very computer: its browser may be opened
	}
	json.Unmarshal(body, &in)
	here := in.Here && computerKind == "mac"
	if kind == setupSignIn {
		if way.signIn == signInHere && !here {
			return 409, errBody("From here it's signed in only in a terminal on the " + computer)
		}
		if !onMac(way.bin()) {
			return 409, errBody(agentName(engineIn(id)) + " isn't installed on the " + computer)
		}
	}
	setupMu.Lock()
	defer setupMu.Unlock()
	if s := setups[id]; s != nil && !s.over() {
		if s.Kind == kind {
			return 200, map[string]bool{"ok": true}
		}
		return 409, coded(whyBusy, errBody("It's being set up already"))
	}
	most := installMax
	if kind == setupSignIn {
		most = signInMost
	}
	ctx, stop := context.WithTimeout(context.Background(), most)
	s := &agentSetup{Agent: id, Kind: kind, State: "working", Began: time.Now().UnixMilli(), stop: stop}
	setups[id] = s
	log.Printf("agents: %s: %s", id, kind)
	go func() {
		defer stop()
		var err error
		if kind == setupInstall {
			err = s.install(ctx, way)
		} else {
			err = s.signIn(ctx, here)
		}
		s.end(ctx, err)
	}()
	return 200, map[string]bool{"ok": true}
}

// dropSetup stops it, or takes away the word of one that's over.
func dropSetup(id string) (int, any) {
	setupMu.Lock()
	defer setupMu.Unlock()
	if s := setups[id]; s != nil {
		s.stop()
		delete(setups, id)
	}
	return 200, map[string]bool{"ok": true}
}

// agentSetupError has our words, and the program's.
type agentSetupError struct{ text, detail string }

func (e agentSetupError) Error() string { return e.text }

func (s *agentSetup) end(ctx context.Context, err error) {
	setupMu.Lock()
	defer setupMu.Unlock()
	s.URL, s.Code, s.Until, s.State = "", "", 0, "done"
	if err != nil {
		s.State, s.Error = "failed", errSetupInstall
		if s.Kind == setupSignIn {
			s.Error = errSetupSignIn
		}
		var e agentSetupError
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded) && s.Kind == setupSignIn:
			s.Error = errSetupLate
		case errors.As(err, &e):
			s.Error, s.Detail = e.text, e.detail
		}
	}
	if setups[s.Agent] != s { // called off
		log.Printf("agents: %s: %s called off", s.Agent, s.Kind)
		return
	}
	log.Printf("agents: %s: %s %s %s", s.Agent, s.Kind, s.State, s.Error) // not Detail: it's the program's
	time.AfterFunc(setupKeeps, func() {
		setupMu.Lock()
		defer setupMu.Unlock()
		if setups[s.Agent] == s {
			delete(setups, s.Agent)
		}
	})
}

// open: it's the person's turn.
func (s *agentSetup) open(url, code string, until int64, browser bool) {
	setupMu.Lock()
	defer setupMu.Unlock()
	s.State, s.URL, s.Code, s.Until, s.Browser = "open", url, code, until, browser
}

// ---- installing ----

func (s *agentSetup) install(ctx context.Context, way agentWay) error {
	// The whole script first: `curl | bash` runs half of one when the network breaks, and says it's well when curl got nothing.
	f, err := os.CreateTemp("", "lunokod-install-*.sh")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = fetchScript(ctx, way.script, f)
	f.Close()
	if err != nil {
		return agentSetupError{errSetupNet, clip(oneLine(err.Error()), 300)}
	}
	cmd := setupCommand(ctx, way.shell, f.Name())
	cmd.Env = append(cmd.Env, "CODEX_NON_INTERACTIVE=1")
	out := &tailBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		text := errSetupInstall
		if netRe.MatchString(out.String()) {
			text = errSetupNet
		}
		return agentSetupError{text, clip(lastLines(plain(out.String()), 4), 600)}
	}
	if !onMac(way.bin()) {
		return agentSetupError{errSetupMissing, clip(lastLines(plain(out.String()), 4), 600)}
	}
	checkAnew(s.Agent)
	return nil
}

var netRe = regexp.MustCompile(`(?i)could ?n.t resolve host|couldn't connect|failed to connect|connection (timed out|reset|refused)|network is unreachable|curl: \((6|7|28|35|56)\)`)

func fetchScript(ctx context.Context, url string, to io.Writer) error {
	ctx, done := context.WithTimeout(ctx, time.Minute)
	defer done()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}
	head := make([]byte, 2)
	if _, err := io.ReadFull(resp.Body, head); err != nil {
		return err
	}
	if string(head) != "#!" { // a page saying it isn't available in this country, say
		return errors.New("it isn't an installer that came")
	}
	if _, err := to.Write(head); err != nil {
		return err
	}
	_, err = io.Copy(to, resp.Body)
	return err
}

// setupCommand has a session of its own: without a terminal the scripts ask nothing, and a stop ends all of it.
func setupCommand(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir, cmd.Env = homeDir, cleanEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

var (
	ansiRe = regexp.MustCompile(`\x1b\][^\x07]*\x07|\x1b\[[0-9;?]*[A-Za-z]`)
	urlRe  = regexp.MustCompile(`https?://\S+`)
	codeRe = regexp.MustCompile(`(?m)^\s*([A-Z0-9]{4,}-[A-Z0-9]{4,})\s*$`)
)

// plain is a program's output without colors and what a line drew over itself.
func plain(s string) string {
	lines := strings.Split(strings.ReplaceAll(ansiRe.ReplaceAllString(s, ""), "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = l[strings.LastIndex(l, "\r")+1:]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// saidWhy is the end of a sign-in's output, without its links and codes.
func saidWhy(s string) string {
	var out []string
	for _, l := range strings.Split(plain(s), "\n") {
		if l = strings.TrimSpace(l); l != "" && !urlRe.MatchString(l) && !codeRe.MatchString(l) {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return clip(out[len(out)-1], 300)
}

// ---- signing in ----

func (s *agentSetup) signIn(ctx context.Context, here bool) error {
	var err error
	switch {
	case s.Agent == engineOpenCode:
		err = s.signInOpenCode(ctx)
	case s.Agent == agentClaude:
		err = s.signInBrowser(ctx, claudeBin(), "auth", "login")
	case s.Agent == engineAntigravity:
		err = s.signInBrowser(ctx, agyBin(), "login")
	case here:
		err = s.signInBrowser(ctx, codexBin(), "login")
	default:
		err = s.signInCodex(ctx)
	}
	if err != nil {
		return err
	}
	if s.Agent == engineCodex {
		cxNoLogin.Store(true) // so that a server that runs with the old login isn't asked
	}
	checkAnew(s.Agent)
	if stateOf(s.Agent) == agentOut {
		return agentSetupError{errSetupStill, ""}
	}
	return nil
}

// signInBrowser: the program opens the browser on its computer, and hears from it itself.
func (s *agentSetup) signInBrowser(ctx context.Context, bin string, args ...string) error {
	cmd := setupCommand(ctx, bin, args...)
	in, err := cmd.StdinPipe() // held open: an end of the input would be an empty answer
	if err != nil {
		return err
	}
	defer in.Close()
	out := &tailBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		return err
	}
	s.open("", "", 0, true)
	if err := cmd.Wait(); err != nil {
		return agentSetupError{errSetupSignIn, saidWhy(out.String())}
	}
	return nil
}

// signInCodex: a link and a code to type there; the program waits and ends by itself.
func (s *agentSetup) signInCodex(ctx context.Context) error {
	cmd := setupCommand(ctx, codexBin(), "login", "--device-auth")
	out := &tailBuffer{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		return err
	}
	over := make(chan error, 1)
	go func() { over <- cmd.Wait() }()
	look := time.NewTicker(200 * time.Millisecond)
	defer look.Stop()
	for shown := false; ; {
		select {
		case err := <-over:
			if err != nil {
				return agentSetupError{errSetupSignIn, saidWhy(out.String())}
			}
			return nil
		case <-look.C:
			text := plain(out.String())
			link, code := urlRe.FindString(text), codeRe.FindStringSubmatch(text)
			if !shown && trustedLink(link) && code != nil {
				shown = true
				s.open(link, code[1], time.Now().Add(signInMost).UnixMilli(), false)
			}
		}
	}
}

// trustedLink: what the person is sent to is the agent's own page.
func trustedLink(s string) bool {
	return slices.ContainsFunc([]string{"https://auth.openai.com/", "https://opencode.ai/"}, func(p string) bool { return strings.HasPrefix(s, p) })
}

type ocAttempt struct {
	ID     string `json:"attemptID"`
	URL    string `json:"url"`
	Says   string `json:"instructions"` // "Enter code: ABCD-EFGH"
	Status string `json:"status"`
	Why    string `json:"message"`
	Time   struct {
		Expires float64 `json:"expires"`
	} `json:"time"`
}

// signInOpenCode goes by its server's own calls; the server that began an attempt has to see it through.
func (s *agentSetup) signInOpenCode(ctx context.Context) error {
	srv := ocRunning()
	if srv == nil {
		var err error
		if srv, err = ocSpawn(nil, "", nil); err != nil {
			return agentSetupError{errSetupSignIn, clip(oneLine(err.Error()), 300)}
		}
		defer srv.stop()
	}
	at := "/api/integration/opencode/connect/oauth"
	var a ocAttempt
	err := srv.call("POST", at, map[string]any{"methodID": "device"}, &a)
	for i := 0; err != nil && i < 20 && ctx.Err() == nil; i++ { // just started, it doesn't know its own sign-in yet: 500 for a second
		time.Sleep(ocAskEvery / 4)
		err = srv.call("POST", at, map[string]any{"methodID": "device"}, &a)
	}
	if err != nil {
		return agentSetupError{errSetupSignIn, clip(oneLine(err.Error()), 300)}
	}
	at += "/" + a.ID
	if !trustedLink(a.URL) {
		srv.call("DELETE", at, nil, nil)
		return agentSetupError{errSetupSignIn, ""}
	}
	_, code, _ := strings.Cut(a.Says, ": ")
	if !codeRe.MatchString(code) {
		code = ""
	}
	s.open(a.URL, code, int64(a.Time.Expires), false)
	misses := 0
	for {
		select {
		case <-ctx.Done():
			srv.call("DELETE", at, nil, nil)
			return ctx.Err()
		case <-time.After(ocAskEvery):
		}
		srv.wanted()
		var now ocAttempt
		err := srv.call("GET", at, nil, &now)
		var st ocStatus
		switch {
		case errors.As(err, &st) || err != nil && misses >= 5: // it has forgotten the attempt, or is gone itself
			return agentSetupError{errSetupSignIn, clip(oneLine(err.Error()), 300)}
		case err != nil:
			misses++
		case now.Status == "complete":
			return nil
		case now.Status == "expired":
			return agentSetupError{errSetupLate, ""}
		case now.Status == "failed":
			return agentSetupError{errSetupSignIn, clip(oneLine(now.Why), 300)}
		default:
			misses = 0
		}
	}
}

var ocAskEvery = 2 * time.Second

func engineIn(id string) string {
	if id == agentClaude {
		return ""
	}
	return id
}

// checkAnew asks this agent now, and waits.
func checkAnew(id string) {
	if i := slices.IndexFunc(agentChecks, func(c agentCheck) bool { return c.id == id }); i >= 0 {
		askAgent(i, 0)
	}
}

// goOnSignedIn: the tasks that stopped because the agent was signed out go on; the person has just seen to it.
func goOnSignedIn(id string) {
	loginBack(id)
	for _, c := range append(allChats(), allTopics()...) {
		n := 0
		c.mu.Lock()
		for i := range c.todos {
			if t := &c.todos[i]; t.waitsForSignIn() == id {
				c.unblock(i)
				t.queuedNow()
				n++
			}
		}
		if n > 0 {
			log.Printf("chat %s: signed in to %s again: %d tasks go on", c.meta.ID[:8], id, n)
			c.todosChanged()
		}
		chat := c.meta.ID
		broke := !c.isRoom() && !c.meta.Archived && c.brokeOffSignedOut(id)
		topic := c.isTopic()
		c.mu.Unlock()
		if broke { // what was written there still waits for its answer
			goOnAfterSignIn(chat)
		}
		if !topic {
			c.autoStep()
		}
	}
	listChanged()
}

const fromSignIn = "After signing in"

// goOnAfterSignIn takes up what the chat's last answer broke off for want of a sign-in: the person signed in from this chat.
func goOnAfterSignIn(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.busy() && c.meta.Cut == nil && c.brokeOffSignedOut("") {
		if cut := c.unfinished(); cut != nil {
			cut.SignedIn, cut.Background = true, nil
			c.meta.Cut = cut
			if c.proc != nil && len(c.state.Background) == 0 { // whether one that runs takes the new login isn't known
				c.proc.stop()
				c.proc = nil
			}
			go c.goOn()
		}
	}
	return 200, map[string]bool{"ok": true}
}

// brokeOffSignedOut: the last answer did, not longer than a day ago if an agent is named, and it was this one. Caller holds c.mu.
func (c *Chat) brokeOffSignedOut(agent string) bool {
	for i := len(c.items) - 1; i >= 0; i-- {
		switch it := c.items[i]; it.Kind {
		case "notice", "task":
		case "turn":
			out := signedOutAgent(it.Error)
			return out != "" && (agent == "" || out == agent && time.Since(it.TS) < 24*time.Hour)
		default:
			return false
		}
	}
	return false
}
