package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// shuffled is a chat through which messages go while everything else happens to it: limits, Stop, messages taken back, sent twice by the app,
// restarts, crashes, Claude's death, another model. What's written is never lost, never there twice, and never done twice without a reason.
type shuffled struct {
	*newsRig
	rnd   *rand.Rand
	n     int
	read  int               // of the file with what Claude got
	inbox []gotLine         // got by the Claude that runs, not read yet
	alive *claudeProc       // that Claude
	said  map[string]string // client id: words, of what the server has taken
	back  map[string]bool   // taken back
	done  map[string]int    // how many times an agent took it up
	may   map[string]bool   // more than once, for a reason
	turn  bool              // Claude is at work
	log   []string
}

type gotLine struct{ uuid, text string }

func (s *shuffled) note(f string, a ...any) { s.log = append(s.log, fmt.Sprintf(f, a...)) }

// listen reads what Claude has got since.
func (s *shuffled) listen() {
	s.c.mu.Lock()
	p := s.c.proc
	s.c.mu.Unlock()
	if p != s.alive {
		s.alive, s.inbox, s.turn = p, nil, false
	}
	mark := fmt.Sprint("mark-", s.n, "-", s.rnd.Int63())
	if p != nil { // what's written before it is in the file once it is
		p.write(map[string]any{"type": "mark", "mark": mark})
		s.got(mark)
	}
	data, _ := os.ReadFile(s.sent)
	for _, l := range strings.Split(string(data[s.read:]), "\n") {
		var d struct {
			Type, UUID string
			Message    struct{ Content []struct{ Type, Text string } }
		}
		if json.Unmarshal([]byte(l), &d) != nil || d.Type != "user" || len(d.Message.Content) == 0 {
			continue
		}
		s.inbox = append(s.inbox, gotLine{d.UUID, d.Message.Content[len(d.Message.Content)-1].Text})
	}
	s.read = len(data)
}

func (s *shuffled) hear(l string) {
	s.c.mu.Lock()
	p := s.c.proc
	s.c.mu.Unlock()
	if p != nil {
		s.c.handleLine(p, []byte(l))
	}
}

// takes: Claude reads the next message.
func (s *shuffled) takes() {
	if len(s.inbox) == 0 {
		return
	}
	g := s.inbox[0]
	s.inbox = s.inbox[1:]
	for id, w := range s.said {
		if w == g.text {
			s.done[id]++
		}
	}
	s.turn = true
	s.note("  Claude takes %q", g.text)
	s.hear(string(mustJSON(map[string]any{"type": "user", "isReplay": true, "uuid": g.uuid, "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": g.text}}}})))
}

func (s *shuffled) works() {
	if s.turn {
		s.hear(fmt.Sprintf(`{"type":"assistant","message":{"id":"m%d","content":[{"type":"text","text":"some of it %d"}]}}`, s.n, s.n))
	}
}

func (s *shuffled) ends(l string) {
	if s.turn {
		s.turn = false
		s.hear(l)
	}
}

func (s *shuffled) all(why string) {
	for id := range s.said {
		s.may[id] = true
	}
	s.note("%s", why)
}

func (s *shuffled) step() {
	s.n++
	s.listen()
	switch k := s.rnd.Intn(100); {
	case k < 28:
		id := "c" + strconv.Itoa(s.n)
		text := "words " + strconv.Itoa(s.n)
		s.note("say %s", id)
		if s.call("POST", "messages", map[string]any{"text": text, "client_id": id}) == 200 {
			s.said[id] = text
		}
	case k < 33 && len(s.said) > 0: // the app didn't hear the answer
		ids := slices.Sorted(maps.Keys(s.said))
		id := ids[s.rnd.Intn(len(ids))]
		if !s.back[id] {
			s.note("say again %s (%s)", id, itemOf(s.c, "u-"+id).State)
			s.call("POST", "messages", map[string]any{"text": s.said[id], "client_id": id})
		}
	case k < 50:
		s.takes()
	case k < 60:
		s.works()
	case k < 72:
		s.note("the end")
		s.ends(turnDone)
	case k < 78 && s.turn:
		s.all("the limit")
		limitTill(time.Now().Add(time.Hour))
		s.hear(string(mustJSON(map[string]any{"type": "assistant", "message": map[string]any{"id": "l" + strconv.Itoa(s.n), "content": []any{map[string]any{"type": "text", "text": hitLimit}}}})))
		s.ends(`{"type":"result","subtype":"success","is_error":true,"result":"` + hitLimit + `"}`)
	case k < 83:
		s.note("the limit is back")
		s.limitBack()
		goOnAfterLimits()
	case k < 86 && s.turn:
		s.note("stop")
		s.call("POST", "interrupt", nil)
		s.ends(`{"type":"result","subtype":"error_during_execution","is_error":true}`)
	case k < 93:
		s.c.mu.Lock()
		var free []string
		for _, it := range s.c.items {
			if it.Kind == "user" && it.Takeable {
				free = append(free, it.ID)
			}
		}
		s.c.mu.Unlock()
		if len(free) == 0 {
			return
		}
		item := free[s.rnd.Intn(len(free))]
		id := strings.TrimPrefix(item, "u-")
		i := slices.IndexFunc(s.inbox, func(g gotLine) bool { return g.text == s.said[id] })
		got := make(chan int, 1)
		go func() { got <- s.call("POST", "takeback", map[string]any{"item": item}) }()
		s.c.mu.Lock()
		known := s.c.loose[item] != nil
		s.c.mu.Unlock()
		if !known {
			s.note("take back %s, which is offered in vain: %d", id, <-got)
			return
		}
		answersCancel(s.t, s.autoRig, item, i >= 0)
		if i >= 0 {
			s.inbox = slices.Delete(s.inbox, i, i+1)
		}
		status := <-got
		s.note("take back %s: %d", id, status)
		if status == 200 {
			s.back[id] = true
		}
	case k < 95:
		s.all("restart")
		s.restart()
	case k < 97:
		s.all("crash")
		s.c.mu.Lock()
		going := s.c.answering()
		s.c.mu.Unlock()
		_, had := s.turns()
		s.crashSaved()
		if _, cut := s.turns(); going != (cut == had+1) || !going && cut != had {
			s.t.Fatalf("an answer was under way: %v, and shown: %d, then %d\n%s", going, had, cut, strings.Join(s.log, "\n"))
		}
		if going && s.rnd.Intn(2) == 0 {
			s.note("go on")
			s.call("POST", "goon", nil)
			waitFor(s.t, "it goes on", func() bool { s.c.mu.Lock(); defer s.c.mu.Unlock(); return s.c.busy() })
		}
	case k < 98:
		s.c.mu.Lock()
		p := s.c.proc
		s.c.mu.Unlock()
		if p != nil {
			s.all("Claude dies")
			p.cmd.Process.Kill()
			waitFor(s.t, "its end", func() bool { s.c.mu.Lock(); defer s.c.mu.Unlock(); return s.c.proc != p })
		}
	default:
		s.all("another model")
		patchChat(s.c.meta.ID, mustJSON(map[string]any{"model": []string{"opus", "sonnet", "haiku"}[s.rnd.Intn(3)], "go_on": true}))
	}
}

func (s *shuffled) check() error {
	s.c.mu.Lock()
	defer s.c.mu.Unlock()
	for id, w := range s.said {
		n := 0
		var it *Item
		for _, x := range s.c.items {
			if x.Kind == "user" && x.Text == w {
				n, it = n+1, x
			}
		}
		switch {
		case s.back[id] && n > 0:
			return fmt.Errorf("%s was taken back, and it's there: %s", id, it.State)
		case s.back[id] && s.done[id] > 0:
			return fmt.Errorf("%s was taken back, and done", id)
		case s.back[id]:
		case n != 1:
			return fmt.Errorf("%s stands there %d times", id, n)
		case it.State == "sent" && s.done[id] == 0:
			return fmt.Errorf("%s is shown as taken, and no agent has had it", id)
		case s.done[id] > 1 && !s.may[id]:
			return fmt.Errorf("%s was done %d times", id, s.done[id])
		}
	}
	return nil
}

func TestShuffled(t *testing.T) {
	seeds, from := 6, int64(1)
	if v, _ := strconv.Atoi(os.Getenv("SHUFFLES")); v > 0 {
		seeds, from = v, time.Now().UnixNano()%1e9
	}
	if v, _ := strconv.Atoi(os.Getenv("SHUFFLE")); v > 0 {
		seeds, from = 1, int64(v)
	}
	for i := range seeds {
		seed := from + int64(i)
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			s := &shuffled{newsRig: newLimitRig(t), rnd: rand.New(rand.NewSource(seed)), said: map[string]string{}, back: map[string]bool{}, done: map[string]int{}, may: map[string]bool{}}
			limitTill(time.Now().Add(-time.Hour))
			fail := func(err error) {
				if err != nil {
					t.Fatalf("%v\n%s\n%s", err, strings.Join(s.log, "\n"), users(s.c))
				}
			}
			for range 60 {
				s.step()
				fail(s.check())
			}
			for range 200 { // all comes to its end
				s.listen()
				if s.turn {
					s.ends(turnDone)
				} else if len(s.inbox) > 0 {
					s.takes()
				} else if s.c.waitsNow() {
					s.limitBack()
					goOnAfterLimits()
				} else {
					break
				}
			}
			fail(s.check())
			for id := range s.said {
				if it := itemOf(s.c, "u-"+id); !s.back[id] && it.State == "queued" {
					fail(errors.New(id + " waits for ever"))
				}
			}
		})
	}
}

func (c *Chat) waitsNow() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.waitsForLimit() }
