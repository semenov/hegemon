package main

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Dictation with Sber's GigaAM v4 on this Mac (the user asked, Dec 22, after comparing it with
// ElevenLabs and OpenAI on their own recordings): free, the voice stays here, words come ~0.5 s
// after they're said (OpenAI ~1.0) and are never rewritten. It writes some English in Russian
// letters: fixTerms. The model is in PyTorch, so a Python process holds it (dictation_giga.py),
// installed by tools/giga-setup.sh into gigaam/ in the state folder. If it fails, Whisper goes on.
//
// Since Dec 23 steno does this (dictation_steno.go). This one stays as the way back, with
// "dictation": "gigaam" in the config, until the user says steno works well; then it goes, with
// dictation_gate.go and sendLive.

//go:embed dictation_giga.py
var gigaScript string

const (
	gigaModel = "GigaAM-v4-rnnt"
	gigaIdle  = 3 * time.Hour // it takes ~2 GB, and 4 s to start
)

// gigaDir is this server's own: the script and the log. The model may be another one's (installed).
func gigaDir() string    { return filepath.Join(stateDir, "gigaam") }
func gigaPython() string { return installed("gigaam", "venv", "bin", "python") }

type gigaMsg struct {
	Ready bool   `json:"ready"`
	ID    string `json:"id"`
	Text  string `json:"text"`
	Done  bool   `json:"done"`
	Error string `json:"error"`
}

type gigaProc struct {
	cmd  *exec.Cmd
	dead chan struct{}

	wmu sync.Mutex // one line at a time
	in  io.WriteCloser

	mu   sync.Mutex
	subs map[string]chan gigaMsg
	used time.Time
}

var (
	gigaMu  sync.Mutex
	gigaNow *gigaProc
)

// useGiga: the config asks for Hegemon's own GigaAM, and it's installed.
func useGiga() bool {
	if conf().Dictation != "gigaam" {
		return false
	}
	_, err := os.Stat(gigaPython())
	return err == nil
}

// ensureGiga gives the running process or starts one. What's written to it before the model is
// loaded waits in the pipe and in sendLive.
func ensureGiga() (*gigaProc, error) {
	gigaMu.Lock()
	defer gigaMu.Unlock()
	if p := gigaNow; p != nil {
		select {
		case <-p.dead:
		default:
			return p, nil
		}
	}
	if err := os.MkdirAll(gigaDir(), 0o700); err != nil {
		return nil, err
	}
	script := filepath.Join(gigaDir(), "serve.py")
	if err := os.WriteFile(script, []byte(gigaScript), 0o600); err != nil {
		return nil, err
	}
	cmd := exec.Command(gigaPython(), "-I", "-u", script, installed("gigaam", "models"))
	cmd.Dir = gigaDir()
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	errs, err := os.Create(filepath.Join(gigaDir(), "serve.log"))
	if err != nil {
		return nil, err
	}
	defer errs.Close()
	cmd.Stderr = errs
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &gigaProc{cmd: cmd, in: in, dead: make(chan struct{}), subs: map[string]chan gigaMsg{}, used: time.Now()}
	gigaNow = p
	go p.read(out)
	go p.stopWhenIdle()
	return p, nil
}

func (p *gigaProc) read(out io.Reader) {
	t0 := time.Now()
	sc := bufio.NewScanner(out)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var m gigaMsg
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		if m.Ready {
			log.Printf("dictation: GigaAM started in %.1f s (pid %d)", time.Since(t0).Seconds(), p.cmd.Process.Pid)
		}
		p.mu.Lock()
		p.used = time.Now()
		ch := p.subs[m.ID]
		p.mu.Unlock()
		if ch != nil {
			select {
			case ch <- m:
			default: // nobody reads it: its dictation is over
			}
		}
	}
	err := p.cmd.Wait()
	close(p.dead)
	log.Printf("dictation: GigaAM ended (%v)", err)
}

func (p *gigaProc) stopWhenIdle() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-p.dead:
			return
		case <-t.C:
		}
		gigaMu.Lock()
		p.mu.Lock()
		idle := len(p.subs) == 0 && time.Since(p.used) > gigaIdle
		p.mu.Unlock()
		if idle && gigaNow == p {
			gigaNow = nil
		}
		gigaMu.Unlock()
		if idle {
			p.in.Close() // it ends by itself
			return
		}
	}
}

func (p *gigaProc) send(v map[string]any) error {
	b, _ := json.Marshal(v)
	p.wmu.Lock()
	defer p.wmu.Unlock()
	_, err := p.in.Write(append(b, '\n'))
	return err
}

func (d *dictation) runGiga(ctx context.Context, l *liveText) error {
	p, err := ensureGiga()
	if err != nil {
		return err
	}
	ch := make(chan gigaMsg, 4096)
	p.mu.Lock()
	p.subs[d.id], p.used = ch, time.Now()
	p.mu.Unlock()
	done := false
	defer func() {
		p.mu.Lock()
		delete(p.subs, d.id)
		p.mu.Unlock()
		if !done {
			go p.send(map[string]any{"id": d.id, "drop": true})
		}
	}()
	go func() {
		err := d.sendLive(l, func(pcm []byte) error {
			return p.send(map[string]any{"id": d.id, "audio": base64.StdEncoding.EncodeToString(pcm)})
		}, func() error { return p.send(map[string]any{"id": d.id, "end": true}) })
		if err != nil {
			d.liveFailed(l, err)
		}
	}()
	heard := ""
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.dead:
			return errors.New("the process ended, see " + filepath.Join(gigaDir(), "serve.log"))
		case m := <-ch:
			if m.Error != "" {
				return errors.New(m.Error)
			}
			heard += m.Text
			d.mu.Lock()
			if d.live == l {
				l.text = fixTerms(heard)
				l.done = m.Done
				d.idle.Broadcast()
			}
			d.mu.Unlock()
			if m.Done {
				done = true
				return nil
			}
		}
	}
}

// Words GigaAM writes in Russian letters, as it was seen to or surely would. Whole words only, in
// any case; an ending after one goes ("в риал-тайме"). Only what can't be a Russian word.
var gigaTerms = func() (out []struct {
	re *regexp.Regexp
	to string
}) {
	const end = `(?:а|у|е|ом|ы|и|ов)?`
	for _, t := range [][2]string{
		{`(?:оп[еэ]н|оп)[ -]?(?:а+[ийя]+|эй[ -]?ай)`, "OpenAI"},
		{`(?:лайф|лайв)[ -]тран[сз]крайб`, "Live Transcribe"},
		{`тран[сз]крайб`, "Transcribe"},
		{`р[иеэ]+[ая]?л[ -]?тайм` + end, "real-time"},
		{`(?:транслейт|танслейт)` + end, "Translate"},
		{`(?:ворк|уорк)[ -]?фло[уу]?`, "workflow"},
		{`клод[ -]код` + end, "Claude Code"},
		{`клод` + end, "Claude"},
		{`виспер` + end, "Whisper"},
		{`(?:гит|гид)[ -]?хаб` + end, "GitHub"},
		{`(?:икс|экс)[ -]?код` + end, "Xcode"},
		{`свифт[ -]?(?:ю[ -]?ай|юи)`, "SwiftUI"},
		{`мейк инстал+`, "make install"},
		{`мд`, "MD"},
	} {
		out = append(out, struct {
			re *regexp.Regexp
			to string
		}{regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}])` + t[0] + `($|[^\p{L}\p{N}])`), t[1]})
	}
	return
}()

func fixTerms(s string) string {
	for _, t := range gigaTerms {
		for range 2 { // two in a row share the space between them
			s = t.re.ReplaceAllString(s, "${1}"+t.to+"${2}")
		}
	}
	return strings.TrimSpace(s)
}
