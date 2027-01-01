package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// `lunokod site`: an agent tells how its site is started. It's tried at once, in the agent's own session with its own rights, so that the
// user isn't given a link that doesn't open.

const siteUsage = `usage: lunokod site --port <port> [--dir <folder>] -- <command>: tries the command that serves the project's site on this port, stops it
  again, and notes it for the app, which starts it when the user opens http://localhost:<port>/ on their phone`

func cmdSite(args []string) error {
	a := siteAsk{}
	dir := "."
	for ; len(args) > 0; args = args[1:] {
		if args[0] == "--" {
			a.Cmd = wholeLine(args[1:])
			break
		}
		name, value, has := strings.Cut(args[0], "=")
		if !has && len(args) > 1 {
			value, args = args[1], args[1:]
		}
		switch name {
		case "--port":
			a.Port, _ = strconv.Atoi(value)
		case "--dir":
			dir = value
		default:
			return errors.New(siteUsage)
		}
	}
	if a.Port < 1 || a.Port > 65535 || len(a.Cmd) == 0 {
		return errors.New(siteUsage)
	}
	if os.Getenv("LUNOKOD_CHAT") == "" {
		return errors.New("this works only in a Lunokod chat")
	}
	var err error
	if a.Dir, err = filepath.Abs(dir); err != nil {
		return err
	}
	if portAnswers(a.Port) {
		return fmt.Errorf("something runs on port %d already: stop it if it's yours, or take another port. The command is tried here first", a.Port)
	}
	if err := trySite(a, siteFirst); err != nil {
		return err
	}
	return askServer(localRequest{Cmd: "site", Site: &a})
}

func trySite(a siteAsk, limit time.Duration) error {
	cmd := exec.Command(a.Cmd[0], a.Cmd[1:]...)
	var out tail
	cmd.Dir, cmd.Stdout, cmd.Stderr = a.Dir, &out, &out
	cmd.Env = append(os.Environ(), "BROWSER=none")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	said := func(why string) error {
		return fmt.Errorf("%s, so it isn't noted. Its last words:\n%s", why, clip(lastLines(strings.TrimSpace(plainOutput(string(out.b))), 20), 3000))
	}
	stop := func() {
		syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			<-ended
		}
	}
	for end := time.Now().Add(limit); ; {
		select {
		case <-ended:
			return said("the command ended by itself before the site answered")
		case <-time.After(300 * time.Millisecond):
		}
		if siteAnswers(a.Port) {
			stop()
			if portAnswers(a.Port) {
				return said(fmt.Sprintf("the command was stopped, but something still listens on port %d: it leaves its server behind", a.Port))
			}
			return nil
		}
		if time.Now().After(end) {
			stop()
			return said(fmt.Sprintf("nothing answered on port %d in %s", a.Port, limit))
		}
	}
}

// siteAnswers: with a page, or anything else that HTTP can say.
func siteAnswers(port int) bool {
	c := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, // our own localhost
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, scheme := range []string{"http", "https"} {
		if r, err := c.Get(fmt.Sprintf("%s://localhost:%d/", scheme, port)); err == nil {
			io.CopyN(io.Discard, r.Body, 1<<10)
			r.Body.Close()
			return true
		}
	}
	return false
}
