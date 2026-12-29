package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// The name of a new project's folder, made from the start of its first message: POST /v1/computer/name {"text"} → {"name"}.
// Only servers up to 0.1.1 ask: since then the person's own agent does it, on their computer (backend/naming.go), and nothing of a
// chat comes here. Once nobody has those any more, this goes, with OPENROUTER_KEY; without it they make a name up, purple-unicorn.
//
// This is the only thing said in a chat that this server sees in the clear. So: no more of it than a name needs, only while it's
// being answered, never in a file or in the log, the name neither. OpenRouter is told to use only providers that don't
// keep it for training.
//
// It's no way to a model: the request is ours, and what comes back is cut to a folder's name.

const (
	maxNameText = 600 // characters, as those servers send
	maxNameBody = 8 << 10
	nameModel   = "~deepseek/deepseek-flash-latest"
	nameTimeout = 5 * time.Second // the computer waits a little longer, then makes a name up
)

const namePrompt = `You name folders for chats with an AI assistant. Given the user's first message (in any language), answer with a short name for what the chat is about: 1 to 3 English words, lowercase, joined with hyphens, like a project folder. Concrete and specific, no filler words like "help", "question", "idea", "chat".

Examples: "Как выбрать велосипед для города?" → city-bike-choice; "My Bluetooth keyboard keeps disconnecting" → bluetooth-keyboard; "Write a script that renames my photos by date" → photo-renamer.

Answer with the name only.`

// Nobody begins so many projects; anybody can make up a key, so the last one is what a day can cost at most (some 20 cents).
var (
	nameMacRate = rate{20, 3 * time.Minute}
	nameNetRate = rate{40, 2 * time.Minute}
	nameAllRate = rate{200, 10 * time.Second}
)

type namer struct {
	key    string // OpenRouter's; "": no names from here
	url    string
	client *http.Client
	limits limits
}

// loadNamer takes the key from the environment, where `homebase env set --prod` puts it. OPENROUTER_URL is a stand-in's.
func loadNamer() namer {
	url := os.Getenv("OPENROUTER_URL")
	if url == "" {
		url = "https://openrouter.ai/api/v1/"
	}
	return namer{key: os.Getenv("OPENROUTER_KEY"), url: url, client: &http.Client{Timeout: nameTimeout}}
}

// nameProject answers a computer that is connected here now: it proved its key, and was let in.
func (rl *relay) nameProject(w http.ResponseWriter, r *http.Request) {
	mac, body, ok := signedBody(w, r, computerCtx, "name", maxNameBody)
	if !ok {
		return
	}
	rl.mu.Lock()
	here := rl.macs[mac] != nil
	rl.mu.Unlock()
	if !here || !rl.accounts.mayConnect(mac) {
		fail(w, http.StatusForbidden, errors.New("connect first"))
		return
	}
	var q struct{ Text string }
	if json.Unmarshal(body, &q) != nil {
		fail(w, http.StatusBadRequest, errors.New("bad request"))
		return
	}
	q.Text = strings.TrimSpace(q.Text)
	if q.Text == "" || utf8.RuneCountInString(q.Text) > maxNameText {
		fail(w, http.StatusBadRequest, fmt.Errorf("1 to %d characters", maxNameText))
		return
	}
	if rl.names.key == "" {
		fail(w, http.StatusServiceUnavailable, errors.New("no names from here"))
		return
	}
	if who := rl.names.limits.use(limit{"this computer", "mac " + mac, nameMacRate},
		limit{"this network", "net " + clientAddress(r), nameNetRate}, limit{"all", "all", nameAllRate}); who != "" {
		log.Printf("name for mac %s…: over the limit (%s)", mac[:8], who)
		tooMany(w, who)
		return
	}
	start := time.Now()
	name, cost, err := rl.names.ask(r.Context(), q.Text)
	if err != nil {
		log.Printf("name for mac %s…: %v", mac[:8], err)
		fail(w, http.StatusBadGateway, errors.New("no name"))
		return
	}
	log.Printf("name for mac %s…: made (%.1f s, $%.6f)", mac[:8], time.Since(start).Seconds(), cost)
	answer(w, map[string]string{"name": name})
}

// ask has the model name it. Its errors go to the log, so they carry nothing of what was sent or answered.
func (n *namer) ask(ctx context.Context, text string) (name string, cost float64, err error) {
	body, _ := json.Marshal(map[string]any{
		"model": nameModel,
		"messages": []map[string]string{
			{"role": "system", "content": namePrompt},
			{"role": "user", "content": text},
		},
		"temperature": 0,
		"max_tokens":  30,
		"reasoning":   map[string]bool{"enabled": false},
		"usage":       map[string]bool{"include": true},
		"provider":    map[string]string{"data_collection": "deny"},
	})
	req, err := http.NewRequestWithContext(ctx, "POST", n.url+"chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, errors.New("bad OPENROUTER_URL")
	}
	req.Header.Set("Authorization", "Bearer "+n.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Title", "Hegemon")
	resp, err := n.client.Do(req)
	if err != nil {
		return "", 0, errors.New("OpenRouter doesn't answer")
	}
	defer resp.Body.Close()
	var out struct {
		Choices []struct{ Message struct{ Content string } }
		Usage   struct{ Cost float64 }
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out)
	if err != nil || resp.StatusCode != http.StatusOK || len(out.Choices) == 0 {
		return "", 0, fmt.Errorf("OpenRouter: status %d, no answer in it", resp.StatusCode)
	}
	if name = folderName(out.Choices[0].Message.Content); name == "" {
		return "", out.Usage.Cost, errors.New("the model's answer is no name")
	}
	return name, out.Usage.Cost, nil
}

var notInFolder = regexp.MustCompile(`[^a-z0-9]+`)

// folderName makes the model's answer a folder's name: its first line in lowercase letters, digits and single hyphens, at
// most 40 characters, cut at a hyphen. The computer does the same with what it gets (cleanName in backend/names.go).
func folderName(s string) string {
	s, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(s)), "\n")
	s = strings.Trim(notInFolder.ReplaceAllString(s, "-"), "-")
	if len(s) > 40 {
		if i := strings.LastIndexByte(s[:41], '-'); i > 0 {
			return s[:i]
		}
		return s[:40]
	}
	return s
}
