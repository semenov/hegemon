package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// openrouterURL: TOWER_OPENROUTER is a stand-in's, for tries that spend nothing (tools/openrouter-mock.py).
func openrouterURL() string { return envOr("TOWER_OPENROUTER", "https://openrouter.ai/api/v1/") }

// askOpenRouter sends one system and one user message to a model on OpenRouter and returns
// its answer and what it cost. jsonOut asks for a JSON object.
func askOpenRouter(a allocation, model, system, user string, maxTokens int, jsonOut bool, timeout time.Duration) (string, float64, error) {
	key := openrouterKey()
	if key == "" {
		return "", 0, errors.New("no OpenRouter key")
	}
	req := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": 0,
		"max_tokens":  maxTokens,
		"reasoning":   map[string]any{"enabled": false},
		"usage":       map[string]bool{"include": true},
	}
	if jsonOut {
		req["response_format"] = map[string]string{"type": "json_object"}
	}
	body, _ := json.Marshal(req)
	r, _ := http.NewRequest("POST", openrouterURL()+"chat/completions", bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+key)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Title", "Hegemon")
	resp, err := (&http.Client{Timeout: timeout}).Do(r)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			Cost float64 `json:"cost"`
		} `json:"usage"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	json.Unmarshal(data, &out)
	a.routerResult(model, data)
	if out.Error != nil || len(out.Choices) == 0 {
		msg := fmt.Sprintf("status %d", resp.StatusCode)
		if out.Error != nil {
			msg = out.Error.Message
		}
		return "", out.Usage.Cost, errors.New(clip(msg, 200))
	}
	return out.Choices[0].Message.Content, out.Usage.Cost, nil
}
