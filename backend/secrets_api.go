package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// The app's "Secrets" (the user, Jan 1: some are for all projects, and some have to come from the computer to the phone). The list has names
// only; a value goes one at a time, when a tied device asks for it, inside the encrypted connection: never into the log or the list, and never
// to a browser (webCalls). docs/secrets-push.md.

var secretsMu sync.Mutex // two devices at the same names

const (
	errNoSecret  = "No such secret"
	errSecretFor = "No such project"
)

type secretRow struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Shared  bool   `json:"shared,omitempty"`  // for all projects
	Project string `json:"project,omitempty"` // whose it is, as a chat has it; none: its folder is no project any more
	Title   string `json:"title,omitempty"`   // what to call that project, topic or folder
	Created int64  `json:"created"`           // unix ms
}

// secretPlace is where a secret can lie: a project or a topic.
type secretPlace struct{ project, title, dir string }

func secretPlaces() []secretPlace {
	var out []secretPlace
	for _, p := range allProjects() {
		out = append(out, secretPlace{p.Name, p.Name, realPath(p.Dir)})
	}
	for _, c := range allChats() {
		c.mu.Lock()
		if c.isTopic() {
			out = append(out, secretPlace{c.meta.Project, c.meta.Title, realPath(c.mainDir())})
		}
		c.mu.Unlock()
	}
	return out
}

func (s *secret) row(places []secretPlace) secretRow {
	r := secretRow{ID: s.ID, Name: s.Name, Shared: s.shared(), Created: s.Created.UnixMilli()}
	if r.Shared {
		return r
	}
	best := ""
	for _, p := range places {
		if inFolder(s.Folder, p.dir) && len(p.dir) > len(best) {
			best, r.Project, r.Title = p.dir, p.project, p.title
		}
	}
	if r.Title == "" {
		r.Title = filepath.Base(s.Folder)
	}
	return r
}

func listSecrets() (int, any) {
	rows, places := []secretRow{}, secretPlaces()
	for _, s := range allSecrets() {
		rows = append(rows, s.row(places))
	}
	return 200, map[string]any{"secrets": rows}
}

func secretByID(id string) *secret {
	for _, s := range allSecrets() {
		if s.ID == id {
			return s
		}
	}
	return nil
}

func showSecret(id string) (int, any) {
	s := secretByID(id)
	if s == nil {
		return 404, errBody(errNoSecret)
	}
	return 200, map[string]string{"value": s.Value}
}

// secretFolder is where the secrets of a project lie; "" is all of them.
func secretFolder(project string) (string, bool) {
	if project == "" {
		return sharedFolder, true
	}
	for _, p := range secretPlaces() {
		if p.project == project {
			return p.dir, true
		}
	}
	return "", false
}

func addSecret(body json.RawMessage) (int, any) {
	var in struct {
		Value   string `json:"value"`
		Name    string `json:"name"`
		Project string `json:"project"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	folder, ok := secretFolder(in.Project)
	if !ok {
		return 404, errBody(errSecretFor)
	}
	value, err := secretValue(in.Value)
	if err != nil {
		return 400, errBody("Couldn't keep the secret: " + err.Error())
	}
	return putSecret(&secret{ID: newSecretID(), Value: value, Created: time.Now()}, in.Name, folder)
}

// changeSecret renames one or moves it: {name?, project?}, "" for all projects.
func changeSecret(id string, body json.RawMessage) (int, any) {
	var in struct {
		Name    *string `json:"name"`
		Project *string `json:"project"`
	}
	if json.Unmarshal(body, &in) != nil {
		return 400, errBody("bad request")
	}
	s := secretByID(id)
	if s == nil {
		return 404, errBody(errNoSecret)
	}
	name, folder := s.Name, s.Folder
	if in.Name != nil {
		name = *in.Name
	}
	if in.Project != nil {
		var ok bool
		if folder, ok = secretFolder(*in.Project); !ok {
			return 404, errBody(errSecretFor)
		}
	}
	return putSecret(s, name, folder)
}

// putSecret saves one under a name and a folder, unless another there has the name.
func putSecret(s *secret, name, folder string) (int, any) {
	name = strings.TrimSpace(name)
	if name != "" && !secretNameRe.MatchString(name) || name == "" && s.Name != "" {
		return 400, errBody("A secret's name is Latin letters, digits and _, like TELEGRAM_BOT_TOKEN")
	}
	secretsMu.Lock()
	defer secretsMu.Unlock()
	if name != "" && namesake(s.ID, name, folder) != nil {
		if folder == sharedFolder {
			return 409, errBody("There's already a secret " + name + " for all projects")
		}
		return 409, errBody("There's already a secret " + name + " in this project")
	}
	s.Name, s.Folder = name, folder
	if err := s.save(); err != nil {
		return 500, errBody("Couldn't keep the secret: " + err.Error())
	}
	if name != "" {
		cp := *s
		go secretArrived(&cp) // an agent may wait for it (secret_cards.go)
	}
	return 200, s.row(secretPlaces())
}

func deleteSecret(id string) (int, any) {
	if err := os.Remove(secretPath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return http.StatusInternalServerError, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true} // gone already: what was asked for
}
