// hear turns speech into text for Hegemon's server (backend/hearing.go), which starts it when somebody dictates on a device that leaves the
// recognition to the computer: a program of its own, so that the server stays one file with nothing beside it, and a fault in here can't end it.
// It opens no file but the model's and no connection, and keeps nothing: the sound comes by its input and is gone.
//
//	hear <the model's folder> <ONNX Runtime's library> [threads]
//
// In: a line of JSON, {"id","bytes","first"?,"last"?} and that many bytes of 16 kHz mono 16-bit sound; {"id","drop":true} ends one.
// Out: a line for each, in their order, {"id","text"} or {"id","error"}; before them {"ready":true,"step_ms":…}, a step being 640 ms of sound.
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
	"time"
)

type order struct {
	ID    string `json:"id"`
	Bytes int    `json:"bytes"`
	First bool   `json:"first"`
	Last  bool   `json:"last"`
	Drop  bool   `json:"drop"`
}

type answer struct {
	ID     string  `json:"id,omitempty"`
	Text   string  `json:"text"`
	Error  string  `json:"error,omitempty"`
	Ready  bool    `json:"ready,omitempty"`
	StepMS float64 `json:"step_ms,omitempty"`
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
	ms, err := m.pace()
	if err != nil {
		return err
	}
	out.Encode(answer{Ready: true, StepMS: ms})
	in := bufio.NewReaderSize(os.Stdin, 1<<16)
	all := map[string]*speech{}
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
		if a.Text, err = m.take(all, o, pcm); err != nil {
			delete(all, o.ID)
			a.Error = err.Error()
		}
		if o.Last {
			delete(all, o.ID)
		}
		out.Encode(a)
	}
}

func (m *model) take(all map[string]*speech, o order, pcm []byte) (string, error) {
	s := all[o.ID]
	if o.First {
		var err error
		if s, err = m.begin(); err != nil {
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
func (m *model) pace() (float64, error) {
	s, err := m.begin()
	if err != nil {
		return 0, err
	}
	var from time.Time
	for i := range 4 {
		if i == 1 {
			from = time.Now()
		}
		if err := s.next(make([][mels]float32, chunk)); err != nil {
			return 0, err
		}
	}
	return float64(time.Since(from).Microseconds()) / 3000, nil
}
