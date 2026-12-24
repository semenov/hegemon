package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Settings (the user asked, Dec 23): what they'd like to switch themselves, first of all whether
// Claude asks about a new session when a new task comes up in a long chat. One set for all devices,
// kept in settings.json in the state folder, sent with the list; the app changes them one at a time
// (PATCH /api/settings). config.json stays what is set up once, by hand.
//
// They take effect at the next message, in chats that already go on too. Claude's system prompt
// can't change there (promptRev, replies.go), so it always describes the defaults, and what
// differs is said in a note with a message (longNote, choicesNote).

type Settings struct {
	// A new task in a long chat: "ask" offers a new session, "fresh" starts one without asking,
	// "stay" goes on in the same.
	NewTask string `json:"new_task"`
	// From how many tokens a chat is long.
	LongFrom int `json:"long_from"`
	// Work that belongs to another project: "ask" offers to move it, "here" does it where it was asked.
	OtherProject string `json:"other_project"`
	// Work asked for in a project's chat becomes tasks (workPrompt); off, it's done in the chat.
	WorkTasks bool `json:"work_tasks"`
	// Buttons with possible answers under a question (replies.go).
	QuickReplies bool `json:"quick_replies"`
	// The language the agents write in (languageOf): "user" is the one the user writes in, "russian",
	// "english"; "claude" as set in Claude Code, which says nothing to the others: the app offers it no more.
	Language string `json:"language"`
	// The model of new chats, and with it their agent (start_model.go); "" is Claude Code's default (or config.json's).
	Model string `json:"model"`
	// Notifications: an answer is ready; an agent asks something or stopped; with the text, or only
	// the chat's name.
	PushAnswers bool `json:"push_answers"`
	PushWaiting bool `json:"push_waiting"`
	PushText    bool `json:"push_text"`
	// The task list working by itself (task_work.go): a task is done, one needs the user, the
	// whole queue stopped.
	PushTaskDone    bool `json:"push_task_done"`
	PushTaskBlocked bool `json:"push_task_blocked"`
	PushTaskStop    bool `json:"push_task_stop"`
}

func defaultSettings() Settings {
	return Settings{NewTask: "ask", LongFrom: longContext, OtherProject: "ask", WorkTasks: true,
		QuickReplies: true, Language: "user", PushAnswers: true, PushWaiting: true, PushText: true,
		PushTaskDone: true, PushTaskBlocked: true, PushTaskStop: true}
}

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
		settingsNow = &s
	}
	return *settingsNow
}

// wrong names the first setting with a value that isn't one of its own.
func (s Settings) wrong() string {
	one := func(v string, of ...string) bool {
		for _, o := range of {
			if v == o {
				return true
			}
		}
		return false
	}
	switch {
	case !one(s.NewTask, "ask", "fresh", "stay"):
		return "new_task"
	case s.LongFrom < 20_000 || s.LongFrom > 1_000_000:
		return "long_from"
	case !one(s.OtherProject, "ask", "here"):
		return "other_project"
	case !one(s.Language, "user", "russian", "english", "claude"):
		return "language"
	case strings.HasPrefix(s.Model, "-") || strings.HasSuffix(s.Model, ":"):
		return "model"
	}
	return ""
}

// patchSettings changes the settings the body has, and leaves the rest.
func patchSettings(body json.RawMessage) (int, any) {
	settingsMu.Lock()
	s := loadSettings()
	if err := json.Unmarshal(body, &s); err != nil {
		settingsMu.Unlock()
		return 400, errBody("bad request")
	}
	if s.Model == "default" {
		s.Model = ""
	}
	if w := s.wrong(); w != "" {
		settingsMu.Unlock()
		return 400, errBody("No such value for " + w)
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	tmp := settingsPath() + ".new"
	err := os.WriteFile(tmp, data, 0o600)
	if err == nil {
		err = os.Rename(tmp, settingsPath())
	}
	if err != nil {
		settingsMu.Unlock()
		return 500, errBody("Couldn't save the settings: " + err.Error())
	}
	settingsNow = &s
	settingsMu.Unlock()
	log.Printf("settings: %s", body)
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

// languageOf is the setting as Claude Code's own "language", which makes a part of its system prompt,
// "Always respond in <it>."; "" leaves what ~/.claude/settings.json says, for the terminal too (the
// user has English there and writes to us in Russian, Dec 23). It goes in --settings, which wins over
// that file, and to a Claude that runs already with apply_flag_settings (setLanguage). A resumed
// session is told of the new one by Claude Code itself, so this needs neither promptRev nor a note.
func languageOf(s Settings) string {
	switch s.Language {
	case "russian":
		return "Russian"
	case "english":
		return "English"
	case "claude":
		return ""
	}
	return "the language the user writes in"
}

// setLanguage tells a running Claude when the setting changed since it was last told; it holds from
// the next message.
func (p *claudeProc) setLanguage(l string) {
	if p.language == l {
		return
	}
	v := any(l)
	if l == "" {
		v = nil // back to Claude Code's own
	}
	if _, err := p.control(map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"language": v}}); err == nil {
		p.language = l
	}
}

// inLanguage makes our notes that say "in the user's language" agree with a language picked by name.
func inLanguage(note string, s Settings) string {
	if s.Language != "russian" && s.Language != "english" {
		return note
	}
	return strings.ReplaceAll(note, "in the user's language", "in "+languageOf(s))
}

// choices are the settings Claude has to be told, as differences from its system prompt. A chat
// remembers which its session was told (meta.Told); the zero value is the prompt as it is.
type choices struct {
	Here  bool `json:"here,omitempty"`  // other projects' work is done here, without asking
	Plain bool `json:"plain,omitempty"` // no quick replies
	Work  bool `json:"work,omitempty"`  // work is done in the chat, not as tasks
	// Codex's and OpenCode's only (cxChoices): Claude Code has a setting of its own for it.
	Language string `json:"language,omitempty"`
}

// choices for this chat. Caller holds c.mu.
func (c *Chat) choices() choices {
	s := settings()
	if c.isRoom() {
		return choices{Plain: !s.QuickReplies}
	}
	return choices{Here: s.OtherProject == "here" && !c.isPlanning(), Plain: !s.QuickReplies,
		Work: !s.WorkTasks && !c.isPlanning()}
}

const hereChoice = "Work that belongs to another project: don't offer to move it to that project's chat any more, do it here without asking. Move it with `hegemon handoff` only when the user asks for that themselves."

// choicesNote tells Claude what changed between what it was told and now.
func choicesNote(told, now choices) string {
	var out []string
	switch {
	case now.Here && !told.Here:
		out = append(out, hereChoice)
	case !now.Here && told.Here:
		out = append(out, "Work that belongs to another project: offer to move it again before you start on it, as the system prompt says.")
	}
	switch {
	case now.Work && !told.Work:
		out = append(out, "Work the user asks for in this chat: do it here yourself from now on, whatever the system prompt says. Add a task only when they ask to put something aside or make a task of it.")
	case !now.Work && told.Work:
		out = append(out, "Work the user asks for in this chat becomes tasks again, as the system prompt says.")
	}
	switch {
	case now.Plain && !told.Plain:
		out = append(out, "Quick replies are off: don't end messages with the list of possible replies (the items with an arrow), whatever the system prompt says. Ask in plain text.")
	case !now.Plain && told.Plain:
		out = append(out, "Quick replies are on again: end a message that asks something with the list of possible replies, as the system prompt says.")
	}
	return "<hegemon-note>\nThe user's settings in the app, from now on (don't mention this note):\n\n- " + strings.Join(out, "\n- ") + "\n</hegemon-note>"
}

// freshNote is longNote for those who don't want to be asked.
const freshNote = `<hegemon-note>This conversation is long now: %s tokens. In the app's settings the user chose that a new task then starts in a new session by itself, so they have agreed to it already. If this message asks for a new task that doesn't need what was said before (not a follow-up, a fix or a question about the current one), don't ask and don't start on it: save the notes and run ` + "`hegemon fresh`" + ` right away, as after their "Start fresh", with everything they said about the task in the text. If the task needs a picture attached to this message, or you can't tell whether it's new, do it here. If the command is refused, do it here too.</hegemon-note>`
