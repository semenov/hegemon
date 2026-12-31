package main

import (
	"errors"
	"os"
	"slices"
	"strings"
)

// The help of every command, looked for before any of them starts: `hegemon logout --help` once signed the computer out.

const helpText = `hegemon: the part of Lunokod that works on this ` + computer + `. It runs your coding agents, the app tells them what to do

  hegemon serve      run the service (usually started by ` + serviceManager + `: hegemon install)
  hegemon install    have hegemon serve run by itself, sign in, connect the first phone
  hegemon uninstall  remove the service and the program; asks about the chats, the projects stay
                     (--delete-chats or --keep-chats: without asking)
  hegemon update     install a newer version now, if there is one; hegemon version
  hegemon status     whether the server runs, and what it does (--check: is there a newer version)
  hegemon restart    restart it, or start it; what's cut off goes on by itself
  hegemon folder     where new projects go; hegemon folder <folder>: go there from now on
  hegemon log        where its log is; hegemon log --share <file>: one without names, paths and words of yours, to give to somebody
  hegemon login      sign this ` + computer + ` in by email; hegemon logout
  hegemon pair       show a code to connect a phone or another device
  hegemon web        open Lunokod in the browser on this ` + computer + `; --link: show the link instead
  hegemon devices    list them; hegemon devices revoke <name>, rename <name> <new name>
  hegemon chats      list chats; hegemon chats whole: put their old parts back into their files, for an older server
  hegemon backup     the daily copies of the chats, tasks and keys; make one now, take something back
  hegemon describe   describe projects for the picker (those without one, or the named ones)
  hegemon dictations how much was dictated and what it cost, by day; hegemon dictations <days>
  hegemon secret     secrets from the phone, for commands: list, name, run, write, rm
  hegemon projects   list projects
  hegemon add        make this folder a project in the app, wherever it lies; hegemon add <folder> [--name <name>]
                     (moved it? hegemon add <where it is now> --as <project>)
  hegemon models     the agents' models and their levels, for hegemon task; hegemon models <agent>
  hegemon handoff    in a chat: move a task to another project's chat (the task on stdin);
                     --new [name]: to a new project, named after the task if you don't
  hegemon task       in a chat: add (on stdin), show, edit, model, answer, start, list; in a task's own session, on
                     that task: done, blocked or stop, with why (on stdin), step "<what>", add,
                     and in a copy of the project (where it has git) merge and land; with other projects ask, need, wait
  hegemon parallel   in a chat: how many tasks go at once in this project, and its rules for them
  hegemon repos      in a chat: the clean repositories this project lies around; add <address>, clone the missing ones,
                     around: make the project such a one (first it says what would move)
  hegemon send       for programs and scripts: tell a project's chat something, or give it a task (hegemon send --help):
                     echo "The backup failed" | hegemon send shop --from "Nightly backup"
  hegemon use        <name> -- <command>: runs it once nobody else uses that thing
  hegemon heavy      [--memory 4G] [--disk 10G] -- <command>: a big build or test run, once the computer has room for it
  hegemon load       free memory, disk and processors, and what heavy things run; hegemon load past: what those that are over took
  hegemon make       -- <command>: in a task, runs it and notes what it makes outside the project, for the app to clean up
  hegemon site       --port <port> -- <command>: in a chat or a task, how the project's site is started, so that it opens on the phone
  hegemon outside    -- <command>: in a Codex chat or task, runs it outside of the sandbox once that's approved
  hegemon push-test  send a test notification to the paired phones; --to <device>: to that one`

// helpMore is what a command says of itself where that's more than its lines in helpText, or it has none there.
func helpMore(cmd string) string {
	switch cmd {
	case "task":
		return taskUsage
	case "send":
		self, _ := os.Executable()
		return sendUsage + self
	case "secret":
		return secretHelp
	case "parallel":
		return parallelUsage
	case "repos":
		return reposUsage
	case "use":
		return useUsage
	case "make":
		return makeUsage
	case "heavy":
		return heavyUsage
	case "site":
		return siteUsage
	case "outside":
		return outsideUsage
	case "add":
		return addUsage
	case "backup":
		return backupUsage
	case "logout":
		return "hegemon logout: takes this " + computer + " off Lunokod's server, with its devices' names. They still reach it; hegemon devices revoke <name> ends that"
	case "version", "--version":
		return "hegemon version: which version this is"
	case "topic":
		return "hegemon topic project <name>: in a topic, it becomes a project of that name as this turn ends"
	case "setup":
		return "hegemon setup [--json] [--replace]: puts the program in its place and starts the service; the installation runs it. --replace: over one built from the sources"
	case "beyond", "trial", "revive", "guard", "runner":
		return "hegemon " + cmd + " is run by the server or an agent, not by hand"
	}
	return ""
}

// These have a word of their own after the name, and "help" may follow that one too: hegemon devices revoke help.
var twoWords = []string{"task", "secret", "devices", "backup", "repos", "topic", "parallel"}

// helpFor is the help these arguments ask for, if they do. What comes after "--" is another program's.
func helpFor(args []string) (string, bool) {
	isFlag := func(a string) bool { return a == "--help" || a == "-help" || a == "-h" }
	if len(args) == 0 {
		return helpText, true
	}
	cmd, rest := args[0], args[1:]
	if cmd == "help" || isFlag(cmd) {
		if len(rest) == 0 || isFlag(rest[0]) || rest[0] == "help" {
			return helpText, true
		}
		return helpOf(rest[0]), true
	}
	if i := slices.Index(rest, "--"); i >= 0 {
		rest = rest[:i]
	} else if len(rest) == 1 && rest[0] == "help" || len(rest) == 2 && rest[1] == "help" && slices.Contains(twoWords, cmd) {
		return helpOf(cmd), true
	}
	if slices.ContainsFunc(rest, isFlag) {
		return helpOf(cmd), true
	}
	return "", false
}

func helpOf(cmd string) string {
	if more := helpMore(cmd); more != "" {
		return more
	}
	var own []string
	for _, line := range strings.Split(helpText, "\n")[2:] {
		if !strings.HasPrefix(line, "   ") { // a command's first line; the ones under it are its own too
			if len(own) > 0 {
				break
			}
			if f := strings.Fields(line); len(f) < 2 || f[1] != cmd {
				continue
			}
		} else if len(own) == 0 {
			continue
		}
		own = append(own, line)
	}
	if len(own) == 0 { // no such command
		return helpText
	}
	return strings.Join(own, "\n")
}

// nothingAfter is for the commands that change something and take nothing more: a word they don't know isn't passed over.
func nothingAfter(args []string) error {
	if len(args) > 1 {
		return errors.New("hegemon " + args[0] + " takes nothing after it; what it does: hegemon " + args[0] + " --help")
	}
	return nil
}
