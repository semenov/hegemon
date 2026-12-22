package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

// Every dictation is kept (the user asked, Dec 22), to hear what was said against what came out
// and to count what it cost: dictations/<day>/<time>-<id>.wav, the original audio, and a .json
// beside it. Dropped ones too, marked: OpenAI was paid for them. `hegemon dictations [days]`
// sums them up. About 2 MB a minute; nothing deletes them.

const livePrice = 0.017 / 60 // dollars a second, gpt-live-transcribe

type dictationRecord struct {
	Time      time.Time `json:"time"` // when it ended
	Project   string    `json:"project,omitempty"`
	Engine    string    `json:"engine"` // whose text it is: "gigaam", "openai", "whisper"
	Model     string    `json:"model"`
	Prompt    string    `json:"prompt,omitempty"` // what the live model was told
	Seconds   float64   `json:"seconds"`
	Text      string    `json:"text"`
	Dropped   bool      `json:"dropped,omitempty"`    // the cross, or an error on the phone
	Error     string    `json:"error,omitempty"`      // why the live model failed
	LiveText  string    `json:"live_text,omitempty"`  // what it heard before it failed
	OpenAISec float64   `json:"openai_sec,omitempty"` // billed: as OpenAI says, else what was sent
	CostUSD   float64   `json:"cost_usd"`             // our count, from the price a minute
}

func dictationsDir() string { return filepath.Join(stateDir, "dictations") }

// keep writes the dictation down (the lock is held, or nobody else has it).
func (d *dictation) keep(engine, text string, dropped bool) {
	if len(d.pcm) == 0 {
		return
	}
	r := dictationRecord{Time: time.Now(), Project: d.project, Engine: engine, Text: text, Dropped: dropped,
		Seconds: float64(len(d.pcm)) / bytesPerSec, Error: d.liveErr, LiveText: d.liveHeard, OpenAISec: d.liveSec}
	if r.OpenAISec == 0 && d.liveBy == "openai" {
		r.OpenAISec = float64(d.liveSent) / bytesPerSec
	}
	r.CostUSD = r.OpenAISec * livePrice
	r.Model = filepath.Base(whisperModel())
	switch engine {
	case "openai":
		r.Model = liveModel
	case "gigaam":
		r.Model = gigaModel
	}
	if d.liveSent > 0 && d.liveBy == "openai" {
		r.Prompt = livePrompt
	}
	dir := filepath.Join(dictationsDir(), r.Time.Format("2006-01-02"))
	base := filepath.Join(dir, r.Time.Format("15-04-05")+"-"+d.id[:4])
	err := os.MkdirAll(dir, 0o700)
	if err == nil {
		err = os.WriteFile(base+".wav", append(wavHeader(len(d.pcm)), d.pcm...), 0o600)
	}
	if err == nil {
		b, _ := json.MarshalIndent(r, "", "  ")
		err = os.WriteFile(base+".json", append(b, '\n'), 0o600)
	}
	if err != nil {
		log.Printf("dictation: not kept: %v", err)
	}
}

// cmdDictations prints the last days that had dictations (7, or as many as asked).
func cmdDictations(args []string) error {
	n := 7
	if len(args) > 0 {
		v, err := strconv.Atoi(args[0])
		if err != nil || v < 1 {
			return fmt.Errorf("usage: hegemon dictations [days]")
		}
		n = v
	}
	days, _ := filepath.Glob(filepath.Join(dictationsDir(), "????-??-??"))
	sort.Strings(days)
	if len(days) > n {
		days = days[len(days)-n:]
	}
	if len(days) == 0 {
		fmt.Println("No dictations kept yet")
		return nil
	}
	fmt.Println("day         count  GigaAM, min  OpenAI, min  Whisper, min    cost")
	row := func(name string, count int, giga, openai, whisper, cost float64) {
		fmt.Printf("%-10s  %5d  %11.1f  %11.1f  %12.1f  $%.3f\n", name, count, giga/60, openai/60, whisper/60, cost)
	}
	var tn int
	var tg, to, tw, tc float64
	for _, day := range days {
		files, _ := filepath.Glob(filepath.Join(day, "*.json"))
		var g, o, w, c float64
		count := 0
		for _, f := range files {
			var r dictationRecord
			b, _ := os.ReadFile(f)
			if json.Unmarshal(b, &r) != nil {
				continue
			}
			count++
			o += r.OpenAISec
			c += r.CostUSD
			switch r.Engine {
			case "whisper":
				w += r.Seconds
			case "gigaam":
				g += r.Seconds
			}
		}
		row(filepath.Base(day), count, g, o, w, c)
		tn, tg, to, tw, tc = tn+count, tg+g, to+o, tw+w, tc+c
	}
	row("total", tn, tg, to, tw, tc)
	return nil
}
