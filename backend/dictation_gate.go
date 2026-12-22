package main

import (
	"encoding/binary"
	"math"
)

// While nobody speaks near the microphone, the sound doesn't go to OpenAI: a TV in the room was
// written down as the user's words whenever they stopped to think, and every second is paid for
// (Dec 22). On the user's phone their voice is at -30...-45 dB and the TV at -57...-68; what's
// cut was 29% of their dictations. The recording kept on the Mac is whole.

const (
	gateClick = 2 * gateFrame    // the start, where the finger is heard
	gateFrame = bytesPerSec / 10 // loudness is judged by the tenth of a second
	gateLevel = -50.0            // dB; config "dictation_gate"
	gateLead  = 3 * gateFrame    // sent from before the voice: a word starts softly
	gateTail  = 8                // frames after it: the pause makes the full stop
	// Then so many of pure silence: the model writes a word a second after it's said, and only
	// while sound keeps coming. Without them the last word before a pause waited for the next one.
	gateHush = 10
)

type voiceGate struct {
	level  float64
	at     int // judged so far
	sent   int // what's before was sent or dropped
	quiet  int // frames since the voice
	opened bool
}

func newVoiceGate() *voiceGate {
	l := conf().DictationGate
	if l == 0 {
		l = gateLevel
	}
	return &voiceGate{level: l, quiet: gateTail}
}

// pass gives the part of pcm to send next, of what came since the last call. With last, the rest
// that doesn't fill a frame too; and all of it, when no voice was heard at all: whoever pressed
// Stop said something, so it was a quiet one.
func (g *voiceGate) pass(pcm []byte, last bool) (out []byte) {
	for g.at < len(pcm) {
		end := g.at + gateFrame
		if end > len(pcm) {
			if !last {
				break
			}
			end = len(pcm)
		}
		// The tap on the microphone button is as loud as a voice. Who speaks at once is still
		// speaking after it, and then the start goes too (gateLead).
		if g.at >= gateClick && loudness(pcm[g.at:end]) >= g.level {
			g.opened = true
			g.quiet = 0
			out = append(out, pcm[max(g.sent, g.at-gateLead):end]...)
			g.sent = end
		} else if g.quiet++; g.quiet <= gateTail && g.opened {
			out = append(out, pcm[g.sent:end]...)
			g.sent = end
		} else if g.opened && !last && g.quiet <= gateTail+gateHush {
			out = append(out, make([]byte, gateFrame)...)
		}
		g.at = end
	}
	if last && !g.opened {
		return append(out, pcm...)
	}
	return out
}

func loudness(pcm []byte) float64 {
	var sum float64
	n := len(pcm) / 2
	for i := range n {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[2*i:]))) / 32768
		sum += v * v
	}
	return 10 * math.Log10(sum/float64(max(n, 1))+1e-12)
}
