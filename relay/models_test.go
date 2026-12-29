package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestModel(t *testing.T) {
	was := modelIdle
	modelIdle = 200 * time.Millisecond
	defer func() { modelIdle = was }()
	dir := t.TempDir()
	rl, err := newRelay(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rl.routes())
	defer srv.Close()
	os.MkdirAll(filepath.Join(dir, "models", "m-1", "a.mlmodelc", "weights"), 0o700)
	os.WriteFile(filepath.Join(dir, "models", "m-1", "a.mlmodelc", "weights", "weight.bin"), []byte("0123456789"), 0o600)
	os.WriteFile(filepath.Join(dir, "secret"), []byte("no"), 0o600)
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	pub := key.Public().(ed25519.PublicKey)
	token := func(context string, valid time.Duration) string {
		b, _ := json.Marshal(modelToken{macID(pub), base64.StdEncoding.EncodeToString(pub), time.Now().Add(valid).Unix()})
		return base64.RawURLEncoding.EncodeToString(b) + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, append([]byte(context), b...)))
	}
	get := func(path, token, piece string) (int, string) {
		t.Helper()
		r, _ := http.NewRequest("GET", srv.URL+"/v1/model/"+path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		if piece != "" {
			r.Header.Set("Range", piece)
		}
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	file, good := "m-1/a.mlmodelc/weights/weight.bin", token(modelCtx, time.Hour)
	if st, b := get(file, good, ""); st != 403 || !strings.Contains(b, "connected") {
		t.Errorf("a stranger's key: %d %s", st, b)
	}
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	mac, _ := signIn(t, ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), key, key)
	defer mac.conn.CloseNow()
	if st, b := get(file, good, ""); st != 200 || b != "0123456789" {
		t.Errorf("whole: %d %s", st, b)
	}
	time.Sleep(2 * modelIdle) // the same connection, after the time the first answer had
	if st, b := get(file, good, "bytes=4-7"); st != 206 || b != "4567" {
		t.Errorf("a piece: %d %s", st, b)
	}
	for name, tok := range map[string]string{"none": "", "another call's": token(blobCtx, time.Hour), "old": token(modelCtx, -time.Hour), "for a year": token(modelCtx, 9000*time.Hour)} {
		if st, _ := get(file, tok, ""); st != 403 {
			t.Errorf("token %s: %d", name, st)
		}
	}
	for _, p := range []string{"m-1/none", "m-1/a.mlmodelc", "m-1/..%2f..%2fsecret", "%2e%2e/secret", "m-1/a.mlmodelc/%2e%2e/%2e%2e/%2e%2e/secret"} {
		if st, _ := get(p, good, ""); st != 404 {
			t.Errorf("%s: %d", p, st)
		}
	}
	mac.conn.CloseNow()
	for i := 0; i < 100 && rl.macCount.Load() > 0; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if st, _ := get(file, good, ""); st != 200 || rl.macCount.Load() != 0 {
		t.Errorf("after the computer fell asleep: %d", st)
	}
}
