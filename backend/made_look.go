package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// What tasks make outside the project's folder (made.go), as the programs that keep it tell: which there are, whether one is
// still the very same, how it's removed. Each is known by what no other can have after it: a container, a network and a simulator by
// their ID, a volume by its name and when it was made, an image by its name and content, a process by its number and start, a
// virtual machine by its folder and when that was made (multipass: the key its ssh shows).

const (
	mkContainer = "container"
	mkImage     = "image"
	mkVolume    = "volume"
	mkNetwork   = "network"
	mkSimulator = "simulator"
	mkVM        = "vm"
	mkProcess   = "process"
	mkElsewhere = "elsewhere" // in a cloud, on another computer: only shown
)

// MadeThing is one of them, noted for the task.
type MadeThing struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	State string `json:"state,omitempty"` // "" it's there; see below
	Why   string `json:"why,omitempty"`   // kept: why, in the agent's words
	// The last try to remove it failed, in the words of the program that said so.
	Trouble string `json:"trouble,omitempty"`
	At      int64  `json:"at"`              // noted, unix ms
	Ended   int64  `json:"ended,omitempty"` // since when it's in this state

	Tool string `json:"tool,omitempty"` // of a virtual machine: tart, multipass, limactl
	Host string `json:"host,omitempty"` // Docker's address
	Born int64  `json:"born,omitempty"` // made, unix ms
	Mark string `json:"mark,omitempty"` // an image's content, the key a machine's ssh shows
	Copy int    `json:"copy,omitempty"` // the copy of the project it was made in

	// How it stood at the last look after the task (made_use.go).
	Stopped int64  `json:"stopped,omitempty"` // turned off by the server, unix ms: it goes a week later if nobody starts it
	Power   string `json:"power,omitempty"`   // of a virtual machine: on, off
	By      string `json:"by,omitempty"`      // the containers on a volume that the server was to remove
}

const (
	madeKept    = "kept"    // on purpose
	madeGone    = "gone"    // removed by the agent, or gone by itself
	madeRemoved = "removed" // by the server
	madeUsed    = "used"    // somebody has used it since, so it stays
	madeUnsure  = "unsure"  // a virtual machine that can't tell whether anybody has used it since, so it stays
	madeOther   = "other"   // under its name there's something else now, which stays
)

func (m MadeThing) label() string {
	if m.Kind == mkElsewhere {
		return m.Name
	}
	return m.Kind + " " + m.short()
}

func (m MadeThing) short() string {
	id := m.ID
	if m.Kind == mkContainer || m.Kind == mkNetwork {
		id = id[:min(12, len(id))]
	}
	if m.Name != "" && m.Name != m.ID {
		return m.Name + " (" + id + ")"
	}
	return id
}

// calls runs a program for its answer. A variable for the tests.
var madeRun = func(limit time.Duration, env []string, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.WaitDelay = time.Second
	var errs strings.Builder
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err != nil {
		if s := strings.TrimSpace(errs.String()); s != "" {
			err = errors.New(clip(oneLine(s), 300))
		}
	}
	return strings.Trim(string(out), "\r\n"), err // not the tabs: an empty field at the end counts
}

const madeLook = 15 * time.Second

func docker(host string, args ...string) (string, error) {
	return madeRun(madeLook, nil, "docker", append([]string{"-H", host}, args...)...)
}

// dockerHost is where this shell's docker goes.
func dockerHost() string {
	if h := os.Getenv("DOCKER_HOST"); h != "" && os.Getenv("DOCKER_CONTEXT") == "" {
		return h
	}
	h, _ := madeRun(madeLook, nil, "docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	return h
}

func dockerHere(host string) bool { return strings.HasPrefix(host, "unix://") }

func vmHome(tool string) string {
	if tool == "tart" {
		return filepath.Join(envOr("TART_HOME", filepath.Join(homeDir, ".tart")), "vms")
	}
	return envOr("LIMA_HOME", filepath.Join(homeDir, ".lima"))
}

// thingsNow is all of these kinds that there are on this computer, by kind and ID. A program that doesn't answer is left out, with
// its kinds: what's new can't be told then.
func thingsNow(tools []string, host string) map[string]map[string]MadeThing {
	all := map[string]map[string]MadeThing{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	list := func(kind, tool string, get func() ([]MadeThing, error)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			things, err := get()
			if err != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			key := kind + " " + tool
			all[key] = map[string]MadeThing{}
			for _, m := range things {
				m.Kind, m.Tool = kind, tool
				if m.ID != "" {
					all[key][m.ID] = m
				}
			}
		}()
	}
	// ID and name, with a tab between.
	lines := func(args ...string) func() ([]MadeThing, error) {
		return func() (out []MadeThing, err error) {
			s, err := docker(host, args...)
			for _, l := range strings.Split(s, "\n") {
				id, name, _ := strings.Cut(l, "\t")
				out = append(out, MadeThing{ID: id, Name: name, Host: host})
			}
			return out, err
		}
	}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			continue
		}
		switch tool {
		case "docker":
			if !dockerHere(host) {
				continue
			}
			list(mkContainer, "", lines("ps", "-a", "--no-trunc", "--format", "{{.ID}}\t{{.Names}}"))
			list(mkVolume, "", lines("volume", "ls", "--format", "{{.Name}}"))
			list(mkNetwork, "", lines("network", "ls", "--no-trunc", "--format", "{{.ID}}\t{{.Name}}"))
			list(mkImage, "", func() ([]MadeThing, error) {
				in, err := lines("image", "ls", "--no-trunc", "--format", "{{.ID}}\t{{.Repository}}:{{.Tag}}")()
				for i, m := range in {
					if !strings.Contains(m.Name, "<none>") {
						in[i].ID, in[i].Name = m.Name, ""
					} else {
						in[i].Name = ""
					}
				}
				return in, err
			})
		case "xcrun":
			list(mkSimulator, "", func() (out []MadeThing, err error) {
				sims, err := simulators()
				for _, s := range sims {
					out = append(out, MadeThing{ID: s.UDID, Name: s.Name})
				}
				return out, err
			})
		case "multipass":
			list(mkVM, tool, func() (out []MadeThing, err error) {
				in, err := multipassList()
				for _, m := range in {
					out = append(out, MadeThing{ID: m.Name})
				}
				return out, err
			})
		case "tart", "limactl":
			list(mkVM, tool, func() (out []MadeThing, err error) {
				in, err := os.ReadDir(vmHome(tool))
				if os.IsNotExist(err) {
					return nil, nil
				}
				for _, e := range in {
					if e.IsDir() && !strings.HasPrefix(e.Name(), "_") && !strings.HasPrefix(e.Name(), ".") {
						out = append(out, MadeThing{ID: filepath.Join(vmHome(tool), e.Name()), Name: e.Name()})
					}
				}
				return out, err
			})
		}
	}
	wg.Wait()
	return all
}

var madeTools = []string{"docker", "xcrun", "multipass", "tart", "limactl"}

type simulator struct {
	UDID  string    `json:"udid"`
	Name  string    `json:"name"`
	State string    `json:"state"`
	Data  string    `json:"dataPath"`
	Used  time.Time `json:"lastUsedAt"`
}

func simulators() ([]simulator, error) {
	if !hasSimulators {
		return nil, errors.New("no simulators here")
	}
	s, err := madeRun(30*time.Second, nil, "xcrun", "simctl", "list", "devices", "-j")
	if err != nil {
		return nil, err
	}
	var in struct{ Devices map[string][]simulator }
	if err := json.Unmarshal([]byte(s), &in); err != nil {
		return nil, err
	}
	return slices.Concat(slices.Collect(maps.Values(in.Devices))...), nil
}

type multipassVM struct {
	Name, State string
	IPv4        []string
}

// multipassList is the machines there are, without those only waiting to be purged.
func multipassList() ([]multipassVM, error) {
	s, err := madeRun(30*time.Second, nil, "multipass", "list", "--format", "json")
	if err != nil {
		return nil, err
	}
	var in struct{ List []multipassVM }
	if err := json.Unmarshal([]byte(s), &in); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(in.List, func(m multipassVM) bool { return strings.EqualFold(m.State, "deleted") }), nil
}

// errGone: it isn't there. Any other error of look: it can't be told now.
var errGone = errors.New("it isn't there")

// madeUse is what else a look tells.
type madeUse struct {
	last    time.Time // it was started, or used
	project string    // of Docker's compose
	from    string    // the folder of that
	on      bool      // a container or a virtual machine: it runs
	ended   time.Time // when a container ended
	ports   []string  // of this computer that lead to it
	ip      string    // its address
}

// look finds the thing by its ID (a short one, or a name, when it's being noted) and says what it is now.
func (m MadeThing) look() (now MadeThing, use madeUse, err error) {
	now = MadeThing{Kind: m.Kind, ID: m.ID, Name: m.Name, Tool: m.Tool, Host: m.Host}
	noSuch := func(err error) error {
		if s := strings.ToLower(err.Error()); strings.Contains(s, "no such") || strings.Contains(s, "not found") {
			return errGone
		}
		return err
	}
	inspect := func(kind, format string) ([]string, error) {
		s, err := docker(m.Host, kind, "inspect", "--format", format, m.ID)
		if err != nil {
			return nil, noSuch(err)
		}
		f := strings.Split(s, "\t")
		if len(f) != strings.Count(format, "\t")+1 {
			return nil, fmt.Errorf("docker %s inspect: %s", kind, clip(s, 100))
		}
		return f, nil
	}
	date := func(s string) time.Time {
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil { // older ones print it so
			t, _ = time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", s)
		}
		return t
	}
	const composes = "\t{{index .Labels \"com.docker.compose.project\"}}"
	switch m.Kind {
	case mkContainer:
		f, err := inspect("container", "{{.Id}}\t{{.Name}}\t{{.Created}}\t{{.State.StartedAt}}\t{{index .Config.Labels \"com.docker.compose.project\"}}\t{{index .Config.Labels \"com.docker.compose.project.working_dir\"}}\t{{.State.Running}}\t{{.State.FinishedAt}}\t{{range .NetworkSettings.Ports}}{{range .}}{{.HostPort}} {{end}}{{end}}")
		if err != nil {
			return now, use, err
		}
		now.ID, now.Name, now.Born = f[0], strings.TrimPrefix(f[1], "/"), date(f[2]).UnixMilli()
		use = madeUse{last: date(f[3]), project: f[4], from: f[5], on: f[6] == "true", ended: date(f[7]), ports: slices.Compact(strings.Fields(f[8]))}
	case mkNetwork:
		f, err := inspect("network", "{{.Id}}\t{{.Name}}\t{{.Created}}"+composes)
		if err != nil {
			return now, use, err
		}
		now.ID, now.Name, now.Born, use.project = f[0], f[1], date(f[2]).UnixMilli(), f[3]
	case mkVolume:
		f, err := inspect("volume", "{{.Name}}\t{{.CreatedAt}}"+composes)
		if err != nil {
			return now, use, err
		}
		now.ID, now.Name, now.Born, use.project = f[0], "", date(f[1]).UnixMilli(), f[2]
	case mkImage:
		f, err := inspect("image", "{{.Id}}\t{{.Created}}")
		if err != nil {
			return now, use, err
		}
		now.Mark, now.Name = f[0], ""
		if strings.HasPrefix(f[0], "sha256:"+strings.TrimPrefix(m.ID, "sha256:")) { // it was named by its ID
			now.ID = f[0]
		} else if !strings.Contains(m.ID[strings.LastIndex(m.ID, "/")+1:], ":") {
			now.ID += ":latest"
		}
		now.Born = date(f[1]).UnixMilli()
	case mkSimulator:
		sims, err := simulators()
		if err != nil {
			return now, use, err
		}
		i := slices.IndexFunc(sims, func(s simulator) bool { return strings.EqualFold(s.UDID, m.ID) })
		if i < 0 {
			return now, use, errGone
		}
		now.ID, now.Name, use.last = sims[i].UDID, sims[i].Name, sims[i].Used
		now.Born = folderBorn(filepath.Dir(sims[i].Data))
	case mkVM:
		if m.Tool == "multipass" {
			return m.lookMultipass()
		}
		if !filepath.IsAbs(m.ID) {
			now.ID = filepath.Join(vmHome(m.Tool), m.ID)
		}
		if now.Name = filepath.Base(now.ID); !there(now.ID) {
			return now, use, errGone
		}
		now.Born = folderBorn(now.ID)
	case mkProcess:
		pid, _ := strconv.Atoi(m.ID)
		start, cmd, err := processStart(pid)
		if err != nil {
			return now, use, err
		}
		now.Born, now.Name = start.UnixMilli(), clip(oneLine(cmd), 200)
	default:
		return now, use, errors.New("nothing here can look at that")
	}
	return now, use, nil
}

// lookMultipass knows a machine by the key its ssh shows to everybody: made at its first start, no other has it. Not by `multipass
// exec`: that goes into the machine by itself, and macOS doesn't always let it from under the server ("No route to host"), while
// Apple's own ssh-keyscan may. So its age isn't known here (multipassBorn).
func (m MadeThing) lookMultipass() (now MadeThing, use madeUse, err error) {
	now = m
	now.State, now.Mark, now.Born = "", "", 0
	in, err := multipassList()
	if err != nil {
		return now, use, err
	}
	i := slices.IndexFunc(in, func(v multipassVM) bool { return v.Name == m.ID })
	if i < 0 {
		return now, use, errGone
	}
	if !strings.EqualFold(in[i].State, "running") || len(in[i].IPv4) == 0 {
		return now, use, errOff
	}
	ip := in[i].IPv4[0] // the others are networks inside it
	s, err := madeRun(madeLook, nil, "/usr/bin/ssh-keyscan", "-T", "10", "-t", "ed25519", ip)
	for _, l := range strings.Split(s, "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[0] == ip && f[1] == "ssh-ed25519" {
			now.Mark, use.on, use.ip = f[2], true, ip
			return now, use, nil
		}
	}
	if err == nil {
		err = errors.New("no answer")
	}
	return now, use, fmt.Errorf("the machine's ssh doesn't show its key: %w", err)
}

// multipassBorn is when the machine was made, unix ms. Only the machine itself tells.
func multipassBorn(name string) (int64, error) {
	s, err := madeRun(time.Minute, nil, "multipass", "exec", name, "--", "stat", "-c", "%Y", "/etc/machine-id")
	if err != nil {
		return 0, fmt.Errorf("it can't be told when it was made, so not whether it's this task's: remove it yourself, and make the next one with hegemon make (%w)", err)
	}
	sec, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return sec * 1000, err
}

// processStart: when it began, to the second, and its command. In UTC, so that it's the same after a journey or the change to summer time.
func processStart(pid int) (time.Time, string, error) {
	if pid <= 1 {
		return time.Time{}, "", errGone
	}
	out, err := madeRun(madeLook, []string{"LC_ALL=C", "TZ=UTC"}, "/bin/ps", "-ww", "-o", "uid=,stat=,lstart=,command=", "-p", strconv.Itoa(pid))
	f := strings.Fields(out)
	if err != nil && out == "" && syscall.Kill(pid, 0) == syscall.ESRCH {
		return time.Time{}, "", errGone
	}
	if len(f) < 7 {
		return time.Time{}, "", fmt.Errorf("ps tells nothing of %d", pid)
	}
	if strings.HasPrefix(f[1], "Z") {
		return time.Time{}, "", errGone
	}
	if f[0] != strconv.Itoa(os.Getuid()) {
		return time.Time{}, "", fmt.Errorf("%d is another user's", pid)
	}
	t, err := time.Parse("Mon Jan 2 15:04:05 2006", strings.Join(f[2:7], " "))
	return t, strings.Join(f[7:], " "), err
}

// same: what's found under the ID is what was noted.
func (m MadeThing) same(now MadeThing) bool {
	apart := now.Born - m.Born
	switch m.Kind {
	case mkContainer, mkNetwork, mkSimulator:
		return now.ID == m.ID
	case mkImage:
		return m.Mark != "" && now.Mark == m.Mark
	case mkProcess: // Linux counts it from the start of the computer, a second here or there
		return m.Born > 0 && apart >= -2000 && apart <= 2000
	}
	if m.Tool == "multipass" {
		return m.Mark != "" && now.Mark == m.Mark
	}
	return m.Born > 0 && apart == 0
}

// remove deletes it. Only after look and same.
func (m MadeThing) remove() (err error) {
	const long = 3 * time.Minute
	switch m.Kind {
	case mkContainer:
		_, err = madeRun(long, nil, "docker", "-H", m.Host, "rm", "-f", m.ID)
	case mkImage, mkVolume, mkNetwork: // by none of these is anything forced: one in use stays
		_, err = madeRun(long, nil, "docker", "-H", m.Host, m.Kind, "rm", m.ID)
	case mkSimulator:
		madeRun(long, nil, "xcrun", "simctl", "shutdown", m.ID) // an error if it's off
		_, err = madeRun(long, nil, "xcrun", "simctl", "delete", m.ID)
	case mkVM:
		switch m.Tool {
		case "multipass":
			_, err = madeRun(long, nil, m.Tool, "delete", "--purge", m.ID)
		case "tart":
			env := []string{"TART_HOME=" + filepath.Dir(filepath.Dir(m.ID))}
			madeRun(long, env, m.Tool, "stop", filepath.Base(m.ID)) // the same
			_, err = madeRun(long, env, m.Tool, "delete", filepath.Base(m.ID))
		case "limactl":
			_, err = madeRun(long, []string{"LIMA_HOME=" + filepath.Dir(m.ID)}, m.Tool, "delete", "--force", filepath.Base(m.ID))
		}
	case mkProcess:
		pid, _ := strconv.Atoi(m.ID)
		return endTree(pid, m)
	}
	return err
}

// endTree ends the process and what it has started.
func endTree(pid int, m MadeThing) error {
	table := processes()
	i := slices.IndexFunc(table, func(p process) bool { return p.pid == pid })
	if pid <= 1 || i < 0 {
		return nil
	}
	all := append([]process{table[i]}, under(pid, 1, table)...)
	if slices.ContainsFunc(all, func(p process) bool { return p.pid == os.Getpid() }) {
		return errors.New("this server runs under it")
	}
	for _, p := range all {
		syscall.Kill(p.pid, syscall.SIGTERM)
	}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		table = processes()
		left := slices.DeleteFunc(slices.Clone(all), func(p process) bool {
			return !slices.ContainsFunc(table, func(q process) bool { return q.pid == p.pid && q.cmd == p.cmd && !strings.HasPrefix(q.stat, "Z") })
		})
		if len(left) == 0 {
			return nil
		}
		if time.Now().After(end) {
			for _, p := range left {
				syscall.Kill(p.pid, syscall.SIGKILL)
			}
			return nil
		}
	}
}

var composeMade = regexp.MustCompile(`(?m)\b(Container|Volume|Network|Image) "?([\w./:-]+)"?\s+(?:Created|Built)`)
