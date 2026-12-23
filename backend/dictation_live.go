package main

import (
	"context"
	"log"
	"strings"
	"time"
)

// The live model's side of a dictation: the audio goes on as it comes, words come back as they're
// said and are never rewritten, which Whisper's rereadings did all the time. The model is GigaAM,
// in steno (dictation_steno.go); when it fails, the dictation goes on with Whisper, which has all of its
// audio. OpenAI's gpt-live-transcribe was here too until Dec 22 (docs/dictation.md).

const (
	liveFinalWait  = 8 * time.Second // from Stop to the final text; then Whisper
	liveMaxSession = 35 * time.Minute
)

// liveText is one dictation at the live model. Its fields are under the dictation's lock.
type liveText struct {
	text   string
	final  bool // Stop was pressed: everything there is has been received or is on its way
	done   bool // text is the final one
	cancel context.CancelFunc
}

// startLive runs a live model in the background. The audio that comes
// before it's ready waits in d.pcm.
func (d *dictation) startLive() {
	ctx, cancel := context.WithTimeout(context.Background(), liveMaxSession)
	l := &liveText{cancel: cancel}
	d.live, d.liveBy = l, "gigaam"
	go func() {
		defer cancel()
		run := d.runSteno
		if useGiga() {
			run = d.runGiga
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

// sendLive (Hegemon's own GigaAM only) passes the audio on, in order and without gaps, but for what the gate holds back, and
// commits it after Stop.
func (d *dictation) sendLive(l *liveText, push func(pcm []byte) error, commit func() error) error {
	const most = 2 * bytesPerSec // a message, when there's a backlog
	g := newVoiceGate()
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
		out := append([]byte(nil), g.pass(d.pcm[:d.have], last)...)
		d.mu.Unlock()
		for len(out) > 0 {
			n := min(most, len(out))
			if err := push(out[:n]); err != nil {
				return err
			}
			out = out[n:]
		}
		if last {
			return commit()
		}
	}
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
