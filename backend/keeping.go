package main

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Files that mustn't be lost: written so that a lost power leaves the old one or the new one, never half of it; and one that
// can't be read is kept and taken from the daily copy (backup.go), never quietly begun anew.

// ownsState: this process is the server (or a command that works in its place), so it may put right what's saved.
var ownsState bool

// syncWrites is off in the tests: a sync takes 4 ms, and nobody pulls the plug there.
var syncWrites = true

// syncFile has the disk itself keep what was written (on a Mac F_FULLFSYNC).
func syncFile(f *os.File) error {
	if !syncWrites {
		return nil
	}
	return f.Sync()
}

// syncDir: so that a renamed or a new file is under its name after a lost power too.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		syncFile(d)
		d.Close()
	}
}

// writeAside replaces a file of ours whole; only the user reads it.
func writeAside(path string, data []byte) error { return writeWhole(path, data, 0o600) }

// writeWhole: two at once for the same file aren't kept apart, whoever calls it has a lock for that.
func writeWhole(path string, data []byte, mode os.FileMode) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	err = cmp.Or(err, f.Chmod(mode), syncFile(f)) // one left by a crash has its own mode
	if err = cmp.Or(err, f.Close()); err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

func damagedDir() string { return filepath.Join(stateDir, "damaged") }

// keepDamaged puts a copy of what a damaged file has into damaged/, once for the same content, and returns its path there.
func keepDamaged(path string, data []byte) string {
	rel, err := filepath.Rel(stateDir, path)
	if err != nil {
		rel = filepath.Base(path)
	}
	sum := sha256.Sum256(data)
	mark := fmt.Sprintf("%s-%x", strings.ReplaceAll(rel, string(filepath.Separator), "-"), sum[:4])
	if had, _ := filepath.Glob(filepath.Join(damagedDir(), "*-"+mark)); len(had) > 0 {
		return had[0]
	}
	os.MkdirAll(damagedDir(), 0o700)
	to := filepath.Join(damagedDir(), time.Now().Format("20060102-150405")+"-"+mark)
	if err := writeAside(to, data); err != nil {
		log.Printf("%s is damaged, and no copy of it can be kept: %v", path, err)
		return path
	}
	return to
}

// mend is for a file that's there and makes no sense: it's kept in damaged/, and the latest good one among the daily copies
// takes its place. from is that copy's name; nil when there's none, and then the damaged file stays where it is.
func mend(path string, good func([]byte) bool) (data []byte, from string) {
	if !ownsState {
		return nil, ""
	}
	if bad, err := os.ReadFile(path); err == nil {
		log.Printf("%s is DAMAGED (%d bytes); kept as %s", path, len(bad), keepDamaged(path, bad))
	}
	rel, err := filepath.Rel(stateDir, path)
	if err != nil {
		return nil, ""
	}
	for _, b := range backups() {
		old, err := b.read(rel)
		if err != nil || !good(old) {
			continue
		}
		if err := writeAside(path, old); err != nil {
			log.Printf("%s can't be put back: %v", path, err)
			return nil, ""
		}
		log.Printf("%s is back from the copy of %s", path, b.name)
		return old, b.name
	}
	log.Printf("%s: no copy of it", path)
	return nil, ""
}
