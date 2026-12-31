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
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

// Files to the phone: an answer links a file on the Mac, [name](path), and the phone opens it.
// The other way round from files.go: here the Mac encrypts the file with a key of its own,
// uploads it to the relay's file store and gives the phone the key and tokens to fetch it and
// then delete it. Only paths the answer itself links are sent, or a task's text or report.

// answerLinks lists the targets of the links (and pictures) in an answer's text.
func answerLinks(text string) []string {
	var out []string
	for {
		_, rest, more := strings.Cut(text, "](")
		if !more {
			return out
		}
		if src, _, ok := linkTarget(rest); ok {
			out = append(out, src)
		}
		text = rest
	}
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
	it := c.find(itemID)
	var text string
	if it != nil && (it.Kind == "text" || it.Kind == "tool") {
		text = it.Text + "\n" + it.Result
	}
	dir, sent := c.projectDir(), c.sentFile(it, src)
	c.mu.Unlock()
	if sent != "" {
		return passFile(sent)
	}
	if !links(text, src) {
		return 404, errBody("This file isn't linked in the answer")
	}
	return passFile(linkedFile(src, dir))
}

// links: the text has a link to src.
func links(text, src string) bool {
	return slices.ContainsFunc(answerLinks(text), func(s string) bool { return sameLink(s, src) })
}

// sendTaskFile answers GET /api/tasks/:id/file?src=: a file linked in the task's text, report or question, from
// the store, so for a task finished long ago too.
func sendTaskFile(id, src string) (int, any) {
	t, ok := storedByID(id)
	if !ok {
		return 404, errBody("No such task")
	}
	if !links(strings.Join(t.shown(), "\n"), src) {
		return 404, errBody("This file isn't linked in the task's report")
	}
	return passFile(reportFile(src, folderOf(t.Project), t.Key))
}

func storedByID(id string) (storedTask, bool) {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	if s := taskStore.byID[id]; s != nil {
		return *s, true
	}
	return storedTask{}, false
}

// shown is what the task's page shows as Markdown, with its links and pictures: the question, the report, and
// the text if an agent wrote it.
func (t *storedTask) shown() []string {
	out := []string{t.Skipped, t.Result}
	if t.isMarkdown() {
		out = append(out, t.Text)
	}
	return out
}

// isMarkdown: Claude or Codex wrote the task's text, so the app shows it as Markdown, with its links (as
// Todo.isMarkdown there). The user's own is shown as typed.
func (t *storedTask) isMarkdown() bool {
	return t.By != "" || slices.ContainsFunc(t.Events, func(e TaskEvent) bool { return e.Kind == evEdited })
}

// folderOf is the folder of a project by its folderKey.
func folderOf(key string) string {
	if name, idea := strings.CutPrefix(key, "idea/"); idea {
		return filepath.Join(conf().SketchesDir, name)
	}
	return dirOf(key)
}

// reportFile is the file a report's link means. A task may have worked in a copy of the project
// (copies.go), which another has by now: a path in it is the same file in the project's folder, unless
// the copy is still on the task's branch. A relative one is the project's, and what isn't there yet is
// looked for in that copy.
func reportFile(src, main, branch string) string {
	path := linkedFile(src, main)
	there := func(p string) bool { _, err := os.Stat(p); return err == nil }
	for _, n := range copyNumbers(main) {
		dir := copyDir(main, n)
		if rel, in := strings.CutPrefix(path, dir+"/"); in {
			if own := filepath.Join(main, rel); there(own) && !(gitBranch(dir) == branch && there(path)) {
				return own
			}
			return path
		}
	}
	if rel, in := strings.CutPrefix(path, main+"/"); in && !there(path) {
		for _, n := range copyNumbers(main) {
			if dir := copyDir(main, n); there(filepath.Join(dir, rel)) && gitBranch(dir) == branch {
				return filepath.Join(dir, rel)
			}
		}
	}
	return path
}

// passFile puts the file in the relay's store for the phone.
func passFile(path string) (int, any) {
	path = nowAt(path)
	st, err := os.Stat(path)
	switch {
	case err != nil:
		return 404, errBody("There's no file at " + path)
	case st.IsDir():
		return 400, errBody(filepath.Base(path) + " is a folder")
	case st.Size() > maxFile:
		return 413, errBody(tooBigFile(filepath.Base(path), st.Size()))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 500, errBody(err.Error())
	}
	real, _ := filepath.EvalSymlinks(path)
	return 200, fileToPass{filepath.Base(path), data, holdsKeys(path) || holdsKeys(real)}
}

func passData(name string, data []byte) (int, any) {
	return 200, fileToPass{name: name, data: data}
}

// fileToPass is an answer that's a file: which way it goes, the request says (callAPI's caller).
type fileToPass struct {
	name string
	data []byte
	keys bool // it may hold some: not for a browser
}

func (f fileToPass) pass(here string) (int, any) {
	ref, err := uploadBlob(f.data, here)
	if err != nil {
		return 502, errBody("Couldn't pass the file on: " + err.Error())
	}
	ref["name"] = f.name
	ref["size"] = len(f.data)
	return 200, ref
}

func tooBigFile(name string, size int64) string {
	return fmt.Sprintf("%s is %s: files up to %d MB", name, humanSize(size), maxFile>>20)
}

// uploadBlob puts data, encrypted, in the relay's file store, or keeps it here for a device that's connected directly, and returns what the
// phone needs to fetch, decrypt and delete it.
func uploadBlob(data []byte, here string) (map[string]any, error) {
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
	if here != "" {
		url, word, err := passHere(here, sealed)
		if err != nil {
			return nil, err
		}
		return map[string]any{"url": url, "key": base64.StdEncoding.EncodeToString(key), "token": word, "del_token": word}, nil
	}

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

// sameLink compares link targets as written and as the phone's URL gives them back (%20). A path may have a % of its own, which is no code.
func sameLink(a, b string) bool {
	plain := func(s string) string {
		if u, err := url.PathUnescape(s); err == nil {
			return u
		}
		return s
	}
	return a == b || plain(a) == plain(b)
}
