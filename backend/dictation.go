package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Dictation: the phone streams the microphone (16 kHz mono 16-bit PCM) in half-second pieces.
// They go on to a live model, GigaAM in steno, a service on this Mac (dictation_live.go,
// dictation_steno.go). When it isn't there or fails, the Mac transcribes what it has so far with whisper.cpp (large-v3-turbo, as in
// ~/Dev/voice-assistant) and answers each piece with the text so far, so the text appears while
// you speak. Long dictation is cut at pauses into committed parts, so each pass only re-reads
// the last few seconds. Whisper gets a hint with the chat's terms (file names, identifiers), so
// "make install" doesn't come out as "Make Install".
//
//	POST   /api/dictation            {chat?}                       → {id}
//	POST   /api/dictation/:id        {offset, audio(b64), final?}  → {text, final}
//	DELETE /api/dictation/:id

const (
	sampleRate   = 16000
	bytesPerSec  = sampleRate * 2
	commitAfter  = 20 * bytesPerSec // a tail longer than this is cut at a pause
	commitMin    = 10 * bytesPerSec
	whisperIdle  = 15 * time.Minute
	dictationTTL = 2 * time.Minute // a dictation nobody finished
)

type dictation struct {
	mu        sync.Mutex
	id        string
	pcm       []byte
	committed string // text of pcm[:commitAt]
	commitAt  int
	tail      string // text of pcm[commitAt:doneAt]
	doneAt    int
	settling  string // the text shown before a part was committed, until its tail is read again
	running   bool
	idle      *sync.Cond // signalled when a pass ends
	terms     string
	lastUse   time.Time
	live      *liveText   // the live model; nil: Whisper
	liveBy    string      // "gigaam"; stays when it failed
	have      int         // pcm[:have] has come, without gaps
	ahead     map[int]int // pieces past a gap, from → to
	stopped   bool        // dropped by the phone

	// For dictation_log.go.
	project   string
	liveErr   string
	liveHeard string
}

var (
	dictMu      sync.Mutex
	dictations  = map[string]*dictation{}
	whisperMu   sync.Mutex
	whisperProc *exec.Cmd
	whisperUsed time.Time
)

func whisperModel() string {
	if m := conf().WhisperModel; m != "" {
		return expandHome(m)
	}
	return installed("models", "ggml-large-v3-turbo-q5_0.bin")
}

// installed finds a model's file in the state folder, or else in the real server's: tests and
// scratch servers (TOWER_STATE) use the same models without linking them.
func installed(path ...string) string {
	p := filepath.Join(append([]string{stateDir}, path...)...)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return filepath.Join(append([]string{homeDir, "Library", "Application Support", "hegemon"}, path...)...)
}

func whisperURL() string { return fmt.Sprintf("http://127.0.0.1:%d", whisperPort()) }

func whisperPort() int {
	if p := conf().WhisperPort; p != 0 {
		return p
	}
	return 8188
}

func whisperUp() bool {
	c := http.Client{Timeout: 500 * time.Millisecond}
	resp, err := c.Get(whisperURL())
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 500
}

// ensureWhisper starts whisper-server (ours, or reuses one on the port) and waits for it.
func ensureWhisper() error {
	whisperMu.Lock()
	defer whisperMu.Unlock()
	whisperUsed = time.Now()
	if whisperUp() {
		return nil
	}
	if whisperProc == nil {
		if _, err := os.Stat(whisperModel()); err != nil {
			return fmt.Errorf("no Whisper model at %s", whisperModel())
		}
		bin, err := exec.LookPath("whisper-server")
		if err != nil {
			return errors.New("whisper-server isn't installed (brew install whisper-cpp)")
		}
		lang := conf().WhisperLang
		if lang == "" {
			lang = "ru"
		}
		cmd := exec.Command(bin, "-m", whisperModel(), "-l", lang, "-t", "8", "--host", "127.0.0.1",
			"--port", fmt.Sprint(whisperPort()), "-nt")
		cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
		if err := cmd.Start(); err != nil {
			return err
		}
		whisperProc = cmd
		log.Printf("dictation: whisper-server started (pid %d)", cmd.Process.Pid)
		go func() {
			cmd.Wait()
			whisperMu.Lock()
			if whisperProc == cmd {
				whisperProc = nil
			}
			whisperMu.Unlock()
		}()
		go stopWhisperWhenIdle(cmd)
	}
	for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if whisperUp() {
			return nil
		}
	}
	return errors.New("whisper-server didn't start")
}

// stopWhisperWhenIdle frees its memory (~1 GB) when nobody dictated for a while.
func stopWhisperWhenIdle(cmd *exec.Cmd) {
	for range time.Tick(time.Minute) {
		whisperMu.Lock()
		if whisperProc != cmd {
			whisperMu.Unlock()
			return
		}
		if time.Since(whisperUsed) > whisperIdle {
			cmd.Process.Kill()
			whisperProc = nil
			whisperMu.Unlock()
			log.Printf("dictation: whisper-server stopped (idle)")
			return
		}
		whisperMu.Unlock()
	}
}

// Whisper produces these on silence and noise; they count as nothing.
var whisperJunk = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^субтитры`),
	regexp.MustCompile(`(?i)продолжение следует`),
	regexp.MustCompile(`(?i)^спасибо за просмотр`),
	regexp.MustCompile(`(?i)dimatorzok`),
	regexp.MustCompile(`(?i)редактор субтитров`),
	regexp.MustCompile(`^[\s.\-–—…]*$`),
}

func transcribe(pcm []byte, prompt string) (string, error) {
	if len(pcm) < bytesPerSec*3/10 {
		return "", nil
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "audio.wav")
	fw.Write(wavHeader(len(pcm)))
	fw.Write(pcm)
	mw.WriteField("temperature", "0")
	mw.WriteField("response_format", "json")
	if prompt != "" {
		mw.WriteField("prompt", prompt)
	}
	mw.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", whisperURL()+"/inference", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return "", fmt.Errorf("whisper %d: %s", resp.StatusCode, b)
	}
	var r struct {
		Text string `json:"text"`
	}
	json.NewDecoder(resp.Body).Decode(&r)
	t := strings.Join(strings.Fields(r.Text), " ")
	for _, re := range whisperJunk {
		if re.MatchString(t) {
			return "", nil
		}
	}
	return t, nil
}

func wavHeader(n int) []byte {
	h := make([]byte, 44)
	copy(h[0:], "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+n))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], sampleRate)
	binary.LittleEndian.PutUint32(h[28:], bytesPerSec)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(n))
	return h
}

// ---- the chat's words, as a hint ----

var (
	termCode  = regexp.MustCompile("`([^`\n]{2,40})`")
	termPath  = regexp.MustCompile(`[\w./-]*?([\w-]+\.[a-z]{1,5})\b`)
	termCamel = regexp.MustCompile(`\b[A-Za-z]*[a-z][A-Z][A-Za-z0-9]*\b`)
	termJunk  = regexp.MustCompile(`^[0-9a-f]{6,}$|^[\d.,:%]+$`) // commit hashes, numbers
)

// Words that come up when talking to Claude Code, after the chat's own.
const baseTerms = "Claude, commit, push, make install, Xcode, SwiftUI, Go"

// chatTerms: the project and the code words of the last messages, newest first, ~300 chars.
func chatTerms(chatID string) string {
	seen := map[string]bool{}
	var out []string
	add := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" || seen[strings.ToLower(t)] || strings.ContainsAny(t, "/\\{}()=<>") || termJunk.MatchString(t) {
			return
		}
		seen[strings.ToLower(t)] = true
		out = append(out, t)
	}
	c := getChat(chatID)
	if c == nil {
		return baseTerms
	}
	c.mu.Lock()
	add(c.meta.Project)
	var texts []string
	for i := len(c.items) - 1; i >= 0 && len(texts) < 12; i-- {
		if it := c.items[i]; (it.Kind == "text" || it.Kind == "user") && it.Parent == "" {
			texts = append(texts, it.Text)
		}
	}
	c.mu.Unlock()
	for _, t := range texts {
		for _, m := range termCode.FindAllStringSubmatch(t, -1) {
			add(m[1])
		}
		for _, m := range termPath.FindAllStringSubmatch(t, -1) {
			add(m[1])
		}
		for _, m := range termCamel.FindAllString(t, -1) {
			add(m)
		}
	}
	s := strings.Join(out, ", ")
	if len(s) > 300 {
		s = s[:strings.LastIndex(s[:300], ",")]
	}
	return s + ", " + baseTerms
}

// ---- sessions ----

func startDictation(body json.RawMessage) (int, any) {
	var args struct {
		Chat string `json:"chat"`
	}
	json.Unmarshal(body, &args)
	d := &dictation{id: newUUID(), lastUse: time.Now()}
	d.idle = sync.NewCond(&d.mu)
	d.terms = chatTerms(args.Chat)
	if c := getChat(args.Chat); c != nil {
		c.mu.Lock()
		d.project = c.meta.Project
		c.mu.Unlock()
	}
	dictMu.Lock()
	old := maps.Clone(dictations)
	dictations[d.id] = d
	dictMu.Unlock()
	for id, o := range old { // not under dictMu: finished takes the locks the other way round
		if o.expired() {
			stopDictation(id)
		}
	}
	if conf().Dictation != "whisper" {
		d.startLive()
		return 200, map[string]string{"id": d.id}
	}
	go func() { // warm it up while the phone starts the microphone
		if err := ensureWhisper(); err != nil {
			log.Printf("dictation: %v", err)
		}
	}()
	return 200, map[string]string{"id": d.id}
}

func dictationPiece(id string, body json.RawMessage) (int, any) {
	var args struct {
		Offset int    `json:"offset"`
		Audio  string `json:"audio"`
		Final  bool   `json:"final"`
	}
	if err := json.Unmarshal(body, &args); err != nil {
		return 400, errBody("bad request")
	}
	dictMu.Lock()
	d := dictations[id]
	dictMu.Unlock()
	if d == nil {
		return 404, errBody("This dictation has ended")
	}
	audio, err := base64.StdEncoding.DecodeString(args.Audio)
	if err != nil || args.Offset < 0 || args.Offset%2 != 0 || args.Offset > 30*60*bytesPerSec {
		return 400, errBody("bad audio")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.lastUse = time.Now()
	// Pieces can come in any order (each request is served on its own): place by offset.
	if end := args.Offset + len(audio); end > len(d.pcm) {
		d.pcm = append(d.pcm, make([]byte, end-len(d.pcm))...)
	}
	copy(d.pcm[args.Offset:], audio)
	d.received(args.Offset, args.Offset+len(audio))
	if l := d.live; l != nil {
		if !args.Final {
			return 200, map[string]any{"text": d.preview(), "final": false}
		}
		l.final = true
		d.idle.Broadcast()
		late := time.AfterFunc(liveFinalWait, func() { d.liveFailed(l, errors.New("no final text in time")) })
		for d.live == l && !l.done {
			d.idle.Wait()
		}
		late.Stop()
		if l.done {
			return d.finished(id, d.liveBy, strings.TrimSpace(l.text))
		}
	}
	d.mu.Unlock()
	err = ensureWhisper()
	d.mu.Lock()
	if err != nil {
		if args.Final && d.preview() != "" { // what the live model heard before it failed
			return d.finished(id, d.liveBy, d.preview())
		}
		return 503, errBody(err.Error())
	}
	if !args.Final {
		if !d.running && len(d.pcm)-d.doneAt >= bytesPerSec/4 {
			d.running = true
			go d.pass(false)
		}
		return 200, map[string]any{"text": d.preview(), "final": false}
	}
	for d.running {
		d.idle.Wait()
	}
	if d.doneAt < len(d.pcm) {
		d.running = true
		d.mu.Unlock()
		d.pass(true)
		d.mu.Lock()
	}
	return d.finished(id, "whisper", d.preview()) // text(), or the live one's if Whisper failed too
}

// finished answers the last piece (the lock is held).
func (d *dictation) finished(id, by, text string) (int, any) {
	dictMu.Lock()
	delete(dictations, id)
	dictMu.Unlock()
	log.Printf("dictation: %.1f s → %d chars (%s)", float64(len(d.pcm))/bytesPerSec, len(text), by)
	d.keep(by, text, false)
	return 200, map[string]any{"text": text, "final": true}
}

func (d *dictation) expired() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return time.Since(d.lastUse) > dictationTTL
}

func stopDictation(id string) (int, any) {
	dictMu.Lock()
	d := dictations[id]
	delete(dictations, id)
	dictMu.Unlock()
	if d != nil {
		d.mu.Lock()
		by := "whisper"
		if d.live != nil {
			by = d.liveBy
		}
		d.keep(by, d.preview(), true)
		d.stopped = true
		if d.live != nil {
			d.live.cancel()
		}
		d.mu.Unlock()
	}
	return 200, map[string]bool{"ok": true}
}

func (d *dictation) text() string {
	return strings.TrimSpace(d.committed + " " + d.tail)
}

// preview is the text so far for a screen: right after a cut the tail isn't read yet, and
// without it the last lines would vanish and come back.
func (d *dictation) preview() string {
	if d.live != nil {
		return strings.TrimSpace(d.live.text)
	}
	if d.settling != "" {
		return d.settling
	}
	return d.text()
}

// pass transcribes until it has caught up with the audio (while it streams, a quarter second
// behind is caught up). Called with running set.
func (d *dictation) pass(final bool) {
	defer func() {
		d.mu.Lock()
		d.running = false
		d.idle.Broadcast()
		d.mu.Unlock()
	}()
	for {
		d.mu.Lock()
		end := len(d.pcm)
		start := d.commitAt
		if d.doneAt == end || !final && end-d.doneAt < bytesPerSec/4 && d.doneAt > start {
			d.mu.Unlock()
			return
		}
		cut := 0
		if end-start > commitAfter {
			cut = start + quietest(d.pcm[start:end], commitMin, commitAfter)
		}
		prompt := d.prompt()
		var chunk []byte
		if cut > 0 {
			chunk = append([]byte(nil), d.pcm[start:cut]...)
		} else {
			chunk = append([]byte(nil), d.pcm[start:end]...)
		}
		d.mu.Unlock()

		text, err := transcribe(chunk, prompt)
		if err != nil {
			log.Printf("dictation: %v", err)
			return
		}
		d.mu.Lock()
		if cut > 0 {
			d.settling = d.preview()
			d.committed = strings.TrimSpace(d.committed + " " + text)
			d.commitAt, d.doneAt, d.tail = cut, cut, ""
		} else {
			d.tail, d.doneAt, d.settling = text, end, ""
		}
		d.mu.Unlock()
	}
}

// prompt: the chat's words, then the end of what was said before this part (the lock is held).
func (d *dictation) prompt() string {
	prev := d.committed
	if r := []rune(prev); len(r) > 200 {
		prev = string(r[len(r)-200:])
	}
	// Whisper copies the hint's style: a sentence, not a list, or the text comes out in
	// lowercase without full stops.
	return strings.TrimSpace("Обсуждаем код: " + d.terms + ". " + prev)
}

// quietest finds the quietest 300 ms between from and to (byte offsets) to cut at.
func quietest(pcm []byte, from, to int) int {
	const win = bytesPerSec * 3 / 10
	best, bestAt := math.MaxFloat64, to
	for at := from; at+win <= to && at+win <= len(pcm); at += bytesPerSec / 20 {
		var sum float64
		for i := at; i < at+win; i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(pcm[i:])))
			sum += v * v
		}
		if sum < best {
			best, bestAt = sum, at+win/2
		}
	}
	return bestAt &^ 1
}

// dictating: somebody speaks to one of the apps now.
func dictating() bool {
	dictMu.Lock()
	var ds []*dictation
	for _, d := range dictations {
		ds = append(ds, d)
	}
	dictMu.Unlock()
	return slices.ContainsFunc(ds, func(d *dictation) bool { return !d.expired() }) // not under dictMu (startDictation)
}
