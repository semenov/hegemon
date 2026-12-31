package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A command whose output runs away (hgm-5uax6n, Dec 28). Claude Code sends the output of each command into a file, <tmp>/claude-<uid>/<folder>/
// <session>/tasks/<id>.output. Three times a command printed "the newest file" of that folder, which was its own: it read what it wrote, 50 MB a
// second, up to 5.5 GB, and went on after its time was up, in the background. So the server looks at the sizes: past outputMost the
// programs that write there are ended, and of the file its two ends stay, with the reason before and after them, which Claude gets with the command's result.
// A file nobody writes to any more is never touched: macOS clears /tmp of what's three days old by itself. docs/engines.md, Background tasks.

const (
	// The longest of 2,200 honest ones was under 10 MB.
	outputMost = 1 << 30
	outputEnds = 1 << 20 // what stays of it at each end
	outputLook = 2 * time.Second
	outputFind = 10 * time.Second // a session's folder, when it has none yet
)

func watchOutputs() {
	for range time.Tick(outputLook) {
		for _, c := range everyChat() {
			c.stopRunaways(outputMost)
			c.ocStopRunaways(outputMost)
		}
	}
}

// claudeTmp is where Claude Code, started by us (cleanEnv), keeps the output of commands.
func claudeTmp() string {
	return filepath.Join(realPath("/tmp"), "claude-"+strconv.Itoa(os.Getuid()))
}

// sessionOutputs are the files with the output of a session's commands. Claude Code has a folder there for each folder it ever worked in, 690 on
// Dec 31, and to go through them all for each chat at work every two seconds took a tenth of a processor, nearly all the server did. So where a session's folder
// is stays known, and one that has none yet (no command so far) is looked for again after a while.
func sessionOutputs(session string) (files []string) {
	outputs.Lock()
	defer outputs.Unlock()
	at, known := outputs.dirs[session]
	if wait := outputFind; !known || time.Since(at.looked) > wait && (len(at.dirs) == 0 || time.Since(at.looked) > 6*wait) { // the chat's folder may have got another name
		if outputs.dirs == nil {
			outputs.dirs = map[string]outputDirs{}
		}
		for id, d := range outputs.dirs {
			if time.Since(d.looked) > time.Hour {
				delete(outputs.dirs, id)
			}
		}
		at = outputDirs{looked: time.Now()}
		tmp := claudeTmp()
		names, _ := os.ReadDir(tmp)
		for _, n := range names {
			dir := filepath.Join(tmp, n.Name(), session, "tasks")
			if _, err := os.Lstat(dir); err == nil {
				at.dirs = append(at.dirs, dir)
			}
		}
		outputs.dirs[session] = at
	}
	for _, dir := range at.dirs {
		names, _ := os.ReadDir(dir)
		for _, n := range names {
			if strings.HasSuffix(n.Name(), ".output") {
				files = append(files, filepath.Join(dir, n.Name()))
			}
		}
	}
	return files
}

type outputDirs struct {
	dirs   []string
	looked time.Time
}

var outputs struct {
	sync.Mutex
	dirs map[string]outputDirs // by the session
}

// stopRunaways ends the commands of the chat's Claude that have written more than most.
func (c *Chat) stopRunaways(most int64) {
	c.mu.Lock()
	p, session := c.proc, c.session()
	c.mu.Unlock()
	if p == nil || p.cmd == nil || p.cmd.Process == nil || session == "" {
		return
	}
	for _, f := range sessionOutputs(session) {
		st, err := os.Lstat(f) // an agent's is a link to its conversation
		if err != nil || !st.Mode().IsRegular() || st.Size() <= most || time.Since(st.ModTime()) > time.Minute {
			continue
		}
		pids, err := freezeWriters(f, p.cmd.Process.Pid, insideSandbox(p.cmd.Process.Pid))
		if err != nil {
			log.Printf("chat %s: a command's output has grown to %d MB, and what writes it can't be seen: %v", c.meta.ID[:8], st.Size()>>20, err)
		}
		if len(pids) == 0 {
			continue
		}
		// Before they end: Claude reads the file as soon as they do.
		if err := cutOutput(f, outputEnds, runawayNote(st.Size())); err != nil {
			log.Printf("chat %s: a command's output can't be cut: %v", c.meta.ID[:8], err)
		}
		for _, pid := range pids {
			syscall.Kill(pid, syscall.SIGKILL)
		}
		log.Printf("chat %s: a command is stopped, its output had grown to %d MB (%d programs)", c.meta.ID[:8], st.Size()>>20, len(pids))
	}
}

// ocStopRunaways: OpenCode's commands write into files too, with no limit. What writes there is its one helper for all commands (opencode-pty),
// so nobody is killed here: OpenCode is asked to end the command.
func (c *Chat) ocStopRunaways(most int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, sh := range c.oc.shells {
		if c.oc.srv == nil || sh.exit != nil || sh.file == "" || sh.ending {
			continue
		}
		st, err := os.Lstat(sh.file)
		if err != nil || !st.Mode().IsRegular() || st.Size() <= most {
			continue
		}
		sh.ending = true
		c.oc.shells[id] = sh
		log.Printf("chat %s: a command of OpenCode's is stopped, its output had grown to %d MB", c.meta.ID[:8], st.Size()>>20)
		go ocEndRunaway(c.oc.srv, c.meta.ID, id, sh.file)
	}
}

// ocEndRunaway cuts the file once the helper has written the rest: before, it would go on at its old place.
func ocEndRunaway(srv *ocServer, chat, id, file string) {
	ocCancel(srv, []string{id})
	size := int64(-1)
	for range 30 {
		st, err := os.Stat(file)
		if err != nil {
			return
		}
		if st.Size() == size {
			break
		}
		size = st.Size()
		time.Sleep(time.Second)
	}
	if err := cutOutput(file, outputEnds, runawayNote(size)); err != nil {
		log.Printf("chat %s: a command's output can't be cut: %v", chat[:8], err)
	}
}

func runawayNote(size int64) string {
	return fmt.Sprintf("[Lunokod stopped this command: its output had grown to %d MB and would have filled the disk. Only the beginning and the end of it are kept. "+
		"The usual cause: the command read \"the newest file\" of the folder with commands' outputs, which is its own output. Read an output by the file name you were given. "+
		"If a command really has that much to say, make it quieter.]", size>>20)
}

// freezeWriters halts all programs that have the file open for writing, but for Claude itself, so that they can be ended together.
func freezeWriters(path string, claude ...int) (pids []int, err error) {
	for range 5 { // one may have started another meanwhile
		all, err := writersOf(path)
		if err != nil {
			return pids, err
		}
		news := false
		for _, pid := range all {
			if slices.Contains(claude, pid) || pid == os.Getpid() || slices.Contains(pids, pid) {
				continue
			}
			if syscall.Kill(pid, syscall.SIGSTOP) == nil {
				pids, news = append(pids, pid), true
			}
		}
		if !news {
			break
		}
	}
	return pids, nil
}

// cutOutput leaves the file's two ends, with the note before and after them: of a command Claude waits for it's shown the beginning of a long
// output, of one in the background the end. The same file, not a new one: Claude may have it open.
func cutOutput(path string, ends int64, note string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	part := func(from, to int64) string {
		b := make([]byte, max(0, to-from))
		n, _ := f.ReadAt(b, from)
		return string(b[:n])
	}
	head, tail := part(0, min(ends, st.Size())), part(max(ends, st.Size()-ends), st.Size())
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err = f.WriteAt([]byte(note+"\n\n"+head+"\n\n[…]\n\n"+tail+"\n\n"+note+"\n"), 0)
	return err
}
