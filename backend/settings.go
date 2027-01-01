package main

import (
	"encoding/json"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Settings: what differs between people and can't be guessed. Everything else has one way of working, the same for all, in
// the code (the user, Dec 25: "most settings should be predefined, we'll change them for everybody at once, so that one can't
// tune them"; docs/settings.md). So before adding one: can the app find it out itself, or can we choose for everybody?
//
// One set for all devices, kept in settings.json in the state folder, sent with the list; the app changes them one at a time
// (PATCH /api/settings). config.json stays what is set up once, by hand. The settings there were until Dec 25 are passed over in
// an old file, and in what an older app sends.

type Settings struct {
	// The model of new chats, and with it their agent (start_model.go); "" is Claude Code's default (or config.json's).
	Model string `json:"model"`
	// How hard it thinks there; "" is the model's usual (effort.go).
	Effort string `json:"effort"`
	// A notification also when something is finished: an answer, a task. That somebody waits for the user, or that the
	// work stopped, is always told. Whether the text shows on a locked screen is the phone's own setting.
	PushDone bool `json:"push_done"`
	// The computer doesn't fall asleep by itself while it's plugged in (stay_awake.go). Off: the user has a program of their own for
	// it, and asked for a switch (Dec 31). Says nothing where the list's "sleep" is null.
	StayAwake bool `json:"stay_awake"`
	// How much of a subscription the tasks may use, by agent: claude, codex, opencode, antigravity (pace.go). One not here: all of it, at once.
	Pace map[string]LimitPace `json:"pace"`
}

func defaultSettings() Settings { return Settings{PushDone: true, Pace: map[string]LimitPace{}} }

// answersIn is Claude Code's own "language", a part of its system prompt, "Always respond in <it>." It goes in --settings,
// which wins over ~/.claude/settings.json, whose language is for the terminal (the user has English there and writes to us in
// Russian, Dec 23). The other agents get the same sentence in their instructions.
const answersIn = "the language the user writes in"

var (
	settingsMu  sync.Mutex
	settingsNow *Settings
)

func settingsPath() string { return filepath.Join(stateDir, "settings.json") }

// settings never blocks for long: it's called with a chat's lock held.
func settings() Settings {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return loadSettings()
}

// loadSettings: caller holds settingsMu.
func loadSettings() Settings {
	if settingsNow == nil {
		s := defaultSettings() // what the file doesn't have stays as it is here
		if data, err := os.ReadFile(settingsPath()); err == nil {
			if err := json.Unmarshal(data, &s); err != nil || s.wrong() != "" {
				log.Printf("settings: %s can't be used (%v %s): the defaults", settingsPath(), err, s.wrong())
				s = defaultSettings()
			}
		}
		leaveRouter(&s.Model, &s.Effort)
		settingsNow = &s
	}
	return *settingsNow
}

// wrong names the first setting with a value that isn't one of its own.
func (s Settings) wrong() string {
	if strings.HasPrefix(s.Model, "-") || strings.HasSuffix(s.Model, ":") {
		return "model"
	}
	for engine, p := range s.Pace {
		if p.wrong() || !slices.Contains([]string{agentClaude, engineCodex, engineOpenCode, engineAntigravity}, engine) {
			return "pace"
		}
	}
	return ""
}

// patchSettings changes the settings the body has, and leaves the rest.
func patchSettings(body json.RawMessage) (int, any) {
	settingsMu.Lock()
	s := loadSettings()
	was := s
	s.Pace = maps.Clone(s.Pace) // else what's read goes into the one others have
	if err := json.Unmarshal(body, &s); err != nil {
		settingsMu.Unlock()
		return 400, errBody("bad request")
	}
	if s.Model == "default" {
		s.Model = ""
	}
	if s.Model != was.Model && s.Effort == was.Effort {
		var in struct{ Effort *string }
		if json.Unmarshal(body, &in); in.Effort == nil {
			s.Effort = keepsLevel(s.Effort, was.Model, s.Model)
		}
	}
	s.Model, s.Effort = leveled(s.Model, s.Effort)
	if s.Pace == nil {
		s.Pace = map[string]LimitPace{}
	}
	maps.DeleteFunc(s.Pace, func(_ string, p LimitPace) bool { return p == LimitPace{} || p == LimitPace{Cap: 100} })
	if w := s.wrong(); w != "" {
		settingsMu.Unlock()
		return 400, errBody("No such value for " + w)
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	if err := writeAside(settingsPath(), data); err != nil {
		settingsMu.Unlock()
		return 500, errBody("Couldn't save the settings: " + err.Error())
	}
	settingsNow = &s
	settingsMu.Unlock()
	log.Printf("settings: %s", body)
	if s.StayAwake != was.StayAwake {
		go stayOnPower()
	}
	paceChanged(was.Pace, s.Pace)
	listChanged() // the other devices
	return 200, s
}

// claudeModel is Claude's model where a chat on Claude doesn't say which: the settings', if that's one of
// Claude's; "" is Claude Code's own.
func claudeModel() string {
	for _, m := range []string{settings().Model, conf().Model} {
		if m != "" && engineOf(m) == "" {
			return m
		}
	}
	return ""
}

// choices are what a session was told of settings that are gone since Dec 25 (meta.Told): where they weren't the defaults, a
// chat from before is told once, with its next message, that the rules hold again.
type choices struct {
	Here  bool `json:"here,omitempty"`  // other projects' work was done here, without asking
	Plain bool `json:"plain,omitempty"` // no quick replies
	Work  bool `json:"work,omitempty"`  // work was done in the chat, not as tasks
	// Codex's, OpenCode's and Antigravity's only: Claude Code has a setting of its own for it.
	Language string `json:"language,omitempty"`
}

// choicesNote takes back what Claude was told; its system prompt has the rules.
func choicesNote(told choices) string {
	var out []string
	if told.Here {
		out = append(out, "Work that belongs to another project: offer to move it again before you start on it, as the system prompt says.")
	}
	if told.Work {
		out = append(out, "Work the user asks for in this chat becomes tasks again, as the system prompt says.")
	}
	if told.Plain {
		out = append(out, "Quick replies are on again: end a message that asks something with the list of possible replies, as the system prompt says.")
	}
	return "<lunokod-note>\nChanged in the app, from now on (don't mention this note):\n\n- " + strings.Join(out, "\n- ") + "\n</lunokod-note>"
}
