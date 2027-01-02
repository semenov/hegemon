package main

import (
	"errors"
	"os"
	"slices"
	"strings"
)

// The help of every command, looked for before any of them starts: `lunokod logout --help` once signed the computer out.

const helpText = `lunokod: the part of Lunokod that works on this ` + computer + `. It runs your coding agents, the app tells them what to do

  lunokod serve      run the service (usually started by ` + serviceManager + `: lunokod install)
  lunokod install    have lunokod serve run by itself, sign in, connect the first phone
  lunokod uninstall  remove the service and the program; asks about the chats, the projects stay
                     (--delete-chats or --keep-chats: without asking)
  lunokod update     install a newer version now, if there is one; lunokod version
  lunokod status     whether the server runs, and what it does (--check: is there a newer version)
  lunokod restart    restart it, or start it; what's cut off goes on by itself
  lunokod folder     where new projects go; lunokod folder <folder>: go there from now on
  lunokod log        where its log is; lunokod log --share <file>: one without names, paths and words of yours, to give to somebody
  lunokod login      sign this ` + computer + ` in by email; lunokod logout
  lunokod pair       show a code to connect a phone or another device
  lunokod web        open Lunokod in the browser on this ` + computer + `; --link: show the link instead
  lunokod devices    list them; lunokod devices revoke <name>, rename <name> <new name>
  lunokod chats      list chats; lunokod chats whole: put their old parts back into their files, for an older server
  lunokod backup     the daily copies of the chats, tasks and keys; make one now, take something back
  lunokod describe   describe projects for the picker (those without one, or the named ones)
  lunokod dictations how much was dictated and what it cost, by day; lunokod dictations <days>
  lunokod secret     secrets from the phone, for commands: list, name, run, write, rm
  lunokod projects   list projects; lunokod projects rename <project> <new name>: its folder too, once nobody works there
  lunokod add        make this folder a project in the app, wherever it lies; lunokod add <folder> [--name <name>]
                     (moved it? lunokod add <where it is now> --as <project>)
  lunokod models     the agents' models and their levels, for lunokod task; lunokod models <agent>
  lunokod limits     how much is left of the agents' limits, when they reset, and where tasks stop; lunokod limits <agent>
  lunokod handoff    in a chat: move a task to another project's chat (the task on stdin);
                     --new [name]: to a new project, named after the task if you don't
  lunokod task       in a chat: add (on stdin), show, edit, model, answer, start, list; in a task's own session, on
                     that task: done, blocked or stop, with why (on stdin), step "<what>", add,
                     and in a copy of the project (where it has git) merge and land; with other projects ask, need, wait
  lunokod parallel   in a chat: how many tasks go at once in this project, and its rules for them
  lunokod repos      in a chat: the clean repositories this project lies around; add <address>, clone the missing ones,
                     around: make the project such a one (first it says what would move)
  lunokod send       for programs and scripts: tell a project's chat something, or give it a task (lunokod send --help):
                     echo "The backup failed" | lunokod send shop --from "Nightly backup"
  lunokod use        <name> -- <command>: runs it once nobody else uses that thing
  lunokod heavy      [--memory 4G] [--disk 10G] -- <command>: a big build or test run, once the computer has room for it
  lunokod load       free memory, disk and processors, and what heavy things run; lunokod load past: what those that are over took
  lunokod make       -- <command>: in a task, runs it and notes what it makes outside the project, for the app to clean up
  lunokod site       --port <port> -- <command>: in a chat or a task, how the project's site is started, so that it opens on the phone
  lunokod outside    -- <command>: in a Codex chat or task, runs it outside of the sandbox once that's approved
  lunokod push-test  send a test notification to the paired phones; --to <device>: to that one`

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
		return "lunokod logout: takes this " + computer + " off Lunokod's server, with its devices' names. They still reach it; lunokod devices revoke <name> ends that"
	case "version", "--version":
		return "lunokod version: which version this is"
	case "topic":
		return "lunokod topic project <name>: in a topic, it becomes a project of that name as this turn ends"
	case "setup":
		return "lunokod setup [--json] [--replace]: puts the program in its place and starts the service; the installation runs it. --replace: over one built from the sources"
	case "beyond", "trial", "revive", "guard", "runner":
		return "lunokod " + cmd + " is run by the server or an agent, not by hand"
	}
	return ""
}

// These have a word of their own after the name, and "help" may follow that one too: lunokod devices revoke help.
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
		return errors.New("lunokod " + args[0] + " takes nothing after it; what it does: lunokod " + args[0] + " --help")
	}
	return nil
}
