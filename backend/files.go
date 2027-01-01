package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/chacha20poly1305"
)

// Files from the phone. They don't fit the relay's 4 MB frames, so they go around them through
// the relay's file store (relay/blobs.go): the phone asks for an upload (POST /api/uploads) and
// gets a token signed with this Mac's key, encrypts the file with a key of its own, uploads the
// ciphertext, and sends the message with the blob's ID and the key. Here the file is fetched,
// decrypted, saved beside the chat and deleted from the relay; Claude gets its path.

const (
	maxFile      = 200 << 20
	blobCtx      = "tower-blob-v1"
	uploadWithin = 30 * time.Minute
)

type fileIn struct {
	Blob string `json:"blob"`
	Key  string `json:"key"` // ChaCha20-Poly1305 key, base64; the blob is nonce ‖ ciphertext ‖ tag
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// FileRef is an attached file as the chat shows it.
type FileRef struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func filesDir(chatID string) string { return filepath.Join(stateDir, "files", safeName(chatID)) }

func relayHTTP() string {
	r := strings.TrimSuffix(conf().Relay, "/")
	r = strings.Replace(r, "wss://", "https://", 1)
	return strings.Replace(r, "ws://", "http://", 1)
}

// signToken signs what the relay is asked for: this computer's ID and key go in with it (relay/blobs.go: openToken).
func signToken(id *identity, context string, claims map[string]any) string {
	claims["mac"], claims["key"] = id.macID(), base64.StdEncoding.EncodeToString(id.SignKey.Public().(ed25519.PublicKey))
	payload, _ := json.Marshal(claims)
	sig := ed25519.Sign(id.SignKey, append([]byte(context), payload...))
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// blobToken is a token for one call on one blob (relay/blobs.go checks it).
func blobToken(id *identity, blob, op string, size int64, valid time.Duration) string {
	return signToken(id, blobCtx, map[string]any{"blob": blob, "op": op, "size": size, "exp": time.Now().Add(valid).Unix()})
}

// newUpload: POST /api/uploads {"size": n} → where and with what token to upload n bytes of
// plaintext (the ciphertext is 28 bytes longer).
func newUpload(body json.RawMessage, here string) (int, any) {
	var in struct {
		Size int64 `json:"size"`
	}
	if json.Unmarshal(body, &in) != nil || in.Size < 0 {
		return 400, errBody("bad request")
	}
	if in.Size > maxFile {
		return 413, errBody(fmt.Sprintf("Files up to %d MB", maxFile>>20))
	}
	if here != "" {
		return 200, uploadHere(here, in.Size)
	}
	id, err := loadIdentity()
	if err != nil {
		return 500, errBody(err.Error())
	}
	b := make([]byte, 16)
	rand.Read(b)
	blob := hex.EncodeToString(b)
	return 200, map[string]string{
		"id":    blob,
		"url":   relayHTTP() + "/v1/blobs/" + blob,
		"token": blobToken(id, blob, "put", in.Size+64, uploadWithin),
	}
}

// blobClient brings files to the relay and from it, each over a connection of its own: one kept from before may have died with the network
// without a word, and a file asked for over it held its chat for five minutes.
var blobClient = &http.Client{Transport: func() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DisableKeepAlives = true
	t.ResponseHeaderTimeout = time.Minute
	return t
}()}

// fetchFiles gets a message's files from the relay into dir and returns their paths.
func fetchFiles(dir string, files []fileIn) ([]string, error) {
	id, err := loadIdentity()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	var paths []string
	used := map[string]bool{}
	for _, f := range files {
		p, err := fetchFile(id, dir, f, used)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		paths = append(paths, p)
	}
	return paths, nil
}

func fetchFile(id *identity, dir string, f fileIn, used map[string]bool) (string, error) {
	key, err := base64.StdEncoding.DecodeString(f.Key)
	if err != nil || len(key) != chacha20poly1305.KeySize || len(f.Blob) != 32 {
		return "", errors.New("bad file reference")
	}
	sealed := takePassed(f.Blob)
	here := sealed != nil
	url := relayHTTP() + "/v1/blobs/" + f.Blob
	if !here {
		if sealed, err = fetchSealed(id, url, f.Blob); err != nil {
			return "", err
		}
	}
	aead, _ := chacha20poly1305.New(key)
	if len(sealed) < aead.NonceSize()+aead.Overhead() {
		return "", errors.New("the file is cut short")
	}
	plain, err := aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], nil)
	if err != nil {
		return "", errors.New("the file doesn't decrypt")
	}
	name := fileName(f.Name)
	for n := 2; used[name]; n++ {
		ext := filepath.Ext(fileName(f.Name))
		name = strings.TrimSuffix(fileName(f.Name), ext) + fmt.Sprintf(" %d", n) + ext
	}
	used[name] = true
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, plain, 0o600); err != nil {
		return "", err
	}
	if here {
		dropFile(f.Blob)
		return p, nil
	}
	// Fetched: the relay can drop it now (else it goes in an hour).
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "DELETE", url, nil)
		req.Header.Set("Authorization", "Bearer "+blobToken(id, f.Blob, "del", 0, 10*time.Minute))
		if resp, err := blobClient.Do(req); err == nil {
			resp.Body.Close()
		} else {
			log.Printf("files: deleting %s… from the relay: %v", f.Blob[:8], err)
		}
	}()
	return p, nil
}

// fetchSealed gets a file, still encrypted, from the relay's store.
func fetchSealed(id *identity, url, blob string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+blobToken(id, blob, "get", 0, 10*time.Minute))
	resp, err := blobClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("the relay answered %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxFile+1024))
}

// fileName keeps the name the phone gave as far as it is a plain file name.
func fileName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == 0 || r < ' ' {
			return '_'
		}
		return r
	}, filepath.Base(s))
	s = strings.TrimLeft(s, ".")
	for len(s) > 120 {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	if s == "" {
		s = "file"
	}
	return s
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

// filesNote tells Claude where the files are.
func filesNote(paths []string, files []fileIn) string {
	var b strings.Builder
	b.WriteString("Files I attached, saved on this " + computer + ":\n")
	for i, p := range paths {
		fmt.Fprintf(&b, "- %s (%s)\n", p, humanSize(files[i].Size))
	}
	return b.String()
}
