package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// A project can't be renamed while anybody works in its folder, and whoever asks for it from inside always does. So
// `lunokod projects rename <project> <new name>` is kept, over a restart too, and done as soon as all is quiet there (hgm-xpmynw).

var renamesMu sync.Mutex

func renamesPath() string { return filepath.Join(stateDir, "renames.json") }

// readRenames: caller holds renamesMu.
func readRenames() map[string]string {
	m := map[string]string{}
	if data, err := os.ReadFile(renamesPath()); err == nil {
		json.Unmarshal(data, &m)
	}
	return m
}

func writeRenames(m map[string]string) error {
	if len(m) == 0 {
		os.Remove(renamesPath())
		return nil
	}
	return writeAside(renamesPath(), mustJSON(m))
}

const renameUsage = "lunokod projects rename <project> <new name>; the project's own name as the new one: don't rename it after all"

func renameLater(project, name string) (string, error) {
	renamesMu.Lock()
	defer renamesMu.Unlock()
	if project == "" || name == "" {
		return "", errors.New(renameUsage)
	}
	if chatOf(project) == nil {
		return "", errors.New("No chat of a project " + project)
	}
	m := readRenames()
	if project == name {
		delete(m, project)
		if err := writeRenames(m); err != nil {
			return "", err
		}
		return project + " stays as it is.", nil
	}
	if !nameRe.MatchString(name) {
		return "", errors.New("A name is letters, digits, '.', '_' and '-'.")
	}
	if !nameFree(name) {
		return "", errors.New("There's " + name + " already")
	}
	m[project] = name
	if err := writeRenames(m); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s will be %s, its folder too, within a minute of nobody working there: the chat, its tasks and long commands.", project, name), nil
}

// renamesDue does those whose projects are quiet now.
func renamesDue() {
	renamesMu.Lock()
	defer renamesMu.Unlock()
	m := readRenames()
	for _, project := range slices.Sorted(maps.Keys(m)) {
		err := errors.New("its chat is gone")
		if c := chatOf(project); c != nil {
			status, resp := renameChat(c.meta.ID, mustJSON(map[string]string{"name": m[project]}))
			if status == 200 {
				err = nil
			} else if r, _ := resp.(map[string]string); r["code"] == whyBusy {
				continue
			} else {
				err = fmt.Errorf("%d %v", status, resp)
			}
		}
		if err != nil {
			log.Printf("renaming a project: %v", err)
		}
		delete(m, project)
		if err := writeRenames(m); err != nil {
			log.Printf("renaming a project: %v", err)
		}
	}
}

func cmdProjects(args []string) error {
	switch {
	case len(args) == 0:
		return askServer(localRequest{Cmd: "projects"})
	case len(args) == 3 && args[0] == "rename":
		return askServer(localRequest{Cmd: "projects", To: "rename", Project: args[1], Title: args[2]})
	}
	return errors.New(renameUsage)
}
