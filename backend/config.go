package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
)

// Config lives in ~/.config/hegemon/config.json.
type Config struct {
	// Folder with one subfolder per project.
	ProjectsDir string `json:"projects_dir"`
	// Where sketches were until Dec 24: what is left there moves to ProjectsDir at startup (sketches.go).
	SketchesDir string `json:"sketches_dir,omitempty"`
	// Folder for the copies of projects that tasks work in, two at once (copies.go).
	CopiesDir   string `json:"copies_dir,omitempty"`
	TopicsDir   string `json:"topics_dir,omitempty"` // for the topics' own folders (topics.go)
	OldIdeasDir string `json:"ideas_dir,omitempty"`  // what it was called before Dec 8
	// Relay the phone connects through: Tower's own (relay/ in this repo).
	Relay string `json:"relay"`
	// Name shown in the app.
	MacName string `json:"mac_name"`
	// Model for new chats ("" = Claude Code's default).
	Model string `json:"model,omitempty"`
	// Permission mode for chats.
	PermissionMode string `json:"permission_mode"`
	// Dictation (dictation.go): whisper.cpp's model, language ("ru": Russian with English
	// terms comes out best when forced) and the local port of its server.
	WhisperModel string `json:"whisper_model,omitempty"`
	WhisperLang  string `json:"whisper_lang,omitempty"`
	// Quieter than this, in dB, is not given to the live model (steno's gate; -50, lower lets more in).
	DictationGate float64 `json:"dictation_gate,omitempty"`
	Dictation     string  `json:"dictation,omitempty"` // "whisper"; "gigaam": Lunokod's own (dictation_giga.go); else: steno (dictation_steno.go)
	WhisperPort   int     `json:"whisper_port,omitempty"`
	// The recordings of the old dictation (dictation_log.go) are kept, for comparing models. Only by hand here, never offered in the app.
	KeepDictations bool `json:"keep_dictations,omitempty"`
	// "off": a released program doesn't look for newer versions (release.go).
	Updates string `json:"updates,omitempty"`
}

const defaultRelay = "wss://lunokod.semenov.ai"

// Older relays, whose configs move to the current one: Tower started on hangar's relay, then
// had its own at tower.semenov.ai, then at hegemon.semenov.ai (an alias of the same one: older apps and links are there).
var oldRelays = map[string]bool{"wss://hangar.semenov.ai": true, "wss://tower.semenov.ai": true, "wss://hegemon.semenov.ai": true}

var (
	homeDir  = home()
	stateDir = envOr("TOWER_STATE", ownState())
	cfgOnce  sync.Once
	cfg      Config
	cfgMu    sync.RWMutex // the projects' folder may change while it runs (moveRoot)
)

// home is also known where $HOME isn't set, as in a systemd unit.
func home() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		if u, err := user.Current(); err == nil {
			return u.HomeDir
		}
	}
	return dir
}

func configPath() string {
	if p := os.Getenv("TOWER_CONFIG"); p != "" {
		return p
	}
	return filepath.Join(homeDir, ".config", "hegemon", "config.json")
}

func logPath() string { return filepath.Join(logsDir(), "hegemon.log") }

// ownState is the state folder of the real server.
func ownState() string { return filepath.Join(stateHome(), "hegemon") }

// moveFromTower moves the folders and the log from before the rename (Tower → Hegemon, Dec 8)
// to their new names, once, and leaves a symlink at each old path: chats, Claude's transcripts
// and its memory name pictures and files by their old paths. Not for test servers.
func moveFromTower() {
	if os.Getenv("TOWER_STATE") != "" || os.Getenv("TOWER_CONFIG") != "" {
		return
	}
	for _, m := range [][2]string{
		{filepath.Join(homeDir, ".config", "tower"), filepath.Dir(configPath())},
		{filepath.Join(stateHome(), "tower"), stateDir},
		{filepath.Join(logsDir(), "tower.log"), logPath()},
	} {
		old, now := m[0], m[1]
		fi, err := os.Lstat(old)
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			continue // nothing there, or moved already
		}
		if _, err := os.Lstat(now); err == nil {
			continue // both exist: leave them to a person
		}
		if err := os.Rename(old, now); err != nil {
			fmt.Fprintf(os.Stderr, "hegemon: moving %s: %v\n", old, err)
			continue
		}
		os.Symlink(now, old)
	}
}

func conf() Config {
	cfgOnce.Do(func() {
		cfg = Config{ProjectsDir: filepath.Join(homeDir, "Dev"), Relay: defaultRelay, PermissionMode: "auto"}
		if data, err := os.ReadFile(configPath()); err == nil {
			if err := json.Unmarshal(data, &cfg); err != nil {
				log.Printf("%s can't be read, what it doesn't give is the default: %v", configPath(), err)
			}
			if oldRelays[cfg.Relay] {
				cfg.Relay = defaultRelay
				var raw map[string]any
				if json.Unmarshal(data, &raw) == nil {
					raw["relay"] = defaultRelay
					data, _ := json.MarshalIndent(raw, "", "  ")
					writeWhole(configPath(), data, 0o644)
				}
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			log.Printf("the settings file: %v", err)
		} else {
			os.MkdirAll(filepath.Dir(configPath()), 0o755)
			data, _ := json.MarshalIndent(cfg, "", "  ")
			writeWhole(configPath(), data, 0o644)
		}
		cfg.ProjectsDir = expandHome(cfg.ProjectsDir)
		cfg.Model = offRouter(cfg.Model)
		if cfg.SketchesDir == "" {
			cfg.SketchesDir, cfg.OldIdeasDir = cfg.OldIdeasDir, ""
		}
		if cfg.SketchesDir == "" {
			cfg.SketchesDir = filepath.Join(homeDir, "Sketches")
		}
		cfg.SketchesDir = expandHome(cfg.SketchesDir)
		if cfg.MacName == "" {
			cfg.MacName = computerName()
		}
		if cfg.PermissionMode == "" {
			cfg.PermissionMode = "auto"
		}
	})
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return cfg
}

// readConfig is what the file says now, for a command that has just had the server change it.
func readConfig() Config {
	c := conf()
	var now Config
	if data, err := os.ReadFile(configPath()); err == nil && json.Unmarshal(data, &now) == nil && now.ProjectsDir != "" {
		c.ProjectsDir = expandHome(now.ProjectsDir)
	}
	return c
}

// setProjectsDir changes that one setting, in the file and for the server at work; all else in the file stays as it is.
func setProjectsDir(dir string) error {
	raw := map[string]any{}
	data, err := os.ReadFile(configPath())
	if err == nil {
		err = json.Unmarshal(data, &raw)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("The settings file can't be read: %s", tildePath(configPath()))
	}
	raw["projects_dir"] = dir
	data, _ = json.MarshalIndent(raw, "", "  ")
	os.MkdirAll(filepath.Dir(configPath()), 0o755)
	if err := writeWhole(configPath(), data, 0o644); err != nil {
		return err
	}
	cfgMu.Lock()
	defer cfgMu.Unlock()
	cfg.ProjectsDir = dir
	return nil
}

func logRoot(from, to string, n int) {
	log.Printf("projects: new ones go to %s now, not to %s; %d stay where they are", to, from, n)
}

func expandHome(p string) string {
	if p == "~" {
		return homeDir
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(homeDir, p[2:])
	}
	return p
}

func computerName() string {
	if s := systemName(); s != "" {
		return s
	}
	h, _ := os.Hostname()
	return strings.TrimSuffix(h, ".local")
}

func claudeBin() string {
	if p, err := exec.LookPath("claude"); err == nil {
		return p
	}
	return filepath.Join(homeDir, ".local", "bin", "claude")
}

// cleanEnv drops the markers of a Claude session this may have been started from: with
// CLAUDE_CODE_CHILD_SESSION set, a new session doesn't save its transcript (and can't be resumed).
func cleanEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if k == "CLAUDECODE" || k == "AI_AGENT" || k == "CLAUDE_PID" || k == "CLAUDE_EFFORT" || strings.HasPrefix(k, "CLAUDE_CODE_") {
			continue
		}
		env = append(env, kv)
	}
	// What starts us may give a bare PATH, as launchd does; Claude's tools want the usual one.
	if !strings.Contains(os.Getenv("PATH"), packagesBin) {
		env = append(env, "PATH="+servicePath())
	}
	return env
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
