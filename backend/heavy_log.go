package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// What heavy commands really took (hgm-t573fr): what they ask for was set by eye at first, and each gigabyte too many keeps others waiting.
// `hegemon heavy` writes a line for each: how long it waited and for what, how long it ran, the most memory all its programs had at once.
// docs/testing.md, What heavy commands take.

const heavyLogMost = 1 << 20 // then it becomes heavy.old.jsonl, and the one before that goes

var watchEvery = time.Second

func heavyLogFile() string { return filepath.Join(lineDir(), "heavy.jsonl") }

type heavyRun struct {
	At     string           `json:"at"` // when it came
	Cmd    string           `json:"cmd"`
	Dir    string           `json:"dir"`
	Asked  int64            `json:"asked_mb"`
	Waited int64            `json:"waited_s"`
	For    map[string]int64 `json:"waited_for_s,omitempty"` // memory, disk, cpu, turn
	Ran    int64            `json:"ran_s"`
	Code   int              `json:"code"` // -1: ended by a signal, or not run at all
	Peak   int64            `json:"peak_mb,omitempty"`
	Beside int64            `json:"xcode_mb,omitempty"` // of the peak: Xcode's services that aren't its children
	Most   []string         `json:"most,omitempty"`     // the largest programs at the peak
}

func (r heavyRun) write() {
	data, _ := json.Marshal(r)
	f, err := os.OpenFile(filepath.Join(lineDir(), "heavy.lock"), os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return // a sandbox: it's only for our own reckoning
	}
	defer f.Close()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX) != nil {
		return
	}
	path := heavyLogFile()
	if st, err := os.Lstat(path); err == nil && st.Size() > heavyLogMost {
		os.Rename(path, strings.TrimSuffix(path, ".jsonl")+".old.jsonl")
	}
	if out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND|syscall.O_NOFOLLOW, 0o600); err == nil {
		out.Write(append(data, '\n'))
		out.Close()
	}
}

// memoryWatch adds up the memory of a command's programs, once a second.
type memoryWatch struct {
	root   int
	mark   string // in the environment of all it starts, also of what left its tree
	before map[int]int64
	ours   map[int]bool // of those that aren't its children: whether they are its own
	stop   chan struct{}
	done   chan struct{}

	peak, beside int64
	most         []string
}

// ofXcode: launchd starts these, or they stay for the next build. One that was there counts by what it has grown.
func ofXcode(p process) bool {
	return p.parent == 1 && (strings.Contains(p.cmd, ".app/Contents/Developer/") || strings.Contains(p.cmd, ".app/Contents/SharedFrameworks/") || strings.Contains(p.cmd, "/CoreSimulator.framework/"))
}

func watchMemory(root int, mark string, before []process) *memoryWatch {
	w := &memoryWatch{root: root, mark: mark, before: map[int]int64{}, ours: map[int]bool{}, stop: make(chan struct{}), done: make(chan struct{})}
	for _, p := range before {
		if p.parent == 1 {
			w.ours[p.pid] = false
			if ofXcode(p) {
				w.before[p.pid] = processMemory(p.pid)
			}
		}
	}
	go func() {
		defer close(w.done)
		for {
			w.look(processes())
			select {
			case <-w.stop:
				return
			case <-time.After(watchEvery):
			}
		}
	}()
	return w
}

func (w *memoryWatch) end() {
	close(w.stop)
	<-w.done
}

func (w *memoryWatch) look(table []process) {
	type one struct {
		name string
		size int64
	}
	var all []one
	var sum, beside int64
	seen, xcode := map[int]bool{}, false
	add := func(p process) {
		if seen[p.pid] {
			return
		}
		seen[p.pid] = true
		prog, _, _ := strings.Cut(p.cmd, " ")
		name := filepath.Base(prog)
		xcode = xcode || name == "xcodebuild"
		size := processMemory(p.pid)
		sum += size
		all = append(all, one{name, size})
	}
	for _, p := range table {
		if p.pid == w.root {
			for _, x := range treeOf(p, table) {
				add(x)
			}
		}
	}
	for _, p := range table {
		if p.parent != 1 {
			continue
		}
		own, known := w.ours[p.pid]
		if !known {
			own = strings.Contains(processEnv(p.pid)+" ", " "+heavyEnv+"="+w.mark+" ")
			w.ours[p.pid] = own
		}
		if own {
			for _, x := range treeOf(p, table) {
				add(x)
			}
		}
	}
	if xcode {
		for _, p := range table {
			if ofXcode(p) && !seen[p.pid] {
				if size := processMemory(p.pid) - w.before[p.pid]; size > 0 {
					beside += size
				}
			}
		}
	}
	if sum+beside <= w.peak {
		return
	}
	w.peak, w.beside, w.most = sum+beside, beside, nil
	slices.SortFunc(all, func(a, b one) int { return cmp.Compare(b.size, a.size) })
	for _, x := range all[:min(len(all), 5)] {
		w.most = append(w.most, fmt.Sprintf("%s %d", x.name, x.size>>20))
	}
}

// heavyLogText sums the records up by command, for setting what the scripts ask for.
func heavyLogText() string {
	type sum struct {
		name              string
		runs              int
		asked, peak       int64
		peaks, ran, waits []int64
	}
	by := map[string]*sum{}
	var list []*sum
	old, _ := os.ReadFile(strings.TrimSuffix(heavyLogFile(), ".jsonl") + ".old.jsonl")
	now, _ := os.ReadFile(heavyLogFile())
	for l := range bytes.Lines(append(old, now...)) {
		var r heavyRun
		if json.Unmarshal(l, &r) != nil {
			continue
		}
		name := heavyName(r.Cmd)
		s := by[name]
		if s == nil {
			s = &sum{name: name}
			by[name], list = s, append(list, s)
		}
		s.runs++
		s.asked = r.Asked
		s.peak = max(s.peak, r.Peak)
		s.peaks, s.ran, s.waits = append(s.peaks, r.Peak), append(s.ran, r.Ran), append(s.waits, r.Waited)
	}
	if len(list) == 0 {
		return "nothing written down yet"
	}
	middle := func(l []int64) int64 { slices.Sort(l); return l[len(l)/2] }
	slices.SortFunc(list, func(a, b *sum) int { return cmp.Compare(b.runs, a.runs) })
	var b strings.Builder
	b.WriteString("MB asked last / MB at most / MB usually, seconds it usually ran / waited, runs, command:\n")
	for _, s := range list[:min(len(list), 40)] {
		fmt.Fprintf(&b, "%6d %6d %6d %5d %5d %4d  %s\n", s.asked, s.peak, middle(s.peaks), middle(s.ran), middle(s.waits), s.runs, s.name)
	}
	return strings.TrimSpace(b.String())
}

// heavyName is the command without the folders, so that the copies of a project count together.
func heavyName(cmd string) string {
	w := strings.Fields(cmd)
	for i := range w {
		if strings.Contains(w[i], "/") && !strings.Contains(w[i], "=") {
			w[i] = filepath.Base(strings.Trim(w[i], `'"`))
		}
	}
	return clip(strings.Join(w, " "), 110)
}
