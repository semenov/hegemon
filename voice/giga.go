package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// GigaAM's two models (Sber, MIT) in ONNX, INT8, 640 ms ahead: v4 (`v4_rnnt`), as github.com/ai-babai/gigaam-onnx made it, and Multilingual v2, as
// tools/speech/gigaam_multi.py makes it. The same steps as the app's own engine (ios/Hegemon/Voice/GigaEngine.swift): the sound's spectrum is
// ours, then 64 frames of it at once go through the encoder, and a greedy decoder writes the words. What's written is never taken back.
const (
	rate   = 16000
	window = 320
	hop    = 160
	mels   = 64
	bins   = window/2 + 1
	chunk  = 64 // frames of the spectrum in a step: 640 ms
	hidden = 320
)

type giga struct {
	front, step, dec, joint *session
	about
	cos, sin [bins][window]float32 // with the window in them
	fb       [mels][bins]float32
}

// about is what the two differ in: model.json, which v4's folder doesn't have (what's under a name on the relay never changes).
type about struct {
	Kind      string    `json:"kind"`
	Fronts    [][]int64 `json:"fronts"` // what goes from a step into the next
	Caches    [][]int64 `json:"caches"`
	Encoded   int       `json:"encoded"`
	Blank     int       `json:"blank"`
	Most      int       `json:"most"` // tokens in one moment of the sound
	Words     []string  `json:"words"`
	Languages []string  `json:"languages"` // "auto" first; a language's place is its place in the vector of Slots
	Slots     int       `json:"slots"`
	Places    []int     `json:"places"` // of the languages, in Nemotron
}

func readAbout(dir string) (a about, err error) {
	b, err := os.ReadFile(filepath.Join(dir, "model.json"))
	if os.IsNotExist(err) {
		return v4(dir)
	}
	if err == nil {
		err = json.Unmarshal(b, &a)
	}
	return a, err
}

func v4(dir string) (about, error) {
	a := about{Fronts: [][]int64{{1, 1, 2, 64}, {1, 16, 1, 64}, {1, 32, 1, 31}, {1, 64, 2, 15}}, Encoded: 768, Blank: 1024, Most: 10}
	for i := range 54 {
		a.Caches = append(a.Caches, cacheOf(i))
	}
	f, err := os.Open(filepath.Join(dir, "tokens.e2e.txt"))
	if err != nil {
		return a, err
	}
	defer f.Close()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		w, _, _ := strings.Cut(sc.Text(), " ")
		a.Words = append(a.Words, w)
	}
	return a, nil
}

func loadGiga(dir string, a about, o *ort) (*giga, error) {
	m := &giga{about: a}
	if len(m.Words) < m.Blank {
		return nil, fmt.Errorf("%d words in the vocabulary", len(m.Words))
	}
	m.spectrum()
	names := func(pre string, n int) (l []string) {
		for i := range n {
			l = append(l, pre+strconv.Itoa(i))
		}
		return
	}
	given := []string{"features", "feature_lengths", "position", "cache_valid"}
	files := []string{"frontend.onnx", "step.int8.onnx", "decoder.onnx", "joint.onnx"}
	if m.Slots > 0 {
		given = append(given, "language_vector")
	} else {
		const p = "v4_rnnt_640ms_"
		files = []string{p + "stream_frontend.onnx", p + "stream_step.int8.onnx", p + "e2e_decoder.onnx", p + "e2e_joint.onnx"}
	}
	for i, s := range []struct {
		to      **session
		in, out []string
	}{
		{&m.front, append([]string{"features", "feature_lengths"}, names("front_", len(m.Fronts))...),
			append([]string{"pre_encoded", "encoded_lengths"}, names("next_front_", len(m.Fronts))...)},
		{&m.step, append(given, names("cache_", len(m.Caches))...),
			append([]string{"encoded", "encoded_lengths", "next_position", "next_cache_valid"}, names("next_cache_", len(m.Caches))...)},
		{&m.dec, []string{"x", "hi", "ci"}, []string{"dec", "ho", "co"}},
		{&m.joint, []string{"enc", "dec"}, []string{"joint"}},
	} {
		var err error
		if *s.to, err = o.open(filepath.Join(dir, files[i]), s.in, s.out); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// language: "auto", one, or several joined by "-", which the model takes in equal parts. One it doesn't know is passed over.
func (m *giga) language(tag string) tensor {
	v, n := zeros(1, int64(m.Slots)), float32(0)
	for _, l := range strings.Split(tag, "-") {
		for i, k := range m.Languages {
			if i > 0 && k == l {
				v.f[i], n = 1, n+1
			}
		}
	}
	if n == 0 {
		v.f[0], n = 1, 1
	}
	for i := range v.f {
		v.f[i] /= n
	}
	return v
}

// cacheOf, of v4: four layers with a convolution, eleven in the middle without, four more.
func cacheOf(i int) []int64 {
	if i >= 16 && i < 38 {
		return []int64{1, 16, 1024}
	}
	if i >= 38 {
		i -= 38
	}
	if i%4 == 3 {
		return []int64{1, 768, 2}
	}
	return []int64{1, 32, 768}
}

// spectrum: Hann's window, the power of each frequency, 64 bands of the mel scale (HTK's) from 0 to 8 kHz.
func (m *giga) spectrum() {
	for k := range bins {
		for n := range window {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(n)/window)
			a := 2 * math.Pi * float64(k*n%window) / window
			m.cos[k][n], m.sin[k][n] = float32(w*math.Cos(a)), float32(-w*math.Sin(a))
		}
	}
	top := 2595 * math.Log10(1+8000.0/700)
	var at [mels + 2]float64
	for i := range at {
		at[i] = 700 * (math.Pow(10, top*float64(i)/(mels+1)/2595) - 1)
	}
	for b := range mels {
		for k := range bins {
			f := float64(k) * rate / window
			up, down := (f-at[b])/(at[b+1]-at[b]), (at[b+2]-f)/(at[b+2]-at[b+1])
			m.fb[b][k] = float32(max(0, min(up, down)))
		}
	}
}

func (m *giga) frame(x []float32, out *[mels]float32) {
	var p [bins]float32
	for k := range bins {
		var re, im float32
		c, s := &m.cos[k], &m.sin[k]
		for n, v := range x[:window] {
			re += v * c[n]
			im += v * s[n]
		}
		p[k] = re*re + im*im
	}
	for b := range mels {
		var e float32
		for k, w := range m.fb[b] {
			e += w * p[k]
		}
		out[b] = float32(math.Log(float64(min(max(e, 1e-9), 1e9))))
	}
}

// gigaSpeech is one dictation at the model.
type gigaSpeech struct {
	m           *giga
	lang        []tensor // the language, if the model takes one
	wave        []float32
	mel         [][mels]float32
	front       []tensor
	caches      []tensor
	place, full int64
	h, c, pred  tensor // of the decoder; pred: its word on what's written so far
	tokens      []int
}

func (m *giga) begin(lang string) (speech, error) {
	s := &gigaSpeech{m: m, h: zeros(1, 1, hidden), c: zeros(1, 1, hidden)}
	for _, d := range m.Fronts {
		s.front = append(s.front, zeros(d...))
	}
	for _, d := range m.Caches {
		s.caches = append(s.caches, zeros(d...))
	}
	if m.Slots > 0 {
		s.lang = []tensor{m.language(lang)}
	}
	return s, s.wrote(m.Blank)
}

func (s *gigaSpeech) wrote(token int) error {
	r, err := s.m.dec.run(tensor{shape: []int64{1, 1}, i: []int64{int64(token)}}, s.h, s.c)
	if err != nil {
		return err
	}
	r[0].shape = []int64{1, hidden, 1}
	s.pred, s.h, s.c = r[0], r[1], r[2]
	return nil
}

// hear takes more sound, 16-bit; with last, what fills no step too.
func (s *gigaSpeech) hear(pcm []byte, last bool) error {
	for i := 0; i+1 < len(pcm); i += 2 {
		s.wave = append(s.wave, float32(int16(uint16(pcm[i])|uint16(pcm[i+1])<<8))/32768)
	}
	at := 0
	for ; at+window <= len(s.wave); at += hop {
		var f [mels]float32
		s.m.frame(s.wave[at:], &f)
		s.mel = append(s.mel, f)
	}
	s.wave = append(s.wave[:0], s.wave[at:]...)
	for len(s.mel) >= chunk || last && len(s.mel) > 0 {
		n := min(chunk, len(s.mel))
		if err := s.next(s.mel[:n]); err != nil {
			return err
		}
		s.mel = append(s.mel[:0], s.mel[n:]...)
	}
	return nil
}

func (s *gigaSpeech) next(mel [][mels]float32) error {
	x := zeros(1, mels, chunk)
	for t, f := range mel {
		for b, v := range f {
			x.f[b*chunk+t] = v
		}
	}
	r, err := s.m.front.run(append([]tensor{x, ints(int64(len(mel)))}, s.front...)...)
	if err != nil {
		return err
	}
	front := r[2:]
	if r, err = s.m.step.run(slices.Concat([]tensor{r[0], r[1], ints(s.place), ints(s.full)}, s.lang, s.caches)...); err != nil {
		return err
	}
	s.front, s.caches, s.place, s.full = front, r[4:], r[2].i[0], r[3].i[0]
	return s.write(r[0], int(r[1].i[0]))
}

// write is the greedy decoder: at each moment of the sound the likeliest token, until that's "nothing more here".
func (s *gigaSpeech) write(enc tensor, frames int) error {
	width := int(enc.shape[2])
	one := zeros(1, int64(s.m.Encoded), 1)
	for t := range min(frames, width) {
		for d := range s.m.Encoded {
			one.f[d] = enc.f[d*width+t]
		}
		for range s.m.Most {
			r, err := s.m.joint.run(one, s.pred)
			if err != nil {
				return err
			}
			best := 0
			for i, v := range r[0].f {
				if v > r[0].f[best] {
					best = i
				}
			}
			if best == s.m.Blank {
				break
			}
			s.tokens = append(s.tokens, best)
			if err := s.wrote(best); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *gigaSpeech) text() string { return written(s.m.Words, s.tokens) }

func (s *gigaSpeech) silence() (float64, error) {
	return chunk * hop * 1000 / rate, s.next(make([][mels]float32, chunk))
}
