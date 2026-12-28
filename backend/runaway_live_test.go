package main

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRunawayLive has the real Claude Code run a command that writes 2 GB, in the foreground and in the background. A lower limit
// than the real one, to spare the disk.
//
//	TOWER_RUNAWAY_LIVE=1 [TOWER_PARITY_OUT=dir] go test -run TestRunawayLive -count=1 .
func TestRunawayLive(t *testing.T) {
	if os.Getenv("TOWER_RUNAWAY_LIVE") == "" {
		t.Skip("TOWER_RUNAWAY_LIVE=1 has the real Claude run a command whose output runs away")
	}
	l := liveLab(t, os.Getenv("TOWER_PARITY_OUT"), swClaude)
	l.run([]parityProbe{
		{"foreground", false, func(x *probe) {
			x.runsAway("Обычным вызовом Bash, без run_in_background и с timeout 60000,")
		}},
		{"background", false, func(x *probe) { x.runsAway("В фоне (run_in_background: true)") }},
	}, nil, 2)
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
				if strings.Contains(it.Result, "Hegemon stopped") {
					result = it.Result
				}
			}
			if it.Kind == "text" {
				said = it.Text
			}
		}
		return said, result
	}
	x.until(40*time.Second, func() bool { _, r := told(); return strings.Contains(r, "Hegemon stopped") })
	x.idle(c)
	said, result := told()
	x.check(strings.Contains(result, "Hegemon stopped"), "the reason is in the result", clip(result, 400))
	x.res("?", "what it says", said)
}
