package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// What the server needs of the operating system is in platform_darwin.go, and the same names again in
// platform_linux.go (the user, Dec 24: "group the things tied to the Mac"; Linux: docs/linux.md). A file for one system only is
// named _darwin or _linux; new code that needs macOS goes there too, TestPlatformKept looks after that.
//
// Each has:
//
//	computer, computerKind, serviceManager, serviceTool, startsAt, madeThings,
//	madeOnes, madeKinds, hasSimulators, folderBorn    what tasks make outside the project (made.go)
//	memoryNow, loadNow, memoryGives              how much memory there is, and what load (load.go)
//	outsideKinds                                 what works only out of Codex's sandbox (outside.go)
//	whisperInstall                               words for texts
//	homeOfPrograms, foldersOfSystem              where nobody keeps projects
//	guardedFolders                               those of them that projects may be in
//	foldersPrompt, searchRefused                 the folders the system guards, "" if it doesn't
//	usualPath, packagesBin, buildCaches          where programs and their files are
//	stateHome, logsDir, systemName               the state, the log, the computer's name
//	lanName, madeNet, inCloud                    the network at hand, for devices that come directly (direct.go)
//	moveToTrash, takeFromTrash, trashPlace, stayAwake, toJPEG   small services
//	awakeOnPower, sleepNow                       no sleep while plugged in (stay_awake.go)
//	gitThere, gitInstall, offerGit               whether git is there, how to get it, and the system asked to offer it
//	copyTree, processEnvs, codePrint             files and processes
//	programs, byXcode                            who works from a build, and whether it's Xcode's (builds.go)
//	ownPids                                      the space of process numbers we're in, "" where there's only one
//	trySandbox, sandboxed                        a program that can't write in some folders, nor see the keys
//	askedByApp                                   who is at the other end of the local socket (keys_closed.go)
//	serviceReady, installService,
//	uninstallService, dropService, ownService,
//	serviceJob, registerService, servicesNaming,
//	serviceLabel, oldServiceName, serviceFile,
//	programOf                                    who starts us, at login and after an update
//	swapPaths                                    two paths change places (oldname.go)
//	removeWindow                                 the window that was installed along with us (setup.go)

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

// serviceNote is what's left to do after the service is installed, for the person: a word for programs, a sentence.
type serviceNote struct{ code, text string }

// trialEnv is what a trial service (LUNOKOD_SERVICE, a name of its own) is given beside PATH: it has to live in the same scratch folders.
func trialEnv() []string {
	if os.Getenv("LUNOKOD_SERVICE") == "" {
		return nil
	}
	var out []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "LUNOKOD_") || strings.HasPrefix(kv, "HOME=") {
			out = append(out, kv)
		}
	}
	return out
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
