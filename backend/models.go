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
	raw, err := askClaude("initialize")
	if err != nil {
		return nil, err
	}
	var r struct {
		Models []modelInfo `json:"models"`
	}
	json.Unmarshal(raw, &r)
	if r.Models == nil {
		return nil, fmt.Errorf("claude gave no list")
	}
	return r.Models, nil
}

// askClaude starts Claude Code just to ask it something about itself, and stops it.
func askClaude(what string) (json.RawMessage, error) {
	cmd := exec.Command(claudeBin(), "-p", "--input-format", "stream-json", "--output-format", "stream-json",
		"--verbose", "--no-session-persistence")
	cmd.Dir = os.TempDir()
	cmd.Env = cleanEnv()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() {
		stdin.Close()
		cmd.Process.Kill()
		cmd.Wait()
	}()
	if what != "initialize" {
		fmt.Fprintln(stdin, `{"type":"control_request","request_id":"first","request":{"subtype":"initialize"}}`)
	}
	fmt.Fprintf(stdin, `{"type":"control_request","request_id":"asked","request":{"subtype":%q}}`+"\n", what)
	found := make(chan json.RawMessage, 1)
	go func() {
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
			if json.Unmarshal(sc.Bytes(), &line) == nil && line.Type == "control_response" && line.Response.RequestID == "asked" {
				found <- line.Response.Response
				return
			}
		}
		found <- nil
	}()
	select {
	case raw := <-found:
		if raw == nil {
			return nil, fmt.Errorf("claude gave no answer to %s", what)
		}
		return raw, nil
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("claude didn't answer in 30 s")
	}
}

// allModels are those of every engine, for the app.
func allModels() []modelInfo {
	return append([]modelInfo{}, slices.Concat(availableModels(), codexModels(), antigravityModels(), goModels(), ocModels)...)
}

// modelsRev changes with them: the app has the list from its start, and asks for it anew when this does.
func modelsRev() string {
	sum := sha256.Sum256(mustJSON(allModels()))
	return fmt.Sprintf("%x", sum[:6])
}
