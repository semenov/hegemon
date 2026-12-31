package main

import (
	"bufio"
	"cmp"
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
//	GET    /api/hearing          → {models: [{id, name, about, languages, state, size, done?, why?}]}
//	POST   /api/hearing          {model}: load it
//	DELETE /api/hearing          {model}: remove it, or stop loading
//	POST   /api/hearing/:id      {model, language?, offset, audio(b64), final?} → {text, have, final}
//	DELETE /api/hearing/:id
//
// The id is the device's own. `have` is how much of the sound is here: the next piece begins there, whatever was lost on the way.

const (
	hearSlow    = 0.625            // of a step's own time, 400 ms for 640: with less to spare it would fall behind as soon as anything else runs
	hearAside   = 30 * time.Second // a model nobody has used for so long makes room for another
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
	pace float64 // how long a second of sound takes it
	used time.Time
}

type hearAnswer struct {
	ID     string  `json:"id"`
	Text   string  `json:"text"`
	Error  string  `json:"error"`
	Ready  bool    `json:"ready"`
	StepMS float64 `json:"step_ms"`
	Sound  float64 `json:"sound_ms"`
}

var (
	hearMu  sync.Mutex
	hearNow = map[string]*hearProc{} // by the model's id
)

// cannot says why this computer will never do it, "" if it may.
func (m *hearModel) cannot() string {
	if len(hearProgFiles[hearSystem()]) == 0 {
		return "Speech recognition isn't made for this computer's processor"
	}
	if total, _, _, _, err := memoryNow(); err == nil && total < m.least {
		return fmt.Sprintf("This computer has too little memory for this speech model: %.1f GB, it takes %d", float64(total)/(1<<30), (m.least+1<<30-1)>>30)
	}
	return ""
}

// ensureHear gives the program that runs with this model, or starts one.
func ensureHear(m *hearModel) (*hearProc, error) {
	hearMu.Lock()
	defer hearMu.Unlock()
	if p := hearNow[m.id]; p != nil && !p.gone() {
		return p, nil
	}
	delete(hearNow, m.id)
	for id, p := range hearNow {
		if p.endUnused(hearAside) {
			delete(hearNow, id)
		}
	}
	if _, free, _, pressed, err := memoryNow(); err == nil && (free < m.room || pressed) {
		return nil, fmt.Errorf("The computer has too little free memory to recognize speech now: %d MB, it takes %d", free>>20, m.room>>20)
	}
	lib := "libonnxruntime.so"
	if runtime.GOOS == "darwin" {
		lib = "libonnxruntime.dylib"
	}
	dir := hearProg + "/" + hearSystem() + "/"
	cmd := exec.Command(hearPath(dir+"hear"), filepath.Dir(hearPath(m.files[0].path)), hearPath(dir+lib), strconv.Itoa(min(3, max(1, runtime.NumCPU()/2))))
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
	p.pace = a.StepMS / cmp.Or(a.Sound, 640)
	log.Printf("hearing: %s started in %.1f s, %.0f ms a step", m.id, time.Since(start).Seconds(), a.StepMS)
	if p.pace > hearSlow {
		p.end()
		return nil, fmt.Errorf("This computer is too slow to recognize speech as you speak: %.1f s for a second of it", p.pace)
	}
	hearNow[m.id] = p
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
func (p *hearProc) hear(id, lang string, pcm []byte, first, last bool) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.dead {
		return "", errors.New("it has ended")
	}
	p.used = time.Now()
	late := time.AfterFunc(time.Duration(len(pcm)/bytesPerSec)*time.Second+30*time.Second, func() { p.cmd.Process.Kill() })
	defer late.Stop()
	head, _ := json.Marshal(map[string]any{"id": id, "bytes": len(pcm), "first": first, "last": last, "lang": lang})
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
		if p.endUnused(hearIdle) {
			return
		}
	}
}

// endUnused ends it if nobody has given it anything for so long, and says whether it's over.
func (p *hearProc) endUnused(d time.Duration) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.dead && time.Since(p.used) > d {
		p.end()
	}
	return p.dead
}

// stopHear ends the program of one model.
func stopHear(why, id string) {
	hearMu.Lock()
	defer hearMu.Unlock()
	if p := hearNow[id]; p != nil {
		p.mu.Lock()
		p.end()
		p.mu.Unlock()
		delete(hearNow, id)
		log.Printf("hearing: stopped, %s", why)
	}
}

// ---- dictations ----

type heard struct {
	mu    sync.Mutex
	id    string
	model *hearModel
	lang  string
	pcm   []byte // all of it: a program that failed has to hear it again
	gate  *voiceGate
	proc  *hearProc // which has heard what's before
	text  string
	final bool
	had   int // how long the sound was, known also when it's forgotten

	used time.Time // under heardMu
}

var (
	heardMu    sync.Mutex
	heardNow   = map[string]*heard{}
	heardSwept bool // sweepWhileHeard is at it
	heardLook  = 30 * time.Second
)

// sweepWhileHeard looks after the dictations by itself: the program may have ended before them, or never started for want of memory.
func sweepWhileHeard() {
	for {
		time.Sleep(heardLook)
		sweepHeard()
		heardMu.Lock()
		if len(heardNow) == 0 {
			heardSwept = false
			heardMu.Unlock()
			return
		}
		heardMu.Unlock()
	}
}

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

type hearState struct {
	State string `json:"state"`
	Size  int64  `json:"size"`
	Done  int64  `json:"done,omitempty"`
	Why   string `json:"why,omitempty"`
}

func (m *hearModel) state() hearState {
	r := hearState{State: "absent", Size: m.size()}
	hearLoadMu.Lock()
	if l := hearLoads[m.id]; l != nil {
		r.State, r.Done, r.Why = l.state, l.done, l.why
	}
	hearLoadMu.Unlock()
	if r.State != "loading" {
		r.Done = 0
	}
	if r.State != "absent" {
		return r
	}
	if m.here() {
		r.State = "ready"
	} else if r.Why = m.cannot(); r.Why != "" {
		r.State = "cannot"
	}
	return r
}

type wireHearModel struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	About     string   `json:"about"`
	AboutRU   string   `json:"about_ru"`
	Languages []string `json:"languages"`
	Several   bool     `json:"several,omitempty"`
	hearState
}

// hearingState: beside the models, the first one's state as it was told before there was a choice.
func hearingState() (int, any) {
	all := []wireHearModel{}
	for _, m := range hearModels {
		all = append(all, wireHearModel{m.id, m.name, m.about, m.aboutRU, m.languages, m.several, m.state()})
	}
	return 200, struct {
		hearState
		Computer string          `json:"computer"`
		Models   []wireHearModel `json:"models"`
	}{all[0].hearState, conf().MacName, all}
}

func hearPiece(id string, body json.RawMessage) (int, any) {
	var args struct {
		Model    string `json:"model"`
		Language string `json:"language"`
		Offset   int    `json:"offset"`
		Audio    string `json:"audio"`
		Final    bool   `json:"final"`
	}
	if err := json.Unmarshal(body, &args); err != nil || len(id) > 64 {
		return 400, errBody("bad request")
	}
	audio, err := base64.StdEncoding.DecodeString(args.Audio)
	if err != nil || len(audio)%2 != 0 || args.Offset < 0 || args.Offset%2 != 0 {
		return 400, errBody("bad audio")
	}
	if args.Offset+len(audio) > hearMost { // the iPhone begins the next part long before
		return 413, coded(whyTooBig, errBody("The computer takes a dictation of an hour at most. Stop, and begin another one"))
	}
	m := hearModelOf(args.Model)
	if m == nil {
		return badModel()
	}
	if !m.here() {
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
		h = &heard{id: id, model: m, lang: m.language(args.Language), gate: newVoiceGate()}
		heardNow[id] = h
		if !heardSwept {
			heardSwept = true
			go sweepWhileHeard()
		}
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
		p, err := ensureHear(h.model)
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
			text, err = p.hear(h.id, h.lang, out, first, false)
		}
		if err == nil && last {
			text, err = p.hear(h.id, h.lang, h.gate.pass(h.pcm, true), false, true)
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
