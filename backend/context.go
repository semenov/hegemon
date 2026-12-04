package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// Context windows Claude reported, by model, so a chat on that model knows its window before
// its own first answer.
var (
	windowsMu sync.Mutex
	windows   = map[string]int{}
)

func learnWindow(model string, w int) {
	if model == "" || w <= 0 {
		return
	}
	windowsMu.Lock()
	windows[model] = w
	windowsMu.Unlock()
}

func knownWindow(model string) int {
	windowsMu.Lock()
	defer windowsMu.Unlock()
	return windows[model]
}

// transcriptContext reads how full the context was at the last answer in Claude's own
// transcript of the session (~/.claude/projects/<project>/<session>.jsonl), or 0.
func transcriptContext(session string) int {
	files, _ := filepath.Glob(filepath.Join(homeDir, ".claude", "projects", "*", session+".jsonl"))
	if len(files) == 0 {
		return 0
	}
	f, err := os.Open(files[0])
	if err != nil {
		return 0
	}
	defer f.Close()
	// The end is enough: the last answer is there.
	if info, err := f.Stat(); err == nil && info.Size() > 4<<20 {
		f.Seek(-4<<20, io.SeekEnd)
	}
	tokens := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.Contains(line, []byte(`"usage"`)) {
			continue
		}
		var e struct {
			Type        string      `json:"type"`
			IsSidechain bool        `json:"isSidechain"`
			Message     *apiMessage `json:"message"`
		}
		if json.Unmarshal(line, &e) != nil || e.Type != "assistant" || e.IsSidechain || e.Message == nil || e.Message.Usage == nil {
			continue
		}
		if n := e.Message.Usage.context(); n > 0 {
			tokens = n
		}
	}
	return tokens
}
