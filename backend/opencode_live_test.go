package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestPlay plays a script with a real model on a project of its own, and writes down all that happened: how
// well a model follows our rules is seen only this way. It spends the plan of whoever the model belongs to,
// never OpenRouter's balance (its address is taken from OpenCode here).
//
//	TOWER_PLAY=script.json TOWER_PLAY_OUT=out.txt go test -run TestPlay -count=1 -timeout 30m .
//
// {"model": an agent's name (its cheap model) or a model, "setup": "<shell, in the project's folder>", "steps": [
//
//	{"say": "…"}                       a message to the project's chat, and all that follows from it
//	{"task": "…", "readonly": true}    a task added by hand, till it's done or blocked
//	{"answer": "…"}                    to the last task: an answer, or something more
//	{"during": "…"}                    to the task that's being done, a moment after it began: a word from the user
//	{"compact": true}                  the chat's conversation; with "task" set, that of its session, midway
//	{"stop": true}                     Stop in the task's session, once it's at work
//	{"allow": true}                    the card that waits in the project's chat (a message there refuses it)
//	{"wait": 20}                       seconds, before the next one, with a task under way
//	{"run": "<shell>"}                 its output goes into the record
//	{"at_once": 2}]}
func TestPlay(t *testing.T) {
	file := os.Getenv("TOWER_PLAY")
	if file == "" {
		t.Skip("TOWER_PLAY=<script> plays it with a real model")
	}
	type step struct {
		Say, Task, Answer, During, Run string
		Readonly, Compact, Stop, Allow bool
		AtOnce                         int `json:"at_once"`
		Wait                           int
	}
	var play struct {
		Model, Setup string
		Copies       bool
		Steps        []step
	}
	data, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(data, &play)
	}
	if err != nil {
		t.Fatal(err)
	}
	play.Model = liveModel(play.Model)
	out, err := os.Create(envOr("TOWER_PLAY_OUT", file+".out"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	began := time.Now()
	say := func(f string, a ...any) { fmt.Fprintf(out, f+"\n", a...) }

	emptyState(t)
	t.Setenv("OPENROUTER_API_KEY", "none")
	t.Setenv("OPENCODE_CONFIG_CONTENT", `{"provider":{"openrouter":{"options":{"apiKey":"none","baseURL":"http://127.0.0.1:9/v1"}}}}`)
	home, _ := os.MkdirTemp("", "hegemon-play")
	home = realPath(home)
	bin := filepath.Join(home, "bin")
	os.MkdirAll(bin, 0o755)
	if b, err := exec.Command("go", "build", "-o", filepath.Join(bin, "hegemon"), ".").CombinedOutput(); err != nil {
		t.Fatalf("%s", b)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	project := filepath.Join(home, "shop")
	os.MkdirAll(project, 0o755)
	sh := func(cmd string) string {
		c := exec.Command("/bin/zsh", "-c", cmd)
		c.Dir = project
		b, err := c.CombinedOutput()
		if err != nil {
			b = append(b, []byte(fmt.Sprintf("[%v]", err))...)
		}
		return strings.TrimSpace(string(b))
	}
	if play.Setup != "" {
		say("setup: %s", sh(play.Setup))
	}
	was := conf()
	cfg.ProjectsDir = home
	t.Cleanup(func() { cfg = was })
	go serveLocal(socketPath())
	limits := func() string { return string(mustJSON(currentGo().Windows)) }
	if engineOf(play.Model) == engineAntigravity {
		go serveMail()
		limits = func() string {
			askAntigravityLimits()
			return string(mustJSON(currentAntigravityLimits()))
		}
	} else if engineOf(play.Model) == engineCodex {
		go serveMail()
		refreshCodex()
		limits = func() string { return string(mustJSON(currentCodexLimits())) }
	} else if err := refreshGo(true); err != nil && engineOf(play.Model) != "" {
		t.Fatal(err)
	}
	liveModels(t, play.Model)
	say("limits before: %s", limits())
	c := testChat(t, newUUID())
	c.meta.Project, c.meta.Model, c.meta.Engine = "shop", play.Model, engineOf(play.Model)
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() {
		for _, x := range append(openRooms(), c) {
			x.mu.Lock()
			x.agClose()
			x.mu.Unlock()
		}
		if s := ocRunning(); s != nil {
			s.stop()
			<-s.gone
		}
		chatsMu.Lock()
		delete(chats, c.meta.ID)
		chatsMu.Unlock()
		os.RemoveAll(home)
	})

	seen := map[string]string{}
	full := map[string][]string{}         // Antigravity's logs: each time Google had no room for the model or for the review
	record := func(who string, r *Chat) { // what's new in it
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.ag.p != nil {
			if data, err := os.ReadFile(r.ag.p.logPath); err == nil {
				full[r.ag.p.logPath] = regexp.MustCompile(`(?m)^.*(attempt \d+ failed|safety gate run failed).*$`).FindAllString(string(data), -1)
			}
		}
		for _, it := range r.items {
			if it.State == "streaming" || it.State == "running" || it.Kind == "thinking" {
				continue
			}
			what := fmt.Sprintf("%s %s %s %s", it.State, it.Text, it.Result, it.Answer)
			if it.Bg != nil {
				what += it.Bg.Status
			}
			if seen[it.ID] == what {
				continue
			}
			again := seen[it.ID] != ""
			seen[it.ID] = what
			at := it.TS.Sub(began).Seconds()
			switch it.Kind {
			case "tool":
				var in map[string]any
				json.Unmarshal(it.Input, &in)
				arg := fmt.Sprint(in["command"])
				if in["command"] == nil {
					arg = clip(string(it.Input), 300)
				}
				if again {
					arg = "(again) " + clip(arg, 60)
				}
				say("%6.0f %s [%s %s] %s\n         -> %s", at, who, it.Tool, it.State, clip(arg, 3000), strings.ReplaceAll(clip(it.Result, 500), "\n", "\n         "))
			case "turn":
				say("%6.0f %s ---- turn over %.0f s %s %s", at, who, float64(it.DurationMS)/1000, it.State, it.Error)
			case "task":
				say("%6.0f %s [CARD] %s %q", at, who, it.Todo.Key, it.Todo.Title)
			default:
				say("%6.0f %s <%s %s %s> %s %s", at, who, it.Kind, it.From, it.State, it.Text+it.Summary, it.Answer)
			}
		}
	}
	rooms := func() (list []*Chat) {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, l := range [][]Todo{c.doneTodos, c.todos} {
			for _, x := range l {
				if r := getChat(x.Room); r != nil {
					list = append(list, r)
				}
			}
		}
		return list
	}
	all := func() {
		record("CHAT", c)
		done := map[*Chat]bool{}
		for i, r := range rooms() {
			if !done[r] {
				done[r] = true
				record(fmt.Sprintf("  T%d", i+1), r)
			}
		}
	}
	idle := func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.busy() && c.state.Status != "waiting" || len(c.queued) > 0 || c.busyInBackground() || len(c.auto().Jobs) > 0 {
			return false
		}
		return c.pick(false, nil) < 0 && c.pick(true, nil) < 0
	}
	settle := func(most time.Duration) {
		for end, quiet := time.Now().Add(most), 0; time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			all()
			if quiet++; !idle() {
				quiet = 0
			}
			if quiet > 10 {
				return
			}
			if quiet == 0 {
				go c.autoStep()
				time.Sleep(300 * time.Millisecond)
			}
		}
		say("!!!! not over in %s", most)
		t.Errorf("not over in %s", most)
	}
	running := func() (r *Chat) { // the task's session, once it has done something
		for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			for _, x := range rooms() {
				x.mu.Lock()
				n := 0
				for _, it := range x.items {
					if it.Kind == "tool" {
						n++
					}
				}
				ok := (x.busy() || x.busyInBackground()) && n > 1
				x.mu.Unlock()
				if ok {
					return x
				}
			}
		}
		return nil
	}
	card := func() (req string) { // the one that waits in the project's chat
		c.mu.Lock()
		defer c.mu.Unlock()
		for id, item := range c.asks {
			if it := c.item(item); it != nil && it.State == "pending" {
				req = id
			}
		}
		return req
	}
	last := ""
	for i, s := range play.Steps {
		say("\n======== %d. %s", i+1, mustJSON(s))
		wait := true
		switch {
		case s.AtOnce > 0:
			status, resp := switchAuto(c.meta.ID, mustJSON(map[string]int{"at_once": s.AtOnce}))
			say("%d %v", status, resp)
		case s.Allow:
			status, resp := answer(c.meta.ID, mustJSON(map[string]any{"request_id": card(), "allow": true}))
			say("%d %v", status, resp)
		case s.Say != "":
			if req := card(); req != "" { // a card that waits: allowed only by a step of its own
				answer(c.meta.ID, mustJSON(map[string]any{"request_id": req, "allow": false}))
			}
			if status, resp := c.send(messageIn{Text: s.Say}); status != 200 {
				t.Fatalf("%d %v", status, resp)
			}
		case s.Task != "":
			last = newUUID()
			c.mu.Lock()
			c.todos = append(c.todos, Todo{ID: last, Text: s.Task, Created: time.Now().UnixMilli(), Auto: true, ReadOnly: s.Readonly, Model: play.Model})
			c.saveTasks()
			c.mu.Unlock()
			go c.autoStep()
			// What comes during it goes in while it's at work.
			wait = i+1 == len(play.Steps) || play.Steps[i+1].During == "" && !play.Steps[i+1].Stop && !play.Steps[i+1].Compact && play.Steps[i+1].Wait == 0
		case s.Answer != "":
			if last == "" {
				c.mu.Lock()
				if len(c.todos) > 0 {
					last = c.todos[len(c.todos)-1].ID
				} else if len(c.doneTodos) > 0 {
					last = c.doneTodos[0].ID
				}
				c.mu.Unlock()
			}
			status, resp := answerTodo(c.meta.ID, mustJSON(map[string]string{"id": last, "text": s.Answer}))
			say("%d %v", status, resp)
		case s.During != "", s.Stop, s.Compact:
			r := c
			if x := running(); x != nil {
				r = x
			}
			switch {
			case s.Stop:
				interrupt(r.meta.ID)
			case s.Compact:
				r.send(messageIn{Text: "/compact"})
			default:
				r.send(messageIn{Text: s.During, note: userNote})
			}
			if r == c {
				say("(in the project's chat)")
			}
			wait = i+1 == len(play.Steps) || play.Steps[i+1].During == ""
		case s.Wait > 0:
			for end := time.Now().Add(time.Duration(s.Wait) * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
				all()
			}
			continue
		case s.Run != "":
			say("%s", sh(s.Run))
			continue
		}
		if wait {
			settle(30 * time.Minute)
		}
		c.mu.Lock()
		for _, x := range c.todos {
			say("## %s %q waits: failed=%v model=%s\n%s\nreplies %q steps:%s", x.Key, x.Title, x.Failed, x.Model, x.Skipped, x.Replies, stepsOf(x))
		}
		for _, x := range c.doneTodos {
			if x.Done > began.UnixMilli() && seen["done"+x.ID] != fmt.Sprint(x.Done) {
				seen["done"+x.ID] = fmt.Sprint(x.Done)
				say("## %s %q DONE model=%s readonly=%v\n%s\nsteps:%s", x.Key, x.Title, x.Model, x.ReadOnly, x.Result, stepsOf(x))
			}
		}
		c.mu.Unlock()
	}
	time.Sleep(6 * time.Second) // the limits come 5 s after a turn
	say("\nlimits after: %s, %.0f s in all", limits(), time.Since(began).Seconds())
	n := 0
	for _, r := range append(rooms(), c) {
		r.mu.Lock()
		n += r.state.OutputTokens
		say("context %d, output %d tokens", r.meta.ContextTokens, r.state.OutputTokens)
		r.mu.Unlock()
	}
	say("output %d tokens", n)
	for _, lines := range full {
		for _, l := range lines {
			say("google: %s", clip(l, 300))
		}
	}
}

func stepsOf(t Todo) string {
	out := ""
	for _, s := range t.steps() {
		out += "\n  - " + s.Text
	}
	return out
}
