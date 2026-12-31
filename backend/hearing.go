package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// Dictation on the computer, for a device that doesn't manage the model itself or whose owner chose so (docs/dictation.md, On the computer).
// The device keeps all of its sound until it has the final text, and sends what isn't here yet; the model runs in a program of its own, `hear`
// (voice/), which is started when somebody dictates. The sound is in memory only, while the dictation goes on: nothing is written down, and the
// log says how long it was, never what was said.
//
//	GET    /api/hearing          → {state, size, done?, why?}
//	POST   /api/hearing          load the model
//	DELETE /api/hearing          remove it, or stop loading
//	POST   /api/hearing/:id      {offset, audio(b64), final?} → {text, have, final}
//	DELETE /api/hearing/:id
//
// The id is the device's own. `have` is how much of the sound is here: the next piece begins there, whatever was lost on the way.

const (
	hearRoom    = 700 << 20        // it takes 0.5 GB
	hearLeast   = 1800 << 20       // a computer of 2 GB says a little less
	hearSlow    = 400.0            // ms for a step of 640: with less to spare it would fall behind as soon as anything else runs
	hearIdle    = 10 * time.Minute // then its memory is given back; it starts in a second
	hearTTL     = 5 * time.Minute  // a dictation whose device went away
	hearDoneTTL = time.Minute      // the final text stays, for an answer lost on the way
	hearMost    = 60 * 60 * bytesPerSec
	hearAtOnce  = 8
)

// ---- the program ----

type hearProc struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	mu   sync.Mutex // an order and its answer
	dead bool
	step float64
	used time.Time
}

type hearAnswer struct {
	ID     string  `json:"id"`
	Text   string  `json:"text"`
	Error  string  `json:"error"`
	Ready  bool    `json:"ready"`
	StepMS float64 `json:"step_ms"`
}

var (
	hearMu  sync.Mutex
	hearNow *hearProc
)

// hearCannot says why this computer will never do it, "" if it may.
func hearCannot() string {
	if len(hearProgFiles[hearSystem()]) == 0 {
		return "Speech recognition isn't made for this computer's processor"
	}
	if total, _, _, _, err := memoryNow(); err == nil && total < hearLeast {
		return fmt.Sprintf("This computer has too little memory to recognize speech: %.1f GB, it takes 2", float64(total)/(1<<30))
	}
	return ""
}

// ensureHear gives the running program or starts one.
func ensureHear() (*hearProc, error) {
	hearMu.Lock()
	defer hearMu.Unlock()
	if p := hearNow; p != nil && !p.gone() {
		return p, nil
	}
	hearNow = nil
	if _, free, _, pressed, err := memoryNow(); err == nil && (free < hearRoom || pressed) {
		return nil, fmt.Errorf("The computer has too little free memory to recognize speech now: %d MB, it takes %d", free>>20, hearRoom>>20)
	}
	lib := "libonnxruntime.so"
	if runtime.GOOS == "darwin" {
		lib = "libonnxruntime.dylib"
	}
	dir := hearProg + "/" + hearSystem() + "/"
	cmd := exec.Command(hearPath(dir+"hear"), filepath.Dir(hearPath(hearModel+"/tokens.e2e.txt")), hearPath(dir+lib), strconv.Itoa(min(3, max(1, runtime.NumCPU()/2))))
	cmd.Dir, cmd.Env = "/", []string{"PATH=/usr/bin:/bin"}
	var said tailBuffer
	cmd.Stderr = &said
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &hearProc{cmd: cmd, in: in, out: bufio.NewReaderSize(out, 1<<16), used: time.Now()}
	late := time.AfterFunc(time.Minute, func() { cmd.Process.Kill() })
	a, err := p.read()
	late.Stop()
	if err != nil || !a.Ready {
		p.end()
		log.Printf("hearing: it didn't start: %v; %s", err, said.String())
		return nil, errors.New("Speech recognition didn't start on the computer")
	}
	p.step = a.StepMS
	log.Printf("hearing: started in %.1f s, %.0f ms a step", time.Since(start).Seconds(), p.step)
	if p.step > hearSlow {
		p.end()
		return nil, fmt.Errorf("This computer is too slow to recognize speech as you speak: %.1f s for a second of it", p.step/640)
	}
	hearNow = p
	go p.stopWhenIdle()
	return p, nil
}

func (p *hearProc) read() (a hearAnswer, err error) {
	line, err := p.out.ReadBytes('\n')
	if err != nil {
		return a, err
	}
	return a, json.Unmarshal(line, &a)
}

func (p *hearProc) gone() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.dead
}

// end, with p.mu held or before anybody else has it: closing its input ends it.
func (p *hearProc) end() {
	if p.dead {
		return
	}
	p.dead = true
	p.in.Close()
	go func() {
		kill := time.AfterFunc(5*time.Second, func() { p.cmd.Process.Kill() })
		p.cmd.Wait()
		kill.Stop()
	}()
}

// hear gives it a piece and waits for the text. A failure of the program itself, unlike a word from it, ends it.
func (p *hearProc) hear(id string, pcm []byte, first, last bool) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.dead {
		return "", errors.New("it has ended")
	}
	p.used = time.Now()
	late := time.AfterFunc(time.Duration(len(pcm)/bytesPerSec)*time.Second+30*time.Second, func() { p.cmd.Process.Kill() })
	defer late.Stop()
	head, _ := json.Marshal(map[string]any{"id": id, "bytes": len(pcm), "first": first, "last": last})
	_, err := p.in.Write(append(append(head, '\n'), pcm...))
	var a hearAnswer
	if err == nil {
		a, err = p.read()
	}
	if err == nil && a.Error != "" {
		err = errors.New(a.Error)
	}
	if err != nil {
		p.end()
		return "", err
	}
	return a.Text, nil
}

func (p *hearProc) drop(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.dead {
		b, _ := json.Marshal(map[string]any{"id": id, "drop": true})
		p.in.Write(append(b, '\n'))
	}
}

func (p *hearProc) stopWhenIdle() {
	for range time.Tick(30 * time.Second) {
		p.mu.Lock()
		over := p.dead
		if !over && time.Since(p.used) > hearIdle {
			p.end()
			over = true
		}
		p.mu.Unlock()
		sweepHeard()
		if over {
			return
		}
	}
}

func stopHear(why string) {
	hearMu.Lock()
	defer hearMu.Unlock()
	if p := hearNow; p != nil {
		p.mu.Lock()
		p.end()
		p.mu.Unlock()
		hearNow = nil
		log.Printf("hearing: stopped, %s", why)
	}
}

// ---- dictations ----

type heard struct {
	mu    sync.Mutex
	id    string
	pcm   []byte // all of it: a program that failed has to hear it again
	gate  *voiceGate
	proc  *hearProc // which has heard what's before
	text  string
	final bool
	had   int // how long the sound was, known also when it's forgotten

	used time.Time // under heardMu
}

var (
	heardMu  sync.Mutex
	heardNow = map[string]*heard{}
)

// sweepHeard forgets those whose device went away, and the finished.
func sweepHeard() {
	heardMu.Lock()
	defer heardMu.Unlock()
	for id, h := range heardNow {
		if age := time.Since(h.used); age > hearTTL || age > hearDoneTTL && h.over() {
			delete(heardNow, id)
			if h.mu.TryLock() {
				h.forget()
				h.mu.Unlock()
			}
		}
	}
}

func (h *heard) over() bool {
	if !h.mu.TryLock() {
		return false
	}
	defer h.mu.Unlock()
	return h.final
}

// forget lets the sound go (the lock is held).
func (h *heard) forget() {
	h.pcm, h.gate = nil, nil
	if h.proc != nil && !h.final {
		go h.proc.drop(h.id)
	}
	h.proc = nil
}

func hearingState() (int, any) {
	r := map[string]any{"size": hearSize(hearFiles()), "computer": conf().MacName}
	hearLoad.Lock()
	state, why, done := hearLoad.state, hearLoad.why, hearLoad.done
	hearLoad.Unlock()
	switch {
	case state != "":
		r["state"] = state
		if state == "loading" {
			r["done"] = done
		}
	case hearHere():
		r["state"] = "ready"
	default:
		r["state"] = "absent"
		if why = hearCannot(); why != "" {
			r["state"] = "cannot"
		}
	}
	if why != "" {
		r["why"] = why
	}
	return 200, r
}

func hearPiece(id string, body json.RawMessage) (int, any) {
	var args struct {
		Offset int    `json:"offset"`
		Audio  string `json:"audio"`
		Final  bool   `json:"final"`
	}
	if err := json.Unmarshal(body, &args); err != nil || len(id) > 64 {
		return 400, errBody("bad request")
	}
	audio, err := base64.StdEncoding.DecodeString(args.Audio)
	if err != nil || len(audio)%2 != 0 || args.Offset < 0 || args.Offset%2 != 0 || args.Offset+len(audio) > hearMost {
		return 400, errBody("bad audio")
	}
	if !hearHere() {
		return 409, coded(whyNoModel, errBody("The speech model isn't on the computer"))
	}
	heardMu.Lock()
	h, going := heardNow[id], 0
	for _, o := range heardNow {
		if !o.over() {
			going++
		}
	}
	if h == nil {
		switch {
		case args.Offset > 0: // this server was started anew: the device begins again from the start
			heardMu.Unlock()
			return 404, errBody("This dictation has ended")
		case going >= hearAtOnce:
			heardMu.Unlock()
			return 409, errBody("Too many dictations at once on this computer")
		}
		h = &heard{id: id, gate: newVoiceGate()}
		heardNow[id] = h
	}
	h.used = time.Now()
	heardMu.Unlock()

	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.final {
		if h.gate == nil {
			return 404, errBody("This dictation has ended")
		}
		if args.Offset <= len(h.pcm) && args.Offset+len(audio) > len(h.pcm) {
			h.pcm = append(h.pcm, audio[len(h.pcm)-args.Offset:]...)
		}
		last := args.Final && args.Offset+len(audio) == len(h.pcm)
		if err := h.listen(last); err != nil {
			log.Printf("hearing: %v", err)
			return 503, errBody(err.Error())
		}
		if last {
			log.Printf("hearing: %.1f s of speech, %d letters", float64(len(h.pcm))/bytesPerSec, len([]rune(h.text)))
			h.had, h.final = len(h.pcm), true
			h.forget()
		} else {
			h.had = len(h.pcm)
		}
	}
	return 200, map[string]any{"text": h.text, "have": h.had, "final": h.final}
}

// listen gives the program what it hasn't heard (the lock is held). One that failed is started anew, once, and hears everything again.
func (h *heard) listen(last bool) error {
	for again := false; ; again = true {
		p, err := ensureHear()
		if err != nil {
			return err
		}
		first := h.proc != p
		if first {
			h.proc, h.gate = p, newVoiceGate()
		}
		// The end apart, as on the device: a pause inside a long last piece keeps its silence.
		text, err := h.text, error(nil)
		if out := h.gate.pass(h.pcm, false); len(out) > 0 || first {
			text, err = p.hear(h.id, out, first, false)
		}
		if err == nil && last {
			text, err = p.hear(h.id, h.gate.pass(h.pcm, true), false, true)
		}
		if err == nil {
			if last || len(text) >= len(h.text) { // heard again it's shorter until it has caught up
				h.text = text
			}
			return nil
		}
		h.proc = nil
		log.Printf("hearing: it failed: %v", err)
		if again {
			return errors.New("Speech recognition failed on the computer")
		}
	}
}

func dropHeard(id string) (int, any) {
	heardMu.Lock()
	h := heardNow[id]
	delete(heardNow, id)
	heardMu.Unlock()
	if h != nil {
		h.mu.Lock()
		h.forget()
		h.mu.Unlock()
	}
	return 200, map[string]bool{"ok": true}
}

// hearing: somebody dictates to this computer now.
func hearing() bool {
	heardMu.Lock()
	defer heardMu.Unlock()
	for _, h := range heardNow {
		if time.Since(h.used) < 30*time.Second && !h.over() {
			return true
		}
	}
	return false
}
