package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Kept recordings, dictated again as the phone does it: through the relay to a scratch server
// (docs/testing.md), in 0.15 s pieces, several at once. Compares each text with the one kept.
//
//	LUNOKOD_E2E_LINK=... LUNOKOD_DICT_WAVS='<dictations>/*/*.wav' [LUNOKOD_DICT_SPEED=6] [LUNOKOD_DICT_AT_ONCE=6]
//	[LUNOKOD_DICT_OUT=<json: when each text came>] go test -run TestDictationArchive -v
//
// Only GigaAM's own are taken. The recordings go nowhere but this Mac (and, encrypted, the relay).
func TestDictationArchive(t *testing.T) {
	link, pattern := os.Getenv("LUNOKOD_E2E_LINK"), os.Getenv("LUNOKOD_DICT_WAVS")
	if link == "" || pattern == "" {
		t.Skip()
	}
	number := func(name string, or float64) float64 {
		if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil {
			return v
		}
		return or
	}
	speed, atOnce := number("LUNOKOD_DICT_SPEED", 1), int(number("LUNOKOD_DICT_AT_ONCE", 1))
	u, _ := url.Parse(link)
	q := u.Query()
	macKey, _ := base64.RawURLEncoding.DecodeString(q.Get("key"))
	secret, _ := base64.RawURLEncoding.DecodeString(q.Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	p := dialPhone(t, q.Get("relay"), q.Get("mac"), macKey, phone, secret)

	var mu sync.Mutex
	waiting := map[int]chan map[string]any{}
	go func() {
		for {
			m := p.wire(t)
			if id, ok := m["id"].(float64); ok {
				mu.Lock()
				ch := waiting[int(id)]
				delete(waiting, int(id))
				mu.Unlock()
				if ch != nil {
					ch <- m
				}
			}
		}
	}()
	post := func(path string, body any) chan map[string]any {
		mu.Lock()
		defer mu.Unlock()
		p.nextID++
		ch := make(chan map[string]any, 1)
		waiting[p.nextID] = ch
		p.send(map[string]any{"id": p.nextID, "method": "POST", "path": path, "body": body})
		return ch
	}

	type shown struct {
		At   float64 `json:"at"`
		Text string  `json:"text"`
	}
	type run struct {
		Wav   string  `json:"wav"`
		Wait  float64 `json:"wait"`
		Texts []shown `json:"texts"`
		Same  bool    `json:"same"`
	}
	var runs []run
	var wg sync.WaitGroup
	slots := make(chan bool, atOnce)
	files, _ := filepath.Glob(pattern)
	for _, f := range files {
		var r dictationRecord
		b, _ := os.ReadFile(strings.TrimSuffix(f, ".wav") + ".json")
		if json.Unmarshal(b, &r); r.Engine != "gigaam" {
			continue
		}
		wav, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		pcm := wav[44:]
		slots <- true
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			got := run{Wav: f}
			id := (<-post("/api/dictation", map[string]any{}))["body"].(map[string]any)["id"].(string)
			t0 := time.Now()
			var tmu sync.Mutex
			var answers sync.WaitGroup
			const step = bytesPerSec * 15 / 100
			for at := 0; at < len(pcm); at += step {
				to := min(at+step, len(pcm))
				time.Sleep(time.Until(t0.Add(time.Duration(float64(to) / bytesPerSec / speed * 1e9))))
				ch := post("/api/dictation/"+id, map[string]any{"offset": at, "audio": base64.StdEncoding.EncodeToString(pcm[at:to])})
				answers.Add(1)
				go func() {
					defer answers.Done()
					m := <-ch
					text, _ := m["body"].(map[string]any)["text"].(string)
					tmu.Lock()
					defer tmu.Unlock()
					if n := len(got.Texts); n == 0 || got.Texts[n-1].Text != text {
						got.Texts = append(got.Texts, shown{time.Since(t0).Seconds(), text})
					}
				}()
			}
			stop := time.Now()
			m := <-post("/api/dictation/"+id, map[string]any{"offset": len(pcm), "audio": "", "final": true})
			got.Wait = time.Since(stop).Seconds()
			answers.Wait()
			text, _ := m["body"].(map[string]any)["text"].(string)
			got.Texts = append(got.Texts, shown{time.Since(t0).Seconds(), text})
			got.Same = text == r.Text
			mu.Lock()
			defer mu.Unlock()
			runs = append(runs, got)
			if !got.Same {
				t.Errorf("%s (%.0f s)\n was %s\n now %s", filepath.Base(f), r.Seconds, r.Text, text)
			}
		}()
	}
	wg.Wait()
	same, wait := 0, 0.0
	for _, r := range runs {
		if r.Same {
			same++
		}
		wait += r.Wait / float64(len(runs))
	}
	t.Logf("%d of %d the same; the final text %.2f s after Stop on average", same, len(runs), wait)
	if out := os.Getenv("LUNOKOD_DICT_OUT"); out != "" {
		b, _ := json.MarshalIndent(runs, "", " ")
		os.WriteFile(out, b, 0o600)
	}
}
