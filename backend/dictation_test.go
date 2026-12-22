package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"
)

// TOWER_DICT_WAV=<16 kHz mono wav> go test -run TestDictation -v: streams it in half-second
// pieces in real time (as the phone does) and logs the text as it grows, then the final text.
// The real GigaAM, for free, and it must not fall back to Whisper. TOWER_DICT_OPENAI=1 sends it to
// OpenAI ($0.017 a minute); with TOWER_DICT_URL=ws://127.0.0.1:1 too it fails to connect there, for
// free, and Whisper takes over. The recording is kept in TOWER_STATE, or nowhere without it.
func TestDictation(t *testing.T) {
	path := os.Getenv("TOWER_DICT_WAV")
	if path == "" {
		t.Skip()
	}
	wav, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pcm := wav[44:]
	if u := os.Getenv("TOWER_DICT_URL"); u != "" {
		defer func(old string) { liveURL = old }(liveURL)
		liveURL = u
	}
	chat := os.Getenv("TOWER_DICT_CHAT") // a real chat, for its terms (read only)
	if chat != "" {
		loadChats()
		t.Logf("terms: %s", chatTerms(chat))
	}
	if os.Getenv("TOWER_STATE") == "" { // not among the user's own dictations
		defer func(old string) { stateDir = old }(stateDir)
		stateDir = t.TempDir()
	}
	defer func() {
		if p := gigaNow; p != nil {
			p.in.Close()
			<-p.dead
			gigaNow = nil
		}
	}()
	body0, _ := json.Marshal(map[string]string{"chat": chat})
	_, b := startDictation(body0)
	id := b.(map[string]string)["id"]
	dictMu.Lock()
	d := dictations[id]
	dictMu.Unlock()
	piece := bytesPerSec / 2
	speed := time.Duration(1) // TOWER_DICT_SPEED=4: a long one, sooner
	if n, _ := strconv.Atoi(os.Getenv("TOWER_DICT_SPEED")); n > 0 {
		speed = time.Duration(n)
	}
	t0 := time.Now()
	last := ""
	for off := 0; off < len(pcm); off += piece {
		end := min(off+piece, len(pcm))
		time.Sleep(time.Until(t0.Add(time.Duration(end) * time.Second / bytesPerSec / speed)))
		body, _ := json.Marshal(map[string]any{"offset": off, "audio": base64.StdEncoding.EncodeToString(pcm[off:end])})
		st, r := dictationPiece(id, body)
		if st != 200 {
			t.Fatal(st, r)
		}
		if txt := r.(map[string]any)["text"].(string); txt != last {
			t.Logf("%5.1fs audio %5.1fs: %s", time.Since(t0).Seconds(), float64(end)/bytesPerSec, txt)
			last = txt
		}
	}
	f := time.Now()
	body, _ := json.Marshal(map[string]any{"offset": len(pcm), "audio": "", "final": true})
	st, r := dictationPiece(id, body)
	if st != 200 {
		t.Fatal(st, r)
	}
	t.Logf("final after %.2fs: %s", time.Since(f).Seconds(), r.(map[string]any)["text"])
	d.mu.Lock()
	defer d.mu.Unlock()
	t.Logf("by %q", d.liveBy)
	if os.Getenv("TOWER_DICT_OPENAI") == "" && (d.liveBy != "gigaam" || d.liveErr != "") {
		t.Fatalf("not GigaAM's: %q %s", d.liveBy, d.liveErr)
	}
}
