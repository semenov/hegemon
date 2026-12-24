package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// Dictation through steno (~/Dev/steno, its docs/protocol.md), the user's own recognition service on
// this Mac: one GigaAM for all their apps, so Hegemon doesn't hold a second one (~2 GB; the user
// asked, Dec 23). It has the quiet gate and the English words too, so it gets all of the sound.
// steno keeps nothing; the archive is here (dictation_log.go). When it isn't running or fails, the
// dictation goes on with Whisper.

const (
	stenoPatience = 3 * time.Second // without steno, before Whisper: launchd starts it again in about one
	stenoTries    = 5               // connections of one dictation
	stenoPiece    = 64 << 10        // a message, when there's a backlog
	stenoAhead    = 700 << 10       // it wants less than 1 MB on the way, and says what came every 256 KB
)

var stenoURL = envOr("TOWER_STENO_URL", "ws://127.0.0.1:8190/v1/stream") // another one in tests

// stenoKey reads the key `steno app add hegemon` gave, kept beside the config; a scratch server
// uses the real one's.
func stenoKey() (string, error) {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(configPath()), "steno.key"))
	if errors.Is(err, os.ErrNotExist) {
		b, err = os.ReadFile(filepath.Join(homeDir, ".config", "hegemon", "steno.key"))
	}
	if err != nil {
		return "", fmt.Errorf("no key for steno: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

// canDictate says whether there's anything here to recognize speech with; without it the apps show no microphone.
// It's asked for at every change of the list, so it only looks for the files: a steno that's restarting is there all the same.
// A key alone may be left from a steno that was removed.
func canDictate() bool {
	if _, err := stenoKey(); err == nil {
		if _, err := os.Stat(filepath.Join(homeDir, ".local", "bin", "steno")); err == nil || os.Getenv("TOWER_STENO_URL") != "" {
			return true
		}
	}
	if _, err := os.Stat(whisperModel()); err != nil {
		return false
	}
	_, err := exec.LookPath("whisper-server")
	return err == nil
}

type stenoMsg struct {
	Session string  `json:"session"`
	Have    *int    `json:"have"`
	Text    *string `json:"text"` // all of it so far
	Final   bool    `json:"final"`
	Error   string  `json:"error"`
	Code    string  `json:"code"`
}

// stenoRefusal is an answer, unlike a lost connection.
type stenoRefusal struct{ why, code string }

func (e stenoRefusal) Error() string { return "steno: " + e.why + " (" + e.code + ")" }

// stenoTalk is a dictation's side of the conversation, over as many connections as it takes.
type stenoTalk struct {
	key     string
	session string    // "": a new one, which hears everything from the start
	again   bool      // it hears again what was shown already
	met     int       // connections steno answered on
	alone   time.Time // since when there's none
}

func (d *dictation) runSteno(ctx context.Context, l *liveText) error {
	key, err := stenoKey()
	if err != nil {
		return err
	}
	s := &stenoTalk{key: key, alone: time.Now()}
	for {
		err := d.talkToSteno(ctx, l, s)
		if err == nil || ctx.Err() != nil {
			return err
		}
		var no stenoRefusal
		if errors.As(err, &no) {
			if no.code != "gone" && no.code != "dropped" { // it was restarted, or is being
				return err
			}
			s.session, s.again = "", true
		}
		if s.met >= stenoTries || time.Since(s.alone) > stenoPatience {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// talkToSteno has one connection; nil: the final text came.
func (d *dictation) talkToSteno(ctx context.Context, l *liveText, s *stenoTalk) error {
	hctx, hdone := context.WithTimeout(ctx, 5*time.Second)
	defer hdone()
	c, resp, err := websocket.Dial(hctx, stenoURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + s.key}}})
	if err != nil {
		if resp != nil {
			return stenoRefusal{resp.Status, "http"}
		}
		return err
	}
	defer c.CloseNow()
	c.SetReadLimit(4 << 20) // a long dictation's whole text, every time
	say := func(v any) error {
		b, _ := json.Marshal(v)
		wctx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		return c.Write(wctx, websocket.MessageText, b)
	}
	hello := map[string]any{}
	if s.session != "" {
		hello["session"] = s.session
	} else if g := conf().DictationGate; g != 0 {
		hello["gate_db"] = g
	}
	if err := say(hello); err != nil {
		return err
	}
	m, err := readSteno(hctx, c)
	if err != nil {
		return err
	}
	if m.Session == "" || m.Have == nil {
		return stenoRefusal{"an answer that isn't its protocol", "protocol"}
	}
	s.session = m.Session
	s.met++
	defer func() { s.alone = time.Now() }()

	// Dropped by the phone, or given to Whisper: steno needn't go on. Reading isn't tied to ctx,
	// or the connection would close before this is said.
	defer context.AfterFunc(ctx, func() {
		say(map[string]bool{"drop": true})
		c.CloseNow()
	})()

	have, over := *m.Have, false // under d.mu
	defer func() {
		d.mu.Lock()
		over = true
		d.idle.Broadcast()
		d.mu.Unlock()
	}()
	go func() {
		defer c.CloseNow() // on an error; the reading below ends too
		sent := have
		for {
			d.mu.Lock()
			ended := func() bool { return l.final && d.have == len(d.pcm) && sent >= d.have }
			for d.live == l && !over && !ended() && (sent >= d.have || sent-have >= stenoAhead) {
				d.idle.Wait()
			}
			if d.live != l || over {
				d.mu.Unlock()
				<-ctx.Done() // the drop is said on this connection, or it's closed already
				return
			}
			if ended() {
				d.mu.Unlock()
				if say(map[string]bool{"end": true}) == nil {
					<-ctx.Done()
				}
				return
			}
			out := append([]byte(nil), d.pcm[sent:min(d.have, sent+stenoPiece)]...)
			d.mu.Unlock()
			wctx, done := context.WithTimeout(context.Background(), 5*time.Second)
			err := c.Write(wctx, websocket.MessageBinary, out)
			done()
			if err != nil {
				return
			}
			sent += len(out)
		}
	}()

	for {
		m, err := readSteno(context.Background(), c)
		if err != nil {
			return err
		}
		d.mu.Lock()
		if m.Have != nil {
			have = *m.Have
		}
		if m.Text != nil && d.live == l {
			// What was shown stays until a new session has caught up with it.
			if m.Final || !s.again || len(*m.Text) >= len(l.text) {
				l.text, s.again = *m.Text, false
			}
			l.done = m.Final
		}
		d.idle.Broadcast()
		d.mu.Unlock()
		if m.Final {
			return nil
		}
	}
}

func readSteno(ctx context.Context, c *websocket.Conn) (m stenoMsg, err error) {
	_, b, err := c.Read(ctx)
	if err != nil {
		return m, err
	}
	if err = json.Unmarshal(b, &m); err == nil && m.Error != "" {
		err = stenoRefusal{m.Error, m.Code}
	}
	return m, err
}
