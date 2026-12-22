package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func piece(t *testing.T, id string, from int, pcm []byte, final bool) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"offset": from, "audio": base64.StdEncoding.EncodeToString(pcm), "final": final})
	st, r := dictationPiece(id, body)
	if st != 200 {
		t.Fatal(st, r)
	}
	return r.(map[string]any)["text"].(string)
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

// Pieces that overtook each other reach the model in order, all of them.
func TestLiveOrder(t *testing.T) {
	pcm := tone(2*bytesPerSec, 3000)
	for i := 0; i < len(pcm)/2; i += 100 { // no two places alike
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(i/100))
	}
	l := &liveText{}
	d := &dictation{live: l}
	d.idle = sync.NewCond(&d.mu)
	var got []byte
	done := make(chan error, 1)
	go func() {
		done <- d.sendLive(l, func(b []byte) error { got = append(got, b...); return nil }, func() error { return nil })
	}()
	h := bytesPerSec / 2
	d.pcm = make([]byte, len(pcm))
	for _, i := range []int{0, 2, 1, 3} {
		d.mu.Lock()
		copy(d.pcm[i*h:], pcm[i*h:(i+1)*h])
		d.received(i*h, (i+1)*h)
		l.final = i == 3
		d.idle.Broadcast()
		d.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("never finished")
	}
	if !bytes.Equal(got, pcm) {
		t.Fatalf("%d bytes, want %d, or out of order", len(got), len(pcm))
	}
}
