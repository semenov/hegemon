package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Pictures in Claude's answers: markdown images, ![alt](path), where the path is a file on the
// Mac (absolute, ~/..., or relative to the project). The phone asks for one by its item and
// path; the Mac copies it beside the chat the first time (and when the answer is done), so the
// picture stays in the history even if the file changes or goes away.

var imageOpens = regexp.MustCompile(`!\[[^\]]*\]\(`)

// answerPictures lists the picture paths in an answer's text, skipping remote ones.
func answerPictures(text string) []string {
	var out []string
	for _, m := range imageOpens.FindAllStringIndex(text, -1) {
		src, _, ok := linkTarget(text[m[1]:])
		if !ok || strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "data:") {
			continue
		}
		out = append(out, src)
	}
	return out
}

func answerPicturePath(chatID, itemID, src string) string {
	h := sha256.Sum256([]byte(itemID + "\n" + src))
	return filepath.Join(imagesDir(chatID), fmt.Sprintf("a-%x", h[:12]))
}

// resolvePicture turns an answer's path into a file on the Mac.
func resolvePicture(src, projectDir string) string {
	if strings.HasPrefix(src, "file://") {
		if u, err := url.Parse(src); err == nil {
			src = u.Path
		}
	} else if s, err := url.PathUnescape(src); err == nil {
		src = s // %20 for spaces
	}
	src = expandHome(src)
	if !filepath.IsAbs(src) {
		src = filepath.Join(projectDir, src)
	}
	return filepath.Clean(src)
}

// maxPicture keeps a picture, base64 in a reply, well inside the relay's 4 MB frames.
const maxPicture = 2_500_000

// preparePicture reads a picture for the phone: as it is when the phone can show it and it's
// small enough, else as a JPEG at most 4096 pixels on a side (toJPEG: HEIC, TIFF and the rest).
func preparePicture(path string) ([]byte, error) {
	path = nowAt(path)
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("There's no picture at %s", path)
	}
	if st.Size() > 200<<20 {
		return nil, fmt.Errorf("%s is too big", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	switch http.DetectContentType(data) {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		if len(data) <= maxPicture {
			return data, nil
		}
	}
	tmp, err := os.CreateTemp("", "lunokod-picture-*.jpg")
	if err != nil {
		return nil, err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	sides := []int{2560, 1600}
	if size, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil { // a long sheet stays readable; and nothing is blown up
		long := max(size.Width, size.Height)
		sides = []int{min(4096, long), min(2560, long), min(1600, long)}
	}
	for _, side := range sides {
		if err := toJPEG(path, tmp.Name(), strconv.Itoa(side)); err != nil {
			return nil, fmt.Errorf("%s isn't a picture the "+computer+" can read (%w)", filepath.Base(path), err)
		}
		if data, err = os.ReadFile(tmp.Name()); err == nil && len(data) <= maxPicture {
			return data, nil
		}
	}
	return nil, fmt.Errorf("%s is too big", filepath.Base(path))
}

// keepAnswerPictures copies a finished answer's pictures beside the chat. Run outside c.mu.
func keepAnswerPictures(chatID, itemID, text, projectDir string) {
	for _, src := range answerPictures(text) {
		dst := answerPicturePath(chatID, itemID, src)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		data, err := preparePicture(resolvePicture(src, projectDir))
		if err != nil {
			continue // the phone asks again and shows why
		}
		savePicture(chatID, dst, data)
	}
}

func savePicture(chatID, dst string, data []byte) {
	if err := os.MkdirAll(imagesDir(chatID), 0o700); err != nil {
		log.Printf("chat %s: pictures: %v", chatID[:8], err)
		return
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		log.Printf("chat %s: pictures: %v", chatID[:8], err)
	}
}

// answerPicture answers GET /api/chats/:id/picture?item=&src=. Only paths that the answer
// itself names are read.
func answerPicture(chatID, itemID, src string) (int, any) {
	c := getChat(chatID)
	if c == nil {
		return 404, errBody("no such chat")
	}
	c.mu.Lock()
	it := c.find(itemID)
	var text string
	if it != nil && it.Kind == "text" {
		text = it.Text
	}
	dir := c.projectDir()
	c.mu.Unlock()
	all := answerPictures(text)
	i := slices.IndexFunc(all, func(s string) bool { return sameLink(s, src) })
	if i < 0 {
		return 404, errBody("This picture isn't in the answer")
	}
	src = all[i] // as it's written: it's kept by that
	dst := answerPicturePath(chatID, itemID, src)
	data, err := os.ReadFile(dst)
	if err != nil {
		if data, err = preparePicture(resolvePicture(src, dir)); err != nil {
			return 404, errBody(err.Error())
		}
		savePicture(chatID, dst, data)
	}
	return 200, pictureBody(data)
}

// Pictures in a task's text, question or report are kept too, in a folder of the task's own: it may have made
// them in a copy of the project, which goes to the next task, or in a temporary folder.
func taskPictures(id string) string { return "task-" + id }

// taskPicturePath goes by the text around it as well: the next question may show a new picture at the same path.
func taskPicturePath(id, text, src string) string {
	return answerPicturePath(taskPictures(id), text, src)
}

var keeping sync.WaitGroup // those at it now: the tests wait for them

// keepTaskPictures copies what the task shows now. Run outside taskStore.
func keepTaskPictures(t storedTask) {
	for _, text := range t.shown() {
		for _, src := range answerPictures(text) {
			dst := taskPicturePath(t.ID, text, src)
			if isFile(dst) {
				continue
			}
			if data, err := preparePicture(reportFile(src, folderOf(t.Project), t.Key)); err == nil {
				savePicture(taskPictures(t.ID), dst, data)
			}
		}
	}
}

// sendTaskPicture answers GET /api/tasks/:id/picture?src=, for a task finished long ago too. Only paths that the
// task itself shows are read.
func sendTaskPicture(id, src string) (int, any) {
	t, ok := storedByID(id)
	if !ok {
		return 404, errBody("No such task")
	}
	for _, text := range t.shown() {
		for _, s := range answerPictures(text) {
			if !sameLink(s, src) {
				continue
			}
			dst := taskPicturePath(id, text, s)
			data, err := os.ReadFile(dst)
			if err != nil {
				if data, err = preparePicture(reportFile(s, folderOf(t.Project), t.Key)); err != nil {
					return 404, errBody(err.Error())
				}
				savePicture(taskPictures(id), dst, data)
			}
			return 200, pictureBody(data)
		}
	}
	return 404, errBody("This picture isn't in the task")
}

func pictureBody(data []byte) map[string]string {
	return map[string]string{"data": base64.StdEncoding.EncodeToString(data), "media_type": http.DetectContentType(data)}
}

// resultImages picks the pictures out of a tool's result (Read of a picture, screenshots).
func resultImages(raw []byte) [][]byte {
	var parts []struct {
		Type   string `json:"type"`
		Source struct {
			Type string `json:"type"`
			Data string `json:"data"`
		} `json:"source"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return nil
	}
	var out [][]byte
	for _, p := range parts {
		if p.Type != "image" || p.Source.Type != "base64" {
			continue
		}
		if data, err := base64.StdEncoding.DecodeString(p.Source.Data); err == nil {
			out = append(out, data)
		}
	}
	return out
}

// showPicture has the card of a step that read or made a picture show it: Claude's result has it in it, the
// others' name only the file. Caller holds c.mu.
func (c *Chat) showPicture(it *Item) {
	if it.Pictures > 0 || it.State != "done" || it.Tool != "Read" && it.Tool != "Write" {
		return
	}
	var in struct {
		Path string `json:"file_path"`
	}
	json.Unmarshal(it.Input, &in)
	if !slices.Contains([]string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".heic"}, strings.ToLower(filepath.Ext(in.Path))) {
		return
	}
	chat, id, dir := c.meta.ID, it.ID, c.projectDir()
	go func() {
		data, err := preparePicture(absIn(in.Path, dir))
		if err != nil {
			return
		}
		savePictures(chat, id, [][]byte{data})
		c.mu.Lock()
		defer c.mu.Unlock()
		if it := c.item(id); it != nil {
			cp := *it
			cp.Pictures = 1
			c.put(&cp)
			c.scheduleSave()
		}
	}()
}

// savePictures keeps a tool result's pictures as images/<chat>/<item>-<n>.
func savePictures(chatID, itemID string, pics [][]byte) {
	for n, data := range pics {
		savePicture(chatID, imagePath(chatID, itemID, n), data)
	}
}
