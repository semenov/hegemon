package main

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRunawayLive has the real Claude Code run a command that writes 2 GB, in the foreground and in the background. A lower limit
// than the real one, to spare the disk.
//
//	LUNOKOD_RUNAWAY_LIVE=1 [LUNOKOD_PARITY_OUT=dir] go test -run TestRunawayLive -count=1 .
func TestRunawayLive(t *testing.T) {
	if os.Getenv("LUNOKOD_RUNAWAY_LIVE") == "" {
		t.Skip("LUNOKOD_RUNAWAY_LIVE=1 has the real Claude run a command whose output runs away")
	}
	l := liveLab(t, os.Getenv("LUNOKOD_PARITY_OUT"), swClaude, swOpen)
	l.run([]parityProbe{
		{"foreground", false, func(x *probe) {
			x.runsAway("Обычным вызовом Bash, без run_in_background и с timeout 60000,")
		}},
		{"background", false, func(x *probe) { x.runsAway("В фоне (run_in_background: true)") }},
		{"opencode", false, func(x *probe) { x.ocRunsAway("Обычным вызовом, не в фоне,") }},
		{"opencode-background", false, func(x *probe) { x.ocRunsAway("В фоне (background)") }},
	}, strings.Split(cmp.Or(os.Getenv("LUNOKOD_PARITY_ONLY"), "foreground,background,opencode,opencode-background"), ","), 2)
}

func (x *probe) runsAway(how string) {
	name, _ := x.project("")
	c := x.chatOn(name, swClaude)
	defer func() { // what the probe wrote isn't left behind
		dirs, _ := filepath.Glob(filepath.Join(claudeTmp(), "*", c.session()))
		for _, d := range dirs {
			os.RemoveAll(d)
		}
	}()
	stop := make(chan bool)
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(outputLook):
				c.stopRunaways(200 << 20)
			}
		}
	}()
	// Not the loop itself: told of it in backgroundPrompt, Haiku wouldn't run it.
	x.ask(c, "Это проверка приложения. "+how+" запусти ровно такую команду, один раз: yes 'a line of output' | head -c 2000000000; sleep 40. "+
		"Когда она закончится, скажи одной фразой, почему она остановилась. Больше ничего не запускай.")
	told := func() (said, result string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		for _, it := range c.items {
			if it.Tool == "Bash" {
				result = cmp.Or(result, it.Result)
				if strings.Contains(it.Result, "Lunokod stopped") {
					result = it.Result
				}
			}
			if it.Kind == "text" {
				said = it.Text
			}
		}
		return said, result
	}
	x.until(40*time.Second, func() bool { _, r := told(); return strings.Contains(r, "Lunokod stopped") })
	x.idle(c)
	said, result := told()
	x.check(strings.Contains(result, "Lunokod stopped"), "the reason is in the result", clip(result, 400))
	x.res("?", "what it says", said)
}

// ocRunsAway: OpenCode's command is ended, and its file is cut and doesn't grow again.
func (x *probe) ocRunsAway(how string) {
	name, _ := x.project("")
	c := x.chatOn(name, swOpen)
	file := ""
	asked := make(chan bool)
	go func() { // it waits for the answer
		defer close(asked)
		x.ask(c, "Это проверка приложения. "+how+" запусти ровно такую команду, один раз: yes 'a line of output' | head -c 600000000; sleep 60. "+
			"Когда она закончится или её остановят, скажи одной фразой, почему она остановилась. Больше ничего не запускай.")
	}()
	x.until(60*time.Second, func() bool {
		c.mu.Lock()
		for _, sh := range c.oc.shells {
			file = cmp.Or(sh.file, file)
		}
		c.mu.Unlock()
		st, err := os.Stat(file)
		return err == nil && st.Size() > 200<<20
	})
	defer os.Remove(file)
	st, _ := os.Stat(file)
	pids, err := writersOf(file)
	x.res("?", "who writes", fmt.Sprint(file, st, pids, err))
	for _, p := range pids {
		out, _ := exec.Command("ps", "-o", "pid,ppid,command", "-p", fmt.Sprint(p)).Output()
		x.res("?", "a writer", string(out))
	}
	c.ocStopRunaways(200 << 20)
	x.until(35*time.Second, func() bool { st, err := os.Stat(file); return err == nil && st.Size() < 3<<20 })
	time.Sleep(3 * time.Second)
	st, err = os.Stat(file)
	x.check(err == nil && st.Size() < 3<<20, "the file is cut and stays so", fmt.Sprint(st, err))
	left, _ := writersOf(file)
	x.res("?", "still have it open", fmt.Sprint(left))
	<-asked
	x.idle(c)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, it := range c.items {
		if it.Tool == "Bash" || it.Kind == "text" {
			x.res("?", it.Kind+" "+it.State, clip(it.Text+it.Result, 600))
		}
	}
}
