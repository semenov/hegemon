package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeGiga stands in for the model's process: a word per piece of audio; it dies after `drop`.
func fakeGiga(t *testing.T, drop string) {
	emptyState(t)
	oldBy, oldNow := conf().Dictation, gigaNow
	cfg.Dictation, gigaNow, cfg.KeepDictations = "gigaam", nil, true
	python := filepath.Join(gigaDir(), "venv", "bin", "python") // not gigaPython(): without this one, that's the real one
	os.MkdirAll(filepath.Dir(python), 0o700)
	os.WriteFile(python, []byte(`#!/usr/bin/env python3
import json,sys
n=0
print('{"ready":true}',flush=True)
for l in sys.stdin:
    m=json.loads(l)
    if m.get("audio"):
        n+=1
        print(json.dumps({"id":m["id"],"text":" слово"}),flush=True)
        if n==`+drop+`: sys.exit(1)
    if m.get("end"): print(json.dumps({"id":m["id"],"text":", клод.","done":True}),flush=True)
`), 0o700)
	t.Cleanup(func() {
		if p := gigaNow; p != nil {
			p.in.Close()
			<-p.dead
		}
		cfg.Dictation, gigaNow, cfg.KeepDictations = oldBy, oldNow, false
	})
}

func TestGiga(t *testing.T) {
	fakeGiga(t, "0")
	for range 2 { // the same process serves the next one
		_, b := startDictation(nil)
		id := b.(map[string]string)["id"]
		h := bytesPerSec / 2
		piece(t, id, 0, tone(h, 3000), false)
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			if piece(t, id, h, nil, false) == "слово" {
				break
			}
			if time.Now().After(end) {
				t.Fatal("nothing while speaking")
			}
		}
		if got := piece(t, id, h, tone(h, 3000), true); !strings.HasSuffix(got, "слово, Claude.") {
			t.Fatalf("final %q", got)
		}
		if r, _ := kept(t); r.Engine != "gigaam" || r.Model != gigaModel {
			t.Fatalf("kept %+v", r)
		}
		os.RemoveAll(dictationsDir())
	}
}

func TestGigaDies(t *testing.T) {
	fakeGiga(t, "1")
	_, b := startDictation(nil)
	id := b.(map[string]string)["id"]
	dictMu.Lock()
	d := dictations[id]
	dictMu.Unlock()
	piece(t, id, 0, tone(bytesPerSec/2, 3000), false)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		d.mu.Lock()
		gone := d.live == nil
		d.mu.Unlock()
		if gone {
			break
		}
		if time.Now().After(end) {
			t.Fatal("still live")
		}
	}
	d.mu.Lock()
	if got := d.preview(); got != "слово" { // stays until Whisper has caught up
		t.Errorf("shown %q", got)
	}
	d.mu.Unlock()
	stopDictation(id)
	if r, _ := kept(t); r.Engine != "whisper" || r.LiveText != "слово" || r.Error == "" {
		t.Fatalf("kept %+v", r)
	}
}

func TestFixTerms(t *testing.T) {
	for in, want := range map[string]string{
		"А как Риалтайм Танслейт работает?":     "А как real-time Translate работает?",
		"Лайф Транскрайб от Опен Аай есть":      "Live Transcribe от OpenAI есть",
		"ввода с оп ай. То тогда":               "ввода с OpenAI. То тогда",
		"я в риал-тайме сейчас проверю":         "я в real-time сейчас проверю",
		"вот прям воркфлоу.":                    "вот прям workflow.",
		"из клиента Клода зайти, клод, клоду":   "из клиента Claude зайти, Claude, Claude",
		"сохрани в МД-шке всё":                  "сохрани в MD-шке всё",
		"Клод код и гитхаб":                     "Claude Code и GitHub",
		"реальный опенинг, клоун, опера, кладу": "реальный опенинг, клоун, опера, кладу",
	} {
		if got := fixTerms(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}
