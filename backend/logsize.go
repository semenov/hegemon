package main

import (
	"log"
	"os"
	"time"
)

// The server's log, a limit to its size (Dec 25: it only grew, 7.6 MB in 20 days). launchd and systemd open the file and give it
// to us as stdout and stderr; those already installed too, so it's done here rather than in their settings: past maxLog the file is
// put aside as hegemon.log.1, over the one before, and stdout and stderr go on in a new one, a panic's words too. A service that
// starts again opens hegemon.log by its name. A server whose output goes elsewhere (a scratch one) isn't touched.

const maxLog = 10 << 20

func watchLog() {
	for {
		if err := trimLog(logPath(), maxLog, os.Stdout, os.Stderr); err != nil {
			log.Printf("the log: %v", err)
		}
		time.Sleep(time.Minute)
	}
}

// trimLog puts the log aside if it's longer than most, and turns those of outs that write to it to a new one.
func trimLog(path string, most int64, outs ...*os.File) error {
	at, err := os.Stat(path)
	if err != nil || at.Size() <= most {
		return nil // none: we write elsewhere
	}
	var ours []*os.File
	for _, f := range outs {
		if fi, err := f.Stat(); err == nil && os.SameFile(fi, at) {
			ours = append(ours, f)
		}
	}
	if len(ours) == 0 {
		return nil
	}
	if err := os.Rename(path, path+".1"); err != nil {
		return err
	}
	next, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, at.Mode().Perm())
	if err != nil {
		os.Rename(path+".1", path) // on in the old one
		return err
	}
	defer next.Close()
	for _, f := range ours {
		if err := dupTo(int(next.Fd()), int(f.Fd())); err != nil {
			return err
		}
	}
	log.Printf("the log had grown to %d MB: what was before is in %s", at.Size()>>20, path+".1")
	return nil
}
