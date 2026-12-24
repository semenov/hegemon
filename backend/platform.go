package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// What the server needs of the operating system is in platform_darwin.go, and the same names again in
// platform_linux.go (the user, Dec 24: "group the things tied to the Mac", so that a Linux version is easy
// later). Linux isn't done: it builds, starts and answers, and what isn't there yet either says so
// (errNotYet) or is switched off. What's left of it: docs/friends-plan.md. A file for one system only is
// named _darwin or _linux; new code that needs macOS goes there too, TestPlatformKept looks after that.
//
// Each has:
//
//	computer, computerKind, serviceManager,
//	whisperInstall                               words for texts
//	foldersPrompt, searchRefused                 the folders the system guards, "" if it doesn't
//	usualPath, packagesBin, buildCaches          where programs and their files are
//	stateHome, logsDir, systemName               the state, the log, the computer's name
//	moveToTrash, stayAwake, toJPEG               small services
//	copyTree, processEnvs, codePrint             files and processes
//	trySandbox, sandboxed                        a program that can't write in some folders
//	installService, uninstallService, ownService,
//	serviceJob, registerService, servicesNaming  who starts us, at login and after an update

var errNotYet = errors.New("Hegemon can't do that on Linux yet")

// foldersGuarded: a command that walks the home folder would have the system ask the user (folders.go).
const foldersGuarded = foldersPrompt != ""

// programAt finds an agent's program: in PATH, else in the first of these that's there; "" if none is.
func programAt(name string, places ...string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, p := range places {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// servicePath is the PATH when what started us gave a bare one.
func servicePath() string { return filepath.Join(homeDir, ".local", "bin") + ":" + usualPath }

// paragraphs puts together what an agent is told; a system may have nothing to say in some of it.
func paragraphs(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n\n")
}
