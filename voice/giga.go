package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// GigaAM v4 (`v4_rnnt`, 640 ms ahead; Sber, MIT) in ONNX, INT8, as github.com/ai-babai/gigaam-onnx made it. The same steps as the app's own
// engine (ios/Hegemon/Voice/GigaEngine.swift): the sound's spectrum is ours, then 64 frames of it at once go through the encoder, and
// a greedy decoder writes the words. What's written is never taken back.
const (
	rate       = 16000
	window     = 320
	hop        = 160
	mels       = 64
	bins       = window/2 + 1
	chunk      = 64 // frames of the spectrum in a step: 640 ms
	blank      = 1024
	maxSymbols = 10
	hidden     = 320
	encoded    = 768
)

type model struct {
	front, step, dec, joint *session
	vocab                   []string
	cos, sin                [bins][window]float32 // with the window in them
	fb                      [mels][bins]float32
	caches                  []tensor
}

func loadModel(dir, lib string, threads int) (*model, error) {
	o, err := openORT(lib, threads)
	if err != nil {
		return nil, err
	}
	m := &model{}
	m.spectrum()
	names := func(pre string, n int) (l []string) {
		for i := range n {
			l = append(l, pre+strconv.Itoa(i))
		}
		return
	}
	for i := range 54 {
		m.caches = append(m.caches, cacheOf(i))
	}
	const p = "v4_rnnt_640ms_"
	for _, s := range []struct {
		to      **session
		file    string
		in, out []string
	}{
		{&m.front, "stream_frontend.onnx", append([]string{"features", "feature_lengths"}, names("front_", 4)...),
			append([]string{"pre_encoded", "encoded_lengths"}, names("next_front_", 4)...)},
		{&m.step, "stream_step.int8.onnx", append([]string{"features", "feature_lengths", "position", "cache_valid"}, names("cache_", 54)...),
			append([]string{"encoded", "encoded_lengths", "next_position", "next_cache_valid"}, names("next_cache_", 54)...)},
		{&m.dec, "e2e_decoder.onnx", []string{"x", "hi", "ci"}, []string{"dec", "ho", "co"}},
		{&m.joint, "e2e_joint.onnx", []string{"enc", "dec"}, []string{"joint"}},
	} {
		if *s.to, err = o.open(filepath.Join(dir, p+s.file), s.in, s.out); err != nil {
			return nil, err
		}
	}
	return m, m.words(filepath.Join(dir, "tokens.e2e.txt"))
}

// cacheOf: four layers with a convolution, eleven in the middle without, four more.
func cacheOf(i int) tensor {
	if i >= 16 && i < 38 {
		return zeros(1, 16, 1024)
	}
	if i >= 38 {
		i -= 38
	}
	if i%4 == 3 {
		return zeros(1, encoded, 2)
	}
	return zeros(1, 32, encoded)
}

func (m *model) words(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		w, _, _ := strings.Cut(sc.Text(), " ")
		m.vocab = append(m.vocab, w)
	}
	if len(m.vocab) < blank {
		return fmt.Errorf("%d words in the vocabulary", len(m.vocab))
	}
	return nil
}

// spectrum: Hann's window, the power of each frequency, 64 bands of the mel scale (HTK's) from 0 to 8 kHz.
func (m *model) spectrum() {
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

func (m *model) frame(x []float32, out *[mels]float32) {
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

// speech is one dictation at the model.
type speech struct {
	m           *model
	wave        []float32
	mel         [][mels]float32
	front       []tensor
	caches      []tensor
	place, full int64
	h, c, pred  tensor // of the decoder; pred: its word on what's written so far
	tokens      []int
	steps       int
}

func (m *model) begin() (*speech, error) {
	s := &speech{m: m, front: []tensor{zeros(1, 1, 2, 64), zeros(1, 16, 1, 64), zeros(1, 32, 1, 31), zeros(1, 64, 2, 15)},
		caches: append([]tensor(nil), m.caches...), h: zeros(1, 1, hidden), c: zeros(1, 1, hidden)}
	return s, s.wrote(blank)
}

func (s *speech) wrote(token int) error {
	r, err := s.m.dec.run(tensor{shape: []int64{1, 1}, i: []int64{int64(token)}}, s.h, s.c)
	if err != nil {
		return err
	}
	r[0].shape = []int64{1, hidden, 1}
	s.pred, s.h, s.c = r[0], r[1], r[2]
	return nil
}

// hear takes more sound, 16-bit; with last, what fills no step too.
func (s *speech) hear(pcm []byte, last bool) error {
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

func (s *speech) next(mel [][mels]float32) error {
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
	if r, err = s.m.step.run(append([]tensor{r[0], r[1], ints(s.place), ints(s.full)}, s.caches...)...); err != nil {
		return err
	}
	s.front, s.caches, s.place, s.full = front, r[4:], r[2].i[0], r[3].i[0]
	s.steps++
	return s.write(r[0], int(r[1].i[0]))
}

// write is the greedy decoder: at each moment of the sound the likeliest token, until that's "nothing more here".
func (s *speech) write(enc tensor, frames int) error {
	width := int(enc.shape[2])
	one := zeros(1, encoded, 1)
	for t := range min(frames, width) {
		for d := range encoded {
			one.f[d] = enc.f[d*width+t]
		}
		for range maxSymbols {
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
			if best == blank {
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

func (s *speech) text() string {
	var b strings.Builder
	for _, t := range s.tokens {
		if w := s.m.vocab[t]; w != "<unk>" {
			b.WriteString(w)
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(b.String(), "▁", " "))
}
