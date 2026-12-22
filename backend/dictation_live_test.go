package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// fakeLive stands in for OpenAI: a word per message of audio; it drops the connection after
// `drop` of them (0: never).
func fakeLive(t *testing.T, drop int) (session *string, audio *[]byte) {
	session, audio = new(string), new([]byte)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(401)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		c.SetReadLimit(4 << 20)
		say := func(kind, field, text string) {
			b, _ := json.Marshal(map[string]string{"type": "conversation.item.input_audio_transcription." + kind, field: text})
			c.Write(r.Context(), websocket.MessageText, b)
		}
		for n := 0; ; {
			_, b, err := c.Read(r.Context())
			if err != nil {
				return
			}
			var e struct{ Type, Audio string }
			json.Unmarshal(b, &e)
			switch e.Type {
			case "session.update":
				*session = string(b)
			case "input_audio_buffer.append":
				a, _ := base64.StdEncoding.DecodeString(e.Audio)
				*audio = append(*audio, a...)
				say("delta", "delta", " word")
				if n++; n == drop {
					return
				}
			case "input_audio_buffer.commit":
				say("completed", "transcript", " The end.")
			}
		}
	}))
	oldURL, oldHome, oldState := liveURL, homeDir, stateDir
	liveURL, homeDir, stateDir = "ws"+strings.TrimPrefix(srv.URL, "http"), t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(homeDir, ".openai_token"), []byte("test-key\n"), 0o600)
	oldBy := conf().Dictation
	cfg.Dictation = "openai"
	t.Cleanup(func() { cfg.Dictation = oldBy; liveURL, homeDir, stateDir = oldURL, oldHome, oldState; srv.Close() })
	return
}

func piece(t *testing.T, id string, from int, pcm []byte, final bool) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"offset": from, "audio": base64.StdEncoding.EncodeToString(pcm), "final": final})
	st, r := dictationPiece(id, body)
	if st != 200 {
		t.Fatal(st, r)
	}
	return r.(map[string]any)["text"].(string)
}

// Pieces that overtook each other reach the model in order, all of them, at 24 kHz.
func TestLiveDictation(t *testing.T) {
	session, audio := fakeLive(t, 0)
	pcm := make([]byte, 2*bytesPerSec)
	for i := 0; i < len(pcm)/2; i++ {
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(int16(i/4)))
	}
	_, b := startDictation(nil)
	id := b.(map[string]string)["id"]
	h := bytesPerSec / 2
	piece(t, id, 0, pcm[:h], false)
	piece(t, id, 2*h, pcm[2*h:3*h], false)
	time.Sleep(100 * time.Millisecond)
	piece(t, id, h, pcm[h:2*h], false)
	time.Sleep(200 * time.Millisecond)
	if got := piece(t, id, 3*h, pcm[3*h:3*h+100], false); !strings.HasPrefix(got, "word") {
		t.Fatalf("nothing while speaking: %q", got)
	}
	if got := piece(t, id, 3*h+100, pcm[3*h+100:], true); got != "The end." {
		t.Fatalf("final %q", got)
	}
	if len(*audio) != len(pcm)*3/2 {
		t.Fatalf("%d bytes, want %d", len(*audio), len(pcm)*3/2)
	}
	r, wav := kept(t)
	if r.Engine != "openai" || r.Text != "The end." || r.Dropped || r.Seconds != 2 || r.OpenAISec != 2 || len(wav) != len(pcm)+44 {
		t.Fatalf("kept %+v, %d bytes", r, len(wav))
	}
	last := 0
	for i := 0; i < len(*audio); i += 2 {
		v := int(int16(binary.LittleEndian.Uint16((*audio)[i:])))
		if v < last || v > last+1 {
			t.Fatalf("a jump at %d: %d → %d", i, last, v)
		}
		last = v
	}
	if !strings.Contains(*session, liveModel) || !strings.Contains(*session, "make install") {
		t.Fatal(*session)
	}
}

// kept reads back the only dictation written down.
func kept(t *testing.T) (r dictationRecord, wav []byte) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dictationsDir(), "*", "*.json"))
	if len(files) != 1 {
		t.Fatalf("kept %v", files)
	}
	b, _ := os.ReadFile(files[0])
	json.Unmarshal(b, &r)
	wav, _ = os.ReadFile(strings.TrimSuffix(files[0], ".json") + ".wav")
	return
}

// A connection dropped mid-dictation: Whisper goes on, and what was shown stays meanwhile.
func TestLiveDrops(t *testing.T) {
	fakeLive(t, 2)
	_, b := startDictation(nil)
	id := b.(map[string]string)["id"]
	dictMu.Lock()
	d := dictations[id]
	dictMu.Unlock()
	for i := range 4 {
		body, _ := json.Marshal(map[string]any{"offset": i * 16000, "audio": base64.StdEncoding.EncodeToString(tone(16000, 3000))})
		if i < 2 {
			dictationPiece(id, body)
		}
		time.Sleep(100 * time.Millisecond)
	}
	stopDictation(id)
	if r, _ := kept(t); !r.Dropped || r.Engine != "whisper" || r.LiveText != "word word" || r.Error == "" || r.CostUSD <= 0 {
		t.Fatalf("kept %+v", r)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.live != nil || d.preview() != "word word" || len(d.pcm) != 32000 {
		t.Fatalf("live %v, %q, %d bytes", d.live, d.preview(), len(d.pcm))
	}
}

// Tests never reach the paid service by themselves.
func TestNoPay(t *testing.T) {
	t.Setenv("TOWER_DICT_OPENAI", "")
	if openaiKey() != "" {
		t.Fatal("a test would dictate through OpenAI")
	}
}
