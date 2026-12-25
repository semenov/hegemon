package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// The models Claude Code offers, with their names and descriptions (the user asked: the
// composer showed "Sonnet" until the first answer said "Sonnet 5.5", and the menu was four
// fixed choices without Fable). Claude Code gives the list in its answer to `initialize` on
// stream-json, as it does for the Agent SDK's supportedModels(); no model is called. Kept in
// models.json, asked again at startup and every 6 hours.

type modelInfo struct {
	Value       string `json:"value"`                 // what --model / set_model takes; "default" is no model
	Resolved    string `json:"resolvedModel"`         // claude-sonnet-5-5
	Name        string `json:"displayName"`           // Sonnet 5.5
	Description string `json:"description,omitempty"` // Most efficient for simpler tasks
	More        bool   `json:"overflow,omitempty"`    // older ones, under "More"
	Engine      string `json:"engine,omitempty"`      // "opencode" for OpenCode's models (opencode.go), "codex" for Codex's, "antigravity"
	// How hard it can think, from the least, and which it does when nobody chose, "" where that isn't known (effort.go).
	Levels []level `json:"levels,omitempty"`
	Level  string  `json:"level,omitempty"`
}

var (
	modelsMu   sync.Mutex
	modelsList []modelInfo
)

func modelsPath() string { return filepath.Join(stateDir, "models.json") }

func availableModels() []modelInfo {
	modelsMu.Lock()
	defer modelsMu.Unlock()
	if modelsList == nil {
		if data, err := os.ReadFile(modelsPath()); err == nil {
			json.Unmarshal(data, &modelsList)
		}
	}
	return modelsList
}

func modelsLoop() {
	for {
		if ms, err := fetchModels(); err != nil {
			log.Printf("models: %v", err)
		} else if len(ms) > 0 {
			modelsMu.Lock()
			modelsList = ms
			modelsMu.Unlock()
			data, _ := json.MarshalIndent(ms, "", "  ")
			os.WriteFile(modelsPath(), data, 0o644)
		}
		time.Sleep(6 * time.Hour)
	}
}

func fetchModels() ([]modelInfo, error) {
	var ms []modelInfo
	err := withClaude(func(ask func(request any) (json.RawMessage, error)) error {
		raw, err := ask(map[string]any{"subtype": "initialize"})
		if err != nil {
			return err
		}
		var r struct {
			Models []struct {
				modelInfo
				Levels []string `json:"supportedEffortLevels"`
			} `json:"models"`
		}
		json.Unmarshal(raw, &r)
		if r.Models == nil {
			return fmt.Errorf("claude gave no list")
		}
		for _, m := range r.Models {
			m.modelInfo.Levels = levelsOf(m.Levels)
			ms = append(ms, m.modelInfo)
		}
		// Which level each is on by itself, by the user's settings too, shows only once it's set.
		for i := range ms {
			if len(ms[i].Levels) == 0 {
				continue
			}
			model := any(ms[i].Value)
			if model == "default" {
				model = nil
			}
			if _, err := ask(map[string]any{"subtype": "set_model", "model": model}); err != nil {
				log.Printf("models: the usual effort: %v", err)
				return nil
			}
			raw, err := ask(map[string]any{"subtype": "get_settings"})
			if err != nil {
				log.Printf("models: the usual effort: %v", err)
				return nil
			}
			var s struct {
				Applied struct {
					Effort string `json:"effort"`
				} `json:"applied"`
			}
			json.Unmarshal(raw, &s)
			ms[i].Level = s.Applied.Effort
		}
		return nil
	})
	return ms, err
}

// askClaude asks Claude Code something about itself.
func askClaude(what string) (raw json.RawMessage, err error) {
	err = withClaude(func(ask func(request any) (json.RawMessage, error)) error {
		if what != "initialize" {
			if _, err := ask(map[string]any{"subtype": "initialize"}); err != nil {
				return err
			}
		}
		raw, err = ask(map[string]any{"subtype": what})
		return err
	})
	return raw, err
}

// withClaude starts Claude Code just for control requests, which call no model, and stops it.
func withClaude(talk func(ask func(request any) (json.RawMessage, error)) error) error {
	cmd := exec.Command(claudeBin(), "-p", "--input-format", "stream-json", "--output-format", "stream-json",
		"--verbose", "--no-session-persistence")
	cmd.Dir = os.TempDir()
	cmd.Env = cleanEnv()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		stdin.Close()
		cmd.Process.Kill()
		cmd.Wait()
	}()
	type reply struct {
		id  string
		raw json.RawMessage
	}
	replies := make(chan reply, 8)
	go func() {
		defer close(replies)
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			var line struct {
				Type     string `json:"type"`
				Response struct {
					RequestID string          `json:"request_id"`
					Response  json.RawMessage `json:"response"`
				} `json:"response"`
			}
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Type == "control_response" {
				replies <- reply{line.Response.RequestID, line.Response.Response}
			}
		}
	}()
	n := 0
	return talk(func(request any) (json.RawMessage, error) {
		n++
		id := fmt.Sprintf("asked-%d", n)
		data, _ := json.Marshal(map[string]any{"type": "control_request", "request_id": id, "request": request})
		fmt.Fprintf(stdin, "%s\n", data)
		late := time.After(30 * time.Second)
		for {
			select {
			case r, ok := <-replies:
				if !ok || r.id == id && r.raw == nil {
					return nil, fmt.Errorf("claude gave no answer to %s", data)
				}
				if r.id == id {
					return r.raw, nil
				}
			case <-late:
				return nil, fmt.Errorf("claude didn't answer in 30 s")
			}
		}
	})
}

// allModels are those of every engine, for the app.
func allModels() []modelInfo {
	return append([]modelInfo{}, slices.Concat(availableModels(), codexModels(), agMerged(antigravityModels()), withOCLevels(goModels()), withOCLevels(ocModels))...)
}

// modelsRev changes with them: the app has the list from its start, and asks for it anew when this does.
func modelsRev() string {
	sum := sha256.Sum256(mustJSON(allModels()))
	return fmt.Sprintf("%x", sum[:6])
}
