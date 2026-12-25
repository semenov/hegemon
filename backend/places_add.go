package main

// `hegemon add`: the folder one is in, or the named ones, become projects in the app (places.go).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const addUsage = "usage: hegemon add [<folder>] [--name <name in the app>], or hegemon add <where it is now> --as <project whose folder was moved>"

const waitWord = "waiting" // the answer while the system's question is on the screen

func cmdAdd(args []string) error {
	r := localRequest{Cmd: "add"}
	dir := ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case (a == "--name" || a == "--as") && i+1 < len(args) && args[i+1] != "":
			i++
			if a == "--as" {
				r.Key = args[i]
			} else {
				r.Title = args[i]
			}
		case strings.HasPrefix(a, "-") || dir != "" || a == "":
			return errors.New(addUsage)
		default:
			dir = a
		}
	}
	if r.Key != "" && r.Title != "" {
		return errors.New(addUsage)
	}
	dir = expandHome(dir)
	if !filepath.IsAbs(dir) {
		here, err := os.Getwd()
		if err != nil {
			return err
		}
		dir = filepath.Join(here, dir)
	}
	r.Text, r.Chat = dir, os.Getenv("HEGEMON_CHAT")
	for told, until := false, time.Now().Add(3*time.Minute); ; time.Sleep(time.Second) {
		a, err := askLocal(r)
		if err != nil {
			return err
		}
		if a.Error != "" {
			return errors.New(a.Error)
		}
		if a.Out != waitWord {
			fmt.Println(a.Out)
			return nil
		}
		if !told {
			told = true
			fmt.Println("macOS is asking on the screen whether hegemon may open " + tildePath(dir) + ". Press Allow there.")
		}
		if time.Now().After(until) {
			return errors.New("nobody answered macOS's question; when it's allowed: hegemon add again")
		}
	}
}

// addCommand is the server's side.
func addCommand(r localRequest) (string, error) {
	if c := getChat(r.Chat); r.Chat != "" && (c == nil || c.isRoom()) {
		return "", errors.New("a task's session doesn't connect folders: say in your report that the user may want to")
	}
	if !filepath.IsAbs(r.Text) {
		return "", errors.New(addUsage)
	}
	var c connected
	var err error
	if r.Key != "" {
		name, e := projectNamed(r.Key)
		if e != nil {
			return "", e
		}
		c, err = putPlace(name, r.Text, 2*time.Second)
	} else {
		c, err = addPlace(r.Text, r.Title, 2*time.Second)
	}
	switch {
	case errors.Is(err, errAsking):
		return waitWord, nil
	case err != nil:
		return "", err
	case c.Already:
		return "✓ It's the project " + c.Name + " already", nil
	case r.Key != "":
		return "✓ " + c.Name + " is in " + c.Path + " now, its chat goes on there", nil
	case c.Moved != "":
		return "✓ It's " + c.Name + ", which was in " + c.Moved + ": its chat goes on here", nil
	}
	out := "✓ " + c.Name + " is in the app now. The folder stays where it is, " + c.Path
	if base := filepath.Base(c.Path); r.Title == "" && c.Name != base {
		out += fmt.Sprintf("\n  There's a project %s already, so this one is %s; it can be renamed in the app", base, c.Name)
	}
	if c.Repo != "" {
		out += "\n  It's a part of the git repository " + c.Repo + ": for the whole one, hegemon add there"
	}
	if c.Inside != "" {
		out += "\n  It lies in the folder of the project " + c.Inside + ": two chats may now work on the same files"
	}
	if len(c.Holds) > 0 {
		out += "\n  In it there's what is a project already: " + strings.Join(c.Holds, ", ") + ". Two chats may now work on the same files"
	}
	return out, nil
}
