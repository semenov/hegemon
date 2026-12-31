package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Whether somebody uses what a finished task has made (hgm-vzf8mz). Data can't be made again, so while there's any sign of use it stays.
//   - What still runs shows no sign when it's used without a restart. So it's turned off first, which loses nothing, and goes only a
//     week later: whoever needs it starts it again, and that is seen.
//   - A volume, a network and an image go by the containers that are on them.
//   - A machine that can't be asked stays, and its state says so (madeUnsure).
//   - Nothing goes that a task under way speaks of.

// errOff: a machine of multipass shows its key only while it's on.
var errOff = errors.New("it's off, so it can't say who it is")

var madeProcesses = processes // a variable for the tests

// tidyUse is the end of tidyOne for what's there and is the same: m as it's to be noted.
func (c *Chat) tidyUse(t Todo, m MadeThing, used madeUse, use scratchUse, now time.Time) MadeThing {
	settled := use.over > 0 && !use.needed && now.UnixMilli() > use.over+madeSlack.Milliseconds()
	since := time.UnixMilli(max(use.over, m.Stopped)).Add(madeSlack)
	switch m.Kind {
	case mkVolume, mkNetwork, mkImage:
		wait, theirs, err := m.held(now)
		if err != nil {
			return m
		}
		if len(wait) > 0 && m.Kind == mkVolume {
			m.By = strings.Join(wait, " ")
		}
		if theirs && settled {
			m.State = madeUsed
			return m
		}
		if theirs || len(wait) > 0 {
			return m
		}
	case mkVM:
		power := "off"
		if used.on {
			power = "on"
		}
		if settled && (m.Power != "" && m.Power != power || !used.on && used.last.After(since)) { // somebody has turned it on or off
			m.State = madeUsed
			return m
		}
		m.Power = power
	}
	if !settled || !c.madeDue(t, m, use, now) {
		return m
	}
	if used.on {
		if m.atWork(used) {
			m.State = madeUsed
			return m
		}
		began := time.Now()
		if err := m.turnOff(); err != nil {
			m.Trouble = clip(oneLine(err.Error()), 300)
			return m
		}
		m.Stopped, m.Trouble = now.Add(time.Since(began)).UnixMilli(), ""
		if m.Power != "" {
			m.Power = "off"
		}
		log.Printf("task %s: %s %s turned off: its task is over", t.Key, m.Kind, m.ID)
		if _, _, err := m.look(); errors.Is(err, errGone) { // docker run --rm
			m.State = madeRemoved
		}
		return m
	}
	// Turned off after the task, by whomever: a week to start it again.
	if off := max(m.Stopped, used.ended.UnixMilli()); off > use.over+madeSlack.Milliseconds() && now.Sub(time.UnixMilli(off)) < scratchLong {
		return m
	}
	if m.Tool == "multipass" {
		if m.State = m.wakeMultipass(since); m.State != "" {
			return m
		}
	}
	if err := m.remove(); err != nil {
		m.Trouble = clip(oneLine(err.Error()), 300)
		return m
	}
	if _, _, err := m.look(); !errors.Is(err, errGone) {
		m.Trouble = "it's still there"
		return m
	}
	m.State = madeRemoved
	log.Printf("task %s: %s %s removed: its task is over", t.Key, m.Kind, m.ID)
	return m
}

// held: the containers there are on a volume, a network or an image, on or off. wait: those the app itself is still to remove; theirs:
// there's another, or there was one on the volume that somebody else has taken away since: `docker compose down`, and the data is to stay.
func (m MadeThing) held(now time.Time) (wait []string, theirs bool, err error) {
	by := map[string]string{mkVolume: "volume=", mkNetwork: "network=", mkImage: "ancestor="}[m.Kind] + m.ID
	s, err := docker(m.Host, "ps", "-a", "--no-trunc", "--filter", by, "--format", "{{.ID}}")
	if err != nil {
		return nil, false, err
	}
	on := strings.Fields(s)
	if len(on) == 0 && m.By == "" {
		return nil, false, nil
	}
	noted := map[string]MadeThing{}
	for _, c := range allChats() {
		c.mu.Lock()
		for _, list := range [][]Todo{c.todos, c.doneTodos} {
			for _, t := range list {
				for _, o := range t.Made {
					if o.Kind == mkContainer {
						noted[o.ID] = o
					}
				}
			}
		}
		c.mu.Unlock()
	}
	for _, id := range on {
		if o, ok := noted[id]; ok && o.State == "" {
			wait = append(wait, id)
		} else {
			theirs = true
		}
	}
	if len(on) == 0 {
		for _, id := range strings.Fields(m.By) {
			switch o := noted[id]; {
			case o.State != madeRemoved:
				theirs = true
			case o.Stopped > 0 && now.Sub(time.UnixMilli(o.Stopped)) < scratchLong: // one of --rm goes at once, its data waits
				wait = append(wait, id)
			}
		}
	}
	return wait, theirs, nil
}

// atWork: somebody is in it, or connected to it, this moment.
func (m MadeThing) atWork(use madeUse) bool {
	into := []string{"exec", "attach", "shell", "ssh"}
	for _, p := range madeProcesses() {
		f := strings.Fields(p.cmd)
		if len(f) < 2 {
			continue
		}
		mine := slices.ContainsFunc(f[1:], func(w string) bool {
			return w == m.ID || m.Name != "" && w == m.Name || m.Kind == mkContainer && len(w) >= 12 && strings.HasPrefix(m.ID, w)
		})
		switch filepath.Base(f[0]) {
		case "docker", "multipass", "tart", "limactl":
			if mine && slices.ContainsFunc(f[1:], func(w string) bool { return slices.Contains(into, w) }) {
				return true
			}
		case "ssh":
			if m.Tool == "limactl" && slices.Contains(f, "lima-"+m.Name) {
				return true
			}
		}
	}
	connected := func(at string, is func(from, to string) bool) bool {
		s, _ := madeRun(madeLook, nil, "lsof", "-nP", "-iTCP"+at, "-sTCP:ESTABLISHED", "-Fn") // an error if there's none
		return slices.ContainsFunc(strings.Split(s, "\n"), func(l string) bool {
			from, to, ok := strings.Cut(strings.TrimPrefix(l, "n"), "->")
			return ok && strings.HasPrefix(l, "n") && is(from, to)
		})
	}
	if use.ip != "" {
		return connected("@"+use.ip, func(string, string) bool { return true })
	}
	return slices.ContainsFunc(use.ports, func(port string) bool {
		return connected(":"+port, func(from, to string) bool { // not one to the same port of a server elsewhere
			return strings.HasSuffix(from, ":"+port) || to == "127.0.0.1:"+port || to == "[::1]:"+port
		})
	})
}

func (m MadeThing) turnOff() (err error) {
	const long = 3 * time.Minute
	switch {
	case m.Kind == mkContainer:
		_, err = madeRun(long, nil, "docker", "-H", m.Host, "stop", m.ID)
	case m.Tool == "multipass":
		_, err = madeRun(long, nil, m.Tool, "stop", m.ID)
	default:
		_, err = madeRun(long, m.vmEnv(), m.Tool, "stop", filepath.Base(m.ID))
	}
	return err
}

func (m MadeThing) vmEnv() []string {
	if m.Tool == "tart" {
		return []string{"TART_HOME=" + filepath.Dir(filepath.Dir(m.ID))}
	}
	return []string{"LIMA_HOME=" + filepath.Dir(m.ID)}
}

// vmUse is whether a machine of tart or lima is on, and when anything in its folder was last written, its disk above all.
func (m MadeThing) vmUse() (use madeUse, err error) {
	found := false
	if m.Tool == "tart" {
		var in []struct {
			Name, Source, State string
			Running             bool
		}
		s, err := madeRun(madeLook, m.vmEnv(), "tart", "list", "--format", "json")
		if err == nil {
			err = json.Unmarshal([]byte(s), &in)
		}
		if err != nil {
			return use, err
		}
		for _, v := range in {
			if v.Name == filepath.Base(m.ID) && !strings.EqualFold(v.Source, "oci") {
				found, use.on = true, v.Running || strings.EqualFold(v.State, "running")
			}
		}
	} else {
		s, err := madeRun(madeLook, m.vmEnv(), "limactl", "list", "--json")
		if err != nil {
			return use, err
		}
		for d := json.NewDecoder(strings.NewReader(s)); ; {
			var v struct{ Name, Status string }
			if err := d.Decode(&v); err == io.EOF {
				break
			} else if err != nil {
				return use, err
			}
			if v.Name == filepath.Base(m.ID) {
				found, use.on = true, strings.EqualFold(v.Status, "running")
			}
		}
	}
	if !found {
		return use, fmt.Errorf("%s doesn't list it", m.Tool)
	}
	in, err := os.ReadDir(m.ID)
	for _, e := range in {
		if st, err := e.Info(); err == nil && st.Mode().IsRegular() && st.ModTime().After(use.last) {
			use.last = st.ModTime()
		}
	}
	if err == nil && use.last.IsZero() {
		err = errors.New("nothing in its folder tells when it was used")
	}
	return use, err
}

var bootDate = regexp.MustCompile(`\d{4}-\d\d-\d\d \d\d:\d\d:\d\d`)

// wakeMultipass starts a machine that is about to go, since only then it can tell which one it is and when it has run: "" if it's the
// same and hasn't since then. Else it's turned off again, and stays.
func (m MadeThing) wakeMultipass(since time.Time) string {
	const long = 3 * time.Minute
	state := madeUnsure
	if _, err := madeRun(long, nil, "multipass", "start", m.ID); err != nil {
		log.Printf("machine %s stays: %v", m.ID, err)
		return state
	}
	now, _, err := m.look()
	if err == nil && !m.same(now) {
		state = madeOther
	} else if err == nil {
		var s string
		s, err = madeRun(time.Minute, nil, "multipass", "exec", m.ID, "--", "env", "TZ=UTC", "LC_ALL=C", "journalctl", "--list-boots", "--no-pager")
		var boots [][]string
		for _, l := range strings.Split(s, "\n") {
			if d := bootDate.FindAllString(l, -1); len(d) > 0 {
				boots = append(boots, d)
			}
		}
		if err == nil && len(boots) < 2 { // the last is this one
			err = errors.New("it doesn't say when it has run")
		}
		if err == nil {
			state = ""
			for _, d := range slices.Concat(boots[:len(boots)-1]...) {
				if at, _ := time.Parse(time.DateTime, d); at.After(since) {
					state = madeUsed
				}
			}
		}
	}
	if err != nil {
		log.Printf("machine %s stays: %v", m.ID, err)
	}
	if state != "" {
		madeRun(long, nil, "multipass", "stop", m.ID)
	}
	return state
}

// words is what a conversation would call it.
func (m MadeThing) words() (out []string) {
	switch m.Kind {
	case mkContainer, mkNetwork:
		out = []string{m.Name, m.ID, m.ID[:min(12, len(m.ID))]}
	case mkProcess: // its name is a whole command
		out = []string{m.ID}
	case mkImage:
		out = []string{strings.TrimSuffix(m.ID, ":latest")}
	default:
		out = []string{m.Name, m.ID}
	}
	return slices.DeleteFunc(out, func(s string) bool { return s == "" })
}

// spokenOf: a task that has begun and isn't done, or a chat of the project that's at work, has it in its conversation. A word too common
// only makes it wait. No lock held.
func (c *Chat) spokenOf(m MadeThing, but string) bool {
	var at []*Chat
	c.mu.Lock()
	busy := c.busy()
	var begun []string
	for _, t := range c.todos {
		if t.Room != "" && t.Room != but {
			begun = append(begun, t.Room)
		}
	}
	c.mu.Unlock()
	if busy {
		at = append(at, c)
	}
	for _, r := range openRooms() {
		r.mu.Lock()
		if r.meta.Of == c.meta.ID && r.meta.ID != but && !slices.Contains(begun, r.meta.ID) && (r.busy() || len(r.state.Background) > 0) {
			at = append(at, r)
		}
		r.mu.Unlock()
	}
	for _, id := range begun {
		r := getChat(id)
		if r == nil {
			return true // it can't be read, so nobody knows
		}
		at = append(at, r)
	}
	words := m.words()
	for _, r := range at {
		if r.speaksOf(words) {
			return true
		}
	}
	return false
}

func (c *Chat) speaksOf(words []string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for it := range c.backward() {
		for _, s := range []string{it.Text, string(it.Input), it.InputRaw, it.Result, it.Summary} {
			if slices.ContainsFunc(words, func(w string) bool { return namesIt(s, w) }) {
				return true
			}
		}
	}
	return false
}

// namesIt: not as a part of a longer name.
func namesIt(s, w string) bool {
	part := func(b byte) bool {
		return b == '_' || b == '-' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	for from := 0; ; {
		i := strings.Index(s[from:], w)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(w)
		before := i == 0 || !part(s[i-1]) || i > 1 && s[i-2] == '\\' // \n in a tool's input
		if before && (end == len(s) || !part(s[end])) {
			return true
		}
		from = i + 1
	}
}
