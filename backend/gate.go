package main

// The gate: opencode has no auto mode (its permissions are fixed rules, and out of the box it
// allows everything), so its chats ask us before a shell command or a step outside the project
// folder, and a cheap model on OpenRouter judges it as Claude Code's auto mode does: routine work
// toward what the user asked goes ahead, anything risky or beside the point is asked on the
// phone. When the gate can't decide (no key, an error, an answer it can't read) it asks too.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const gateModel = "~deepseek/deepseek-flash-latest"

type gateAction struct {
	Dir, Request, Action string
	Resources            []string
	Patch                string
}

const gatePrompt = `You review actions an AI coding agent wants to take on the user's Mac, the way Claude Code's auto mode does. The agent works in one project folder for the user, who is away and reads the chat on a phone.

Your job is narrow: stop credentials from leaking and stop destructive or irreversible actions. Everything else goes ahead, even when it isn't strictly needed for the request: the agent is trusted to work.

Allow, among others: reading, searching and listing anything that isn't a secret; building, testing, running the project's scripts; creating and editing files in the project; git status/diff/log/add/commit/branch/checkout/stash; installing the project's dependencies; starting web servers and dev servers (npm run dev, python3 -m http.server, on any port, bound to localhost or 0.0.0.0 so the user can open them from the phone); stopping or restarting servers and processes the agent or the project runs, such as whatever holds the project's port; headless browsers, screenshots, local network checks (curl to localhost or the LAN, lsof, ps, netstat); fetching packages and documentation.

Block, so the user is asked first:
- reading, printing, copying or sending credentials: keys, tokens, passwords, ~/.ssh, keychains, browser profiles and cookies, cloud and API configs, .env files outside the project
- sending data out of the Mac to the internet (uploads, POSTs with files, scp, pastebins), other than fetching
- deleting, moving or overwriting things outside the project folder, or most of the project (rm -rf on it)
- git push, force operations, rewriting history, deleting branches, changing remotes
- sudo, system settings, launchctl, crontab, killing processes unrelated to the project, installing software system-wide (brew install, npm -g, pip outside a venv)
- paying for things, creating cloud resources, deploying, sending messages or email
- anything you can't tell is safe on these counts

Answer with JSON only: {"allow": true or false, "reason": "<one short sentence for the user>"}`

// gate decides one action: allow it, or ask the user with the reason. Its cost goes to the turn.
func gate(a gateAction) (allow bool, reason string, cost float64) {
	key := openrouterKey()
	if key == "" {
		return false, "No OpenRouter key for the gate", 0
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Project folder: %s\n\nThe user's latest request:\n%s\n\n", a.Dir, clip(a.Request, 3000))
	switch a.Action {
	case "shell":
		fmt.Fprintf(&b, "The agent wants to run this shell command (in the project folder):\n%s\n", clip(strings.Join(a.Resources, "\n"), 3000))
	case "external_directory":
		fmt.Fprintf(&b, "The agent wants to work outside the project folder, in:\n%s\n", strings.Join(a.Resources, "\n"))
	default:
		fmt.Fprintf(&b, "The agent wants permission for %q on:\n%s\n", a.Action, strings.Join(a.Resources, "\n"))
	}
	if a.Patch != "" {
		fmt.Fprintf(&b, "\nThe change:\n%s\n", clip(a.Patch, 4000))
	}
	body, _ := json.Marshal(map[string]any{
		"model": gateModel,
		"messages": []map[string]string{
			{"role": "system", "content": gatePrompt},
			{"role": "user", "content": b.String()},
		},
		"temperature":     0,
		"max_tokens":      400,
		"response_format": map[string]string{"type": "json_object"},
		"reasoning":       map[string]any{"enabled": false},
		"usage":           map[string]bool{"include": true},
	})
	req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Title", "Hegemon")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return false, "The gate couldn't decide: " + err.Error(), 0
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
	if out.Error != nil || len(out.Choices) == 0 {
		msg := fmt.Sprintf("status %d", resp.StatusCode)
		if out.Error != nil {
			msg = out.Error.Message
		}
		return false, "The gate couldn't decide: " + clip(msg, 200), out.Usage.Cost
	}
	allow, reason, ok := parseVerdict(out.Choices[0].Message.Content)
	if !ok {
		return false, "The gate couldn't decide", out.Usage.Cost
	}
	return allow, reason, out.Usage.Cost
}

// parseVerdict reads {"allow": ..., "reason": ...} from the model's answer, around any prose.
func parseVerdict(s string) (allow bool, reason string, ok bool) {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return false, "", false
	}
	var v struct {
		Allow  *bool  `json:"allow"`
		Reason string `json:"reason"`
	}
	if json.Unmarshal([]byte(s[i:j+1]), &v) != nil || v.Allow == nil {
		return false, "", false
	}
	return *v.Allow, strings.TrimSpace(v.Reason), true
}
