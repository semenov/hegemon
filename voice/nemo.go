package main

import (
	"math"
	"math/cmplx"
	"path/filepath"
)

// Nemotron 3.5 ASR Streaming (NVIDIA, OpenMDW 1.1) as sherpa-onnx's authors made it in ONNX, INT8, 560 ms a step. Its encoder keeps what it
// has to know of the sound before; each step gets 56 new frames of the spectrum and, before them, the 9 last ones.
const (
	nemoFFT    = 512
	nemoWindow = 400
	nemoMels   = 128
	nemoShift  = 56
	nemoBefore = 9
	nemoLayers = 24
	nemoWidth  = 1024
	nemoPred   = 640
	// Silence it hears before and after: without it the first word and the last full stop were lost (sherpa-onnx's own program loses more).
	nemoLead = rate * 3 / 10
	nemoTail = rate * 8 / 10
)

type nemo struct {
	enc, dec, joint *session
	about
	places map[string]int // a language's number for the encoder
	hann   [nemoWindow]float64
	fb     [nemoMels][nemoFFT/2 + 1]float64
	turn   [nemoFFT / 2]complex128
}

func loadNemo(dir string, a about, o *ort) (m *nemo, err error) {
	m = &nemo{about: a, places: map[string]int{}}
	for i, l := range a.Languages {
		m.places[l] = a.Places[i]
	}
	m.spectrum()
	if m.enc, err = o.open(filepath.Join(dir, "encoder.int8.onnx"),
		[]string{"audio_signal", "length", "cache_last_channel", "cache_last_time", "cache_last_channel_len", "prompt_index"},
		[]string{"outputs", "encoded_lengths", "cache_last_channel_next", "cache_last_time_next", "cache_last_channel_next_len"}); err != nil {
		return nil, err
	}
	if m.dec, err = o.open(filepath.Join(dir, "decoder.int8.onnx"), []string{"targets", "target_length", "states.1", "onnx::Slice_3"}, []string{"outputs", "states", "162"}); err != nil {
		return nil, err
	}
	m.joint, err = o.open(filepath.Join(dir, "joiner.int8.onnx"), []string{"encoder_outputs", "decoder_outputs"}, []string{"outputs"})
	return m, err
}

// spectrum: Hann's window over 25 ms, 128 bands of Slaney's mel scale, each of the same area.
func (m *nemo) spectrum() {
	for i := range m.hann {
		m.hann[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/(nemoWindow-1))
	}
	for i := range m.turn {
		m.turn[i] = cmplx.Rect(1, -2*math.Pi*float64(i)/nemoFFT)
	}
	const linear, from = 200.0 / 3, 1000.0
	step := math.Log(6.4) / 27
	mel := func(hz float64) float64 {
		if hz < from {
			return hz / linear
		}
		return from/linear + math.Log(hz/from)/step
	}
	hz := func(mel float64) float64 {
		if mel < from/linear {
			return mel * linear
		}
		return from * math.Exp(step*(mel-from/linear))
	}
	var at [nemoMels + 2]float64
	for i := range at {
		at[i] = hz(mel(rate/2) * float64(i) / (nemoMels + 1))
	}
	for b := range nemoMels {
		for k := range m.fb[b] {
			f := float64(k) * rate / nemoFFT
			m.fb[b][k] = max(0, min((f-at[b])/(at[b+1]-at[b]), (at[b+2]-f)/(at[b+2]-at[b+1]))) * 2 / (at[b+2] - at[b])
		}
	}
}

// frame takes nemoFFT samples, the window lies in their middle.
func (m *nemo) frame(x []float64) (out [nemoMels]float32) {
	var a [nemoFFT]complex128
	for i, w := range m.hann {
		const lead = (nemoFFT - nemoWindow) / 2
		a[reversed(i+lead)] = complex(x[i+lead]*w, 0)
	}
	for n := 2; n <= nemoFFT; n *= 2 {
		for s := 0; s < nemoFFT; s += n {
			for i := range n / 2 {
				u, v := a[s+i], a[s+i+n/2]*m.turn[i*nemoFFT/n]
				a[s+i], a[s+i+n/2] = u+v, u-v
			}
		}
	}
	for b := range nemoMels {
		var e float64
		for k, w := range m.fb[b] {
			if w > 0 {
				e += w * (real(a[k])*real(a[k]) + imag(a[k])*imag(a[k]))
			}
		}
		out[b] = float32(math.Log(e + 1.0/(1<<24)))
	}
	return
}

func reversed(i int) (r int) {
	for range 9 { // 512 = 2^9
		r, i = r<<1|i&1, i>>1
	}
	return
}

type nemoSpeech struct {
	m             *nemo
	place         int64
	wave          []float64 // the sound with its high tones raised, from half a window before the next frame
	was           float64
	mel           [][nemoMels]float32 // begins with the nemoBefore last ones of the step before
	channel, time tensor
	full          int64
	h, c, pred    tensor
	tokens        []int
}

func (m *nemo) begin(lang string) (speech, error) {
	at, ok := m.places[lang]
	if !ok {
		at = m.places["auto"]
	}
	s := &nemoSpeech{m: m, place: int64(at), wave: make([]float64, nemoFFT/2+nemoLead), mel: make([][nemoMels]float32, nemoBefore),
		channel: zeros(1, nemoLayers, nemoShift, nemoWidth), time: zeros(1, nemoLayers, nemoWidth, 8), h: zeros(2, 1, nemoPred), c: zeros(2, 1, nemoPred)}
	return s, s.wrote(m.Blank)
}

func (s *nemoSpeech) wrote(token int) error {
	r, err := s.m.dec.run(tensor{shape: []int64{1, 1}, n: []int32{int32(token)}}, tensor{shape: []int64{1}, n: []int32{1}}, s.h, s.c)
	if err != nil {
		return err
	}
	s.pred, s.h, s.c = r[0], r[1], r[2]
	return nil
}

func (s *nemoSpeech) hear(pcm []byte, last bool) error {
	for i := 0; i+1 < len(pcm); i += 2 {
		v := float64(int16(uint16(pcm[i])|uint16(pcm[i+1])<<8)) / 32768
		s.wave = append(s.wave, v-0.97*s.was)
		s.was = v
	}
	if last {
		s.wave = append(s.wave, make([]float64, nemoFFT/2+nemoTail)...)
	}
	at := 0
	for ; at+nemoFFT <= len(s.wave); at += hop {
		s.mel = append(s.mel, s.m.frame(s.wave[at:]))
	}
	s.wave = append(s.wave[:0], s.wave[at:]...)
	for len(s.mel) >= nemoBefore+nemoShift || last && len(s.mel) > nemoBefore {
		if err := s.next(min(len(s.mel), nemoBefore+nemoShift)); err != nil {
			return err
		}
		s.mel = append(s.mel[:0], s.mel[min(len(s.mel), nemoShift):]...)
		if len(s.mel) < nemoBefore {
			break
		}
	}
	return nil
}

// next hears the first n frames there are.
func (s *nemoSpeech) next(n int) error {
	const wide = nemoBefore + nemoShift
	x := zeros(1, nemoMels, wide)
	for t := range wide {
		for b := range nemoMels {
			if t < n {
				x.f[b*wide+t] = s.mel[t][b]
			} else {
				x.f[b*wide+t] = -16.6 // silence
			}
		}
	}
	r, err := s.m.enc.run(x, ints(wide), s.channel, s.time, ints(s.full), ints(s.place))
	if err != nil {
		return err
	}
	s.channel, s.time, s.full = r[2], r[3], r[4].i[0]
	enc, width := r[0], int(r[0].shape[2])
	one := zeros(1, nemoWidth, 1)
	for t := range min(int(r[1].i[0]), width) {
		for d := range nemoWidth {
			one.f[d] = enc.f[d*width+t]
		}
		for range s.m.Most {
			j, err := s.m.joint.run(one, s.pred)
			if err != nil {
				return err
			}
			best := 0
			for i, v := range j[0].f {
				if v > j[0].f[best] {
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

func (s *nemoSpeech) text() string { return written(s.m.Words, s.tokens) }

func (s *nemoSpeech) silence() (float64, error) {
	for len(s.mel) < nemoBefore+nemoShift {
		s.mel = append(s.mel, [nemoMels]float32{})
	}
	return nemoShift * hop * 1000 / rate, s.next(nemoBefore + nemoShift)
}
