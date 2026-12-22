package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// Dictation through OpenAI's gpt-live-transcribe: the audio goes on as it comes, words come back
// as they're said and are never rewritten, which Whisper's rereadings did all the time. Used when
// there's a key in ~/.openai_token and `"dictation": "openai"` in the config (until Dec 22 it was the
// default, now that's GigaAM, dictation_giga.go); $0.017 a minute. Whatever goes wrong (no network, no money on the key, a dropped connection), the
// dictation goes on with Whisper, which has all of its audio.
//
// Only the audio and liveTerms leave the Mac. The chat's own words (chatTerms) don't: the user
// said so.

const (
	liveModel      = "gpt-live-transcribe"
	liveDialWait   = 5 * time.Second
	liveFinalWait  = 8 * time.Second // from Stop to the final text; then Whisper
	liveWriteWait  = 5 * time.Second
	liveMaxSession = 35 * time.Minute
)

// The same for every chat: nothing here may come from one.
var liveTerms = []string{"Claude", "commit", "push", "make install", "Xcode", "SwiftUI"}

// The setting, the same for every chat too. On test clips it helped a
// little inside the text; the very last full stop is still often missing, and a second of silence
// sent after Stop didn't bring it either.
const livePrompt = "Надиктованное сообщение программиста. Каждое законченное предложение " +
	"заканчивается точкой или вопросительным знаком, в том числе последнее."

const openaiURL = "wss://api.openai.com/v1/realtime?intent=transcription"

var liveURL = openaiURL // tests put a fake one here

// liveText is one dictation's connection. Its fields are under the dictation's lock.
type liveText struct {
	text   string
	final  bool // Stop was pressed: everything there is has been received or is on its way
	done   bool // text is the final one
	cancel context.CancelFunc
}

func openaiKey() string {
	if conf().Dictation != "openai" && os.Getenv("TOWER_DICT_OPENAI") != "1" || liveURL == openaiURL && !mayPay() {
		return ""
	}
	b, _ := os.ReadFile(filepath.Join(homeDir, ".openai_token"))
	return strings.TrimSpace(string(b))
}

// mayPay: tests and scratch servers (TOWER_STATE) dictate with Whisper, for free, unless
// TOWER_DICT_OPENAI=1 says it's OpenAI that is being worked on (the user asked, Dec 22).
func mayPay() bool {
	return os.Getenv("TOWER_DICT_OPENAI") == "1" || !testing.Testing() && os.Getenv("TOWER_STATE") == ""
}

// startLive runs a live model in the background: OpenAI's with a key, else GigaAM. The audio that
// comes before it's ready waits in d.pcm.
func (d *dictation) startLive(key string) {
	ctx, cancel := context.WithTimeout(context.Background(), liveMaxSession)
	l := &liveText{cancel: cancel}
	d.live, d.liveBy = l, "gigaam"
	if key != "" {
		d.liveBy = "openai"
	}
	go func() {
		defer cancel()
		run := d.runGiga
		if key != "" {
			run = func(ctx context.Context, l *liveText) error { return d.runLive(ctx, l, key) }
		}
		if err := run(ctx, l); err != nil {
			d.liveFailed(l, err)
		}
	}()
	go func() { // a phone that went away
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				d.mu.Lock()
				gone := time.Since(d.lastUse) > dictationTTL
				d.mu.Unlock()
				if gone {
					cancel()
				}
			}
		}
	}()
}

// liveFailed hands the dictation to Whisper; what was shown stays until it has caught up.
func (d *dictation) liveFailed(l *liveText, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.live != l || l.done {
		return
	}
	d.live = nil
	d.settling = strings.TrimSpace(l.text)
	d.liveErr, d.liveHeard = err.Error(), d.settling
	l.cancel()
	d.idle.Broadcast()
	if !d.stopped {
		log.Printf("dictation: %s: %v; going on with Whisper", d.liveBy, err)
	}
}

func (d *dictation) runLive(ctx context.Context, l *liveText, key string) error {
	dctx, dcancel := context.WithTimeout(ctx, liveDialWait)
	c, resp, err := websocket.Dial(dctx, liveURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + key}},
	})
	dcancel()
	if err != nil {
		if resp != nil {
			return fmt.Errorf("connecting: %s", resp.Status)
		}
		return fmt.Errorf("connecting: %w", err)
	}
	defer c.CloseNow()
	c.SetReadLimit(4 << 20)
	send := func(v any) error {
		b, _ := json.Marshal(v)
		wctx, cancel := context.WithTimeout(ctx, liveWriteWait)
		defer cancel()
		return c.Write(wctx, websocket.MessageText, b)
	}
	langs := []string{"ru", "en"}
	if g := conf().WhisperLang; g != "" && g != "ru" && g != "auto" {
		langs = []string{g}
		if g != "en" {
			langs = append(langs, "en")
		}
	}
	if err := send(map[string]any{"type": "session.update", "session": map[string]any{
		"type": "transcription",
		"audio": map[string]any{"input": map[string]any{
			"format": map[string]any{"type": "audio/pcm", "rate": 24000},
			"transcription": map[string]any{
				"model": liveModel, "languages": langs, "keywords": liveTerms, "prompt": livePrompt,
			},
			"turn_detection": nil,
		}},
	}}); err != nil {
		return err
	}
	go func() {
		if err := d.sendLive(l, func(pcm []byte, last bool) (int, error) {
			// The resampler looks one sample ahead, so the last ones wait for more, or for Stop.
			out, used := to24k(pcm, last)
			if used == 0 {
				return 0, nil
			}
			return used, send(map[string]any{"type": "input_audio_buffer.append",
				"audio": base64.StdEncoding.EncodeToString(out)})
		}, func() error { return send(map[string]any{"type": "input_audio_buffer.commit"}) }); err != nil {
			d.liveFailed(l, err)
		}
	}()
	for {
		_, b, err := c.Read(ctx)
		if err != nil {
			return err
		}
		var e struct {
			Type       string `json:"type"`
			Delta      string `json:"delta"`
			Transcript string `json:"transcript"`
			Usage      struct {
				Seconds float64 `json:"seconds"`
			} `json:"usage"`
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(b, &e) != nil {
			continue
		}
		switch e.Type {
		case "conversation.item.input_audio_transcription.delta":
			d.mu.Lock()
			l.text += e.Delta
			d.mu.Unlock()
		case "conversation.item.input_audio_transcription.completed":
			d.mu.Lock()
			if d.live == l {
				if strings.TrimSpace(e.Transcript) != "" {
					l.text = e.Transcript
				}
				d.liveSec = e.Usage.Seconds
				l.done = true
				d.idle.Broadcast()
			}
			d.mu.Unlock()
			return nil
		case "error", "conversation.item.input_audio_transcription.failed":
			return errors.New(strings.TrimSpace(e.Error.Code + " " + e.Error.Message))
		}
	}
}

// sendLive passes the audio on, in order and without gaps, but for what the gate holds back, and
// commits it after Stop. push tells how many bytes it took: the rest comes again with more.
func (d *dictation) sendLive(l *liveText, push func(pcm []byte, last bool) (int, error), commit func() error) error {
	const most = 2 * bytesPerSec // a message, when there's a backlog
	g := newVoiceGate()
	var wait []byte // let through, not sent yet
	for {
		d.mu.Lock()
		for d.live == l && !(l.final && d.have == len(d.pcm)) && d.have-g.at < gateFrame {
			d.idle.Wait()
		}
		if d.live != l {
			d.mu.Unlock()
			return nil
		}
		last := l.final && d.have == len(d.pcm)
		wait = append(wait, g.pass(d.pcm[:d.have], last)...)
		d.mu.Unlock()
		for {
			n := min(most, len(wait))
			used, err := push(wait[:n], last && n == len(wait))
			if err != nil {
				return err
			}
			if used == 0 {
				break
			}
			wait = wait[used:]
			d.mu.Lock()
			d.liveSent += used
			d.mu.Unlock()
		}
		if last {
			return commit()
		}
	}
}

// to24k makes 24 kHz of 16 kHz PCM, three samples of every two, and tells how many bytes it
// used: the rest comes again with the next piece.
func to24k(in []byte, last bool) (out []byte, used int) {
	n := len(in) / 2
	at := func(i int) int {
		return int(int16(binary.LittleEndian.Uint16(in[2*min(i, n-1):])))
	}
	i := 0
	for ; i+2 < n || last && i < n; i += 2 {
		a, b, c := at(i), at(i+1), at(i+2)
		for _, v := range [3]int{a, (a + 2*b) / 3, (2*b + c) / 3} {
			out = binary.LittleEndian.AppendUint16(out, uint16(int16(v)))
		}
	}
	return out, min(2*i, len(in))
}

// received notes a piece that came (the lock is held): d.have is the audio without gaps.
func (d *dictation) received(from, to int) {
	if d.ahead == nil {
		d.ahead = map[int]int{}
	}
	d.ahead[from] = max(to, d.ahead[from])
	for moved := true; moved; {
		moved = false
		for f, t := range d.ahead {
			if f <= d.have {
				delete(d.ahead, f)
				if t > d.have {
					d.have, moved = t, true
				}
			}
		}
	}
	d.idle.Broadcast()
}
