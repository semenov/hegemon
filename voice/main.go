// hear turns speech into text for Lunokod's server (backend/hearing.go), which starts it when somebody dictates on a device that leaves the
// recognition to the computer: a program of its own, so that the server stays one file with nothing beside it, and a fault in here can't end it.
// It opens no file but the model's and no connection, and keeps nothing: the sound comes by its input and is gone.
//
//	hear <the model's folder> <ONNX Runtime's library> [threads]
//
// In: a line of JSON, {"id","bytes","first"?,"last"?,"lang"?} and that many bytes of 16 kHz mono 16-bit sound; {"id","drop":true} ends one.
// Out: a line for each, in their order, {"id","text"} or {"id","error"}; before them {"ready":true,"step_ms":…,"sound_ms":…}: how long a step takes, and how
// much sound is in it. "lang" goes with the first: a language's code, several joined by "-" where the model takes that, or nothing: it finds out itself.
// It ends with its input.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type order struct {
	ID    string `json:"id"`
	Bytes int    `json:"bytes"`
	First bool   `json:"first"`
	Last  bool   `json:"last"`
	Drop  bool   `json:"drop"`
	Lang  string `json:"lang"`
}

type answer struct {
	ID     string  `json:"id,omitempty"`
	Text   string  `json:"text"`
	Error  string  `json:"error,omitempty"`
	Ready  bool    `json:"ready,omitempty"`
	StepMS float64 `json:"step_ms,omitempty"`
	Sound  float64 `json:"sound_ms,omitempty"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: hear <model> <library> [threads]")
		os.Exit(2)
	}
	threads := min(4, max(1, runtime.NumCPU()/2))
	if len(os.Args) > 3 {
		threads, _ = strconv.Atoi(os.Args[3])
	}
	if err := serve(os.Args[1], os.Args[2], threads); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(dir, lib string, threads int) error {
	out := json.NewEncoder(os.Stdout)
	m, err := loadModel(dir, lib, threads)
	if err != nil {
		return err
	}
	ms, sound, err := pace(m)
	if err != nil {
		return err
	}
	out.Encode(answer{Ready: true, StepMS: ms, Sound: sound})
	in := bufio.NewReaderSize(os.Stdin, 1<<16)
	all := map[string]speech{}
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return nil
		}
		var o order
		if err := json.Unmarshal(line, &o); err != nil || o.Bytes < 0 || o.Bytes > 64<<20 {
			return fmt.Errorf("an order that can't be read: %.100q", line)
		}
		if o.Drop {
			delete(all, o.ID)
			continue
		}
		pcm := make([]byte, o.Bytes)
		if _, err := io.ReadFull(in, pcm); err != nil {
			return nil
		}
		a := answer{ID: o.ID}
		if a.Text, err = take(m, all, o, pcm); err != nil {
			delete(all, o.ID)
			a.Error = err.Error()
		}
		if o.Last {
			delete(all, o.ID)
		}
		out.Encode(a)
	}
}

func take(m model, all map[string]speech, o order, pcm []byte) (string, error) {
	s := all[o.ID]
	if o.First {
		var err error
		if s, err = m.begin(o.Lang); err != nil {
			return "", err
		}
		all[o.ID] = s
	}
	if s == nil {
		return "", fmt.Errorf("no such dictation")
	}
	err := s.hear(pcm, o.Last)
	return s.text(), err
}

// pace times steps of silence, the first one apart: it makes the library's memory ready.
func pace(m model) (ms, sound float64, err error) {
	s, err := m.begin("")
	if err != nil {
		return 0, 0, err
	}
	var from time.Time
	for i := range 4 {
		if i == 1 {
			from = time.Now()
		}
		if sound, err = s.silence(); err != nil {
			return 0, 0, err
		}
	}
	return float64(time.Since(from).Microseconds()) / 3000, sound, nil
}

// model is what a folder has in it, by the kind its model.json names.
type model interface {
	begin(lang string) (speech, error)
}

type speech interface {
	hear(pcm []byte, last bool) error // more sound, 16-bit; with last, what fills no step too
	text() string
	silence() (soundMS float64, err error) // one step of it
}

func loadModel(dir, lib string, threads int) (model, error) {
	a, err := readAbout(dir)
	if err != nil {
		return nil, err
	}
	o, err := openORT(lib, threads)
	if err != nil {
		return nil, err
	}
	switch a.Kind {
	case "", "giga":
		return loadGiga(dir, a, o)
	case "nemo":
		return loadNemo(dir, a, o)
	}
	return nil, fmt.Errorf("a model of another kind: %q", a.Kind)
}

// written puts the tokens together: "▁" begins a word, <0xE2> is a byte of a letter that has no token of its own, other things in <> aren't said.
func written(words []string, tokens []int) string {
	var b []byte
	for _, t := range tokens {
		w := words[t]
		if len(w) == 6 && strings.HasPrefix(w, "<0x") {
			if n, err := strconv.ParseUint(w[3:5], 16, 8); err == nil {
				b = append(b, byte(n))
				continue
			}
		}
		if len(w) > 2 && w[0] == '<' && w[len(w)-1] == '>' {
			continue
		}
		b = append(b, w...)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToValidUTF8(string(b), ""), "▁", " ")), " ")
}
