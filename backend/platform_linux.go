package main

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Linux, as far as it goes: what each is for, platform.go; what's left, docs/friends-plan.md.

// ---- words ----

const (
	computer       = "computer"
	computerKind   = "linux" // for the relay's list and the app's icon
	serviceManager = "systemd"
	whisperInstall = "build whisper.cpp"
)

// ---- guarded folders: Linux asks nothing ----

const (
	foldersPrompt = ""
	searchRefused = ""
)

// ---- places ----

const (
	packagesBin = "/usr/local/bin"
	usualPath   = packagesBin + ":/usr/bin:/bin:/usr/local/sbin:/usr/sbin:/sbin"
)

var buildCaches []string // ~/.cache, as everywhere

func stateHome() string {
	return cmp.Or(os.Getenv("XDG_STATE_HOME"), filepath.Join(homeDir, ".local", "state"))
}
func logsDir() string { return stateHome() }

func systemName() string { return "" } // the host's name does

// ---- small services ----

func moveToTrash(string) error { return errNotYet }

func stayAwake() (stop func(), err error) { return func() {}, nil } // a server doesn't fall asleep; a laptop will

func toJPEG(from, to, side string) error { return errNotYet }

// ---- files and processes ----

func copyTree(from, into string) error {
	if out, err := exec.Command("cp", "-Rp", from, into).CombinedOutput(); err != nil {
		return fmt.Errorf("%s", lastLines(string(out), 2))
	}
	return nil
}

// processEnvs is the environment of every process of the user's, in one text.
func processEnvs() (string, error) {
	files, err := filepath.Glob("/proc/[0-9]*/environ")
	var b strings.Builder
	for _, f := range files {
		data, _ := os.ReadFile(f) // another user's, or just gone
		b.WriteString(strings.ReplaceAll(string(data), "\x00", " ") + "\n")
	}
	return b.String(), err
}

func codePrint(path string) (string, error) { return fileHash(path) }

// ---- the sandbox: without it tasks that change nothing take turns with the others ----

func trySandbox() error { return errNotYet }

func sandboxed([]string, string, []string) (string, []string, error) { return "", nil, errNotYet }

// ---- the service: started by hand, and not by itself onto a new version ----

func installService(self, path, logPath string) error {
	return fmt.Errorf("%w: have `%s serve` started some other way, by a systemd unit of your own for one", errNotYet, self)
}

func uninstallService() error { return errNotYet }

func ownService() string { return "" }

func serviceJob(label string) (pid int, file string) { return 0, "" }

func registerService(label, file string) error { return errNotYet }

func servicesNaming(dir string) string { return "" }
