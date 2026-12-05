package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// Files to the phone: an answer links a file on the Mac, [name](path), and the phone opens it.
// The other way round from files.go: here the Mac encrypts the file with a key of its own,
// uploads it to the relay's file store and gives the phone the key and tokens to fetch it and
// then delete it. Only paths the answer itself links are sent.

var linkRef = regexp.MustCompile(`\]\(\s*(?:<([^>]+)>|([^)\s]+))(?:\s+"[^"]*")?\s*\)`)

// answerLinks lists the targets of the links (and pictures) in an answer's text.
func answerLinks(text string) []string {
	var out []string
	for _, m := range linkRef.FindAllStringSubmatch(text, -1) {
		if src := m[1] + m[2]; src != "" {
			out = append(out, src)
		}
	}
	return out
}

var lineSuffix = regexp.MustCompile(`(#L\d+(-L?\d+)?|:\d+(-\d+)?(:\d+)?)$`)

// linkedFile is the file a link means: without a #L12 or :12 line, which the phone keeps.
func linkedFile(src, projectDir string) string {
	p := resolvePicture(lineSuffix.ReplaceAllString(src, ""), projectDir)
	if _, err := os.Stat(p); err != nil {
		if q := resolvePicture(src, projectDir); q != p {
			if _, err := os.Stat(q); err == nil {
				return q // a file whose name does end in :12
			}
		}
	}
	return p
}

// sendFile answers GET /api/chats/:id/file?item=&src=.
func sendFile(chatID, itemID, src string) (int, any) {
	c := getChat(chatID)
	if c == nil {
		return 404, errBody("no such chat")
	}
	c.mu.Lock()
	it := c.item(itemID)
	var text string
	if it != nil && (it.Kind == "text" || it.Kind == "tool") {
		text = it.Text + "\n" + it.Result
	}
	dir := c.projectDir()
	c.mu.Unlock()
	named := false
	for _, s := range answerLinks(text) {
		named = named || sameLink(s, src)
	}
	if !named {
		return 404, errBody("This file isn't linked in the answer")
	}
	path := linkedFile(src, dir)
	st, err := os.Stat(path)
	switch {
	case err != nil:
		return 404, errBody("There's no file at " + path)
	case st.IsDir():
		return 400, errBody(filepath.Base(path) + " is a folder")
	case st.Size() > maxFile:
		return 413, errBody(fmt.Sprintf("%s is %s: files up to %d MB", filepath.Base(path), humanSize(st.Size()), maxFile>>20))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 500, errBody(err.Error())
	}
	ref, err := uploadBlob(data)
	if err != nil {
		return 502, errBody("Couldn't pass the file on: " + err.Error())
	}
	ref["name"] = filepath.Base(path)
	ref["size"] = len(data)
	return 200, ref
}

// uploadBlob puts data, encrypted, in the relay's file store and returns what the phone needs
// to fetch, decrypt and delete it.
func uploadBlob(data []byte) (map[string]any, error) {
	id, err := loadIdentity()
	if err != nil {
		return nil, err
	}
	b := make([]byte, 16)
	rand.Read(b)
	blob := hex.EncodeToString(b)
	key := make([]byte, chacha20poly1305.KeySize)
	rand.Read(key)
	aead, _ := chacha20poly1305.New(key)
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	sealed := aead.Seal(nonce, nonce, data, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	blobURL := relayHTTP() + "/v1/blobs/" + blob
	req, _ := http.NewRequestWithContext(ctx, "PUT", blobURL, bytes.NewReader(sealed))
	req.ContentLength = int64(len(sealed))
	req.Header.Set("Authorization", "Bearer "+blobToken(id, blob, "put", int64(len(sealed)), 10*time.Minute))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("the relay answered %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return map[string]any{
		"url":       blobURL,
		"key":       base64.StdEncoding.EncodeToString(key),
		"token":     blobToken(id, blob, "get", 0, 30*time.Minute),
		"del_token": blobToken(id, blob, "del", 0, 30*time.Minute),
	}, nil
}

// sameLink compares link targets as written and as the phone's URL gives them back (%20).
func sameLink(a, b string) bool {
	if a == b {
		return true
	}
	ua, err1 := url.PathUnescape(a)
	ub, err2 := url.PathUnescape(b)
	return err1 == nil && err2 == nil && ua == ub
}
