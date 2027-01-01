package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// `lunokod make -- <command>`: runs what makes something outside the project (docker run, simctl create, multipass launch, a server
// that goes on running) and notes for the task what came of it (made.go). It looks at what there is before and after: only what's new, and
// what the command itself names, by its arguments or its output, counts as made by it. Another task may be making the same kind of thing
// at that moment; what isn't sure is only told, for the agent to say.

const makeUsage = `usage: lunokod make [--memory 4G] [--disk 10G] -- <command>: runs it once the computer has room for it, and notes for this task what it makes: a container, an image, a volume, a network, a simulator, a virtual machine, or itself, if it goes on running`

// makeStays: a command that still runs after this is noted itself.
var makeStays = 5 * time.Second

// tail keeps the end of what's written.
type tail struct {
	sync.Mutex
	b []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.Lock()
	defer t.Unlock()
	if t.b = append(t.b, p...); len(t.b) > 1<<20 {
		t.b = t.b[len(t.b)-1<<19:]
	}
	return len(p), nil
}

func cmdMake(args []string) error {
	said, argv, err := roomFlags(args, need{})
	if err != nil {
		return fmt.Errorf("%v\n%s", err, makeUsage)
	}
	argv = wholeLine(argv)
	say := sayErr
	wants := needOf(argv)
	wants.Memory, wants.Disk = cmp.Or(said.Memory, wants.Memory), cmp.Or(said.Disk, wants.Disk)
	wants.CPU = wants.CPU || wants.Memory >= gb // a machine or a simulator that starts keeps the processors busy
	leave, err := enterRoom(wants, true, argv, say, nil)
	if err != nil {
		return err
	}
	defer leave()
	noted := os.Getenv("LUNOKOD_CHAT") != "" && os.Getenv("LUNOKOD_TMP") != "" // a task's session
	var tools []string
	host := ""
	before := map[string]map[string]MadeThing{}
	if noted {
		tools = toolsOf(argv)
		if slices.Contains(tools, "docker") {
			host = dockerHost()
		}
		before = thingsNow(tools, host)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	var out tail
	through := true // its output goes past us
	// What it says is read along only where it's one of these programs: a server that a script leaves running would lose its output with us.
	if noted && slices.Contains(madeTools, toolName(argv[0])) {
		cmd.Stdout, cmd.Stderr = io.MultiWriter(os.Stdout, &out), io.MultiWriter(os.Stderr, &out)
		cmd.WaitDelay, through = 5*time.Second, false
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	passSignals(cmd)
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	if noted && through && len(tools) == len(madeTools) { // docker, multipass and the like take long for other reasons
		select {
		case err = <-ended:
		case <-time.After(makeStays):
			note(say, madeAsk{Things: []MadeThing{{Kind: mkProcess, ID: strconv.Itoa(cmd.Process.Pid)}}, Fresh: true})
			err = <-ended
		}
	} else {
		err = <-ended
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	if noted {
		ours, unsure := madeNow(before, thingsNow(tools, host), argv, string(out.b), err == nil, inTmp)
		if len(ours) > 0 {
			note(say, madeAsk{Things: ours, Fresh: true})
		}
		if len(unsure) > 0 {
			var names []string
			for _, m := range unsure {
				id := m.ID
				if m.Kind == mkVM {
					id = m.Tool + " " + id
				}
				names = append(names, m.Kind+" "+id)
			}
			say("new since it began, but perhaps not from it, so not noted: %s. What this task made and only it needs: lunokod task made <kind> <ID>", clip(strings.Join(names, ", "), 1500))
		}
	} else {
		say("this isn't a task's session: nothing is noted, so remove what it made yourself")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		leave()
		os.Exit(max(exit.ExitCode(), 1))
	}
	return err
}

func note(say func(string, ...any), a madeAsk) {
	a.Pids = ownPids()
	got, err := askLocal(localRequest{Cmd: "task", To: "made", Chat: os.Getenv("LUNOKOD_CHAT"), Made: &a})
	if err == nil && got.Error != "" {
		err = errors.New(got.Error)
	}
	if err != nil {
		say("%v", err)
		return
	}
	say("%s", got.Out)
}

func toolName(s string) string {
	if s = filepath.Base(s); s == "docker-compose" {
		return "docker"
	}
	return s
}

// toolsOf is which of the programs the command uses; all of them if none is named: a script may.
func toolsOf(argv []string) (out []string) {
	line := shellLine(argv)
	for _, tool := range madeTools {
		if strings.Contains(line, tool) {
			out = append(out, tool)
		}
	}
	if len(out) == 0 {
		return madeTools
	}
	return out
}

// madeNow is what's new and surely the command's own, and what's new otherwise.
func madeNow(before, after map[string]map[string]MadeThing, argv []string, out string, ok bool, own func(string) bool) (ours, unsure []MadeThing) {
	names := namesMade(argv, out)
	for key, things := range after {
		had, looked := before[key]
		if !looked {
			continue
		}
		for id, m := range things {
			if _, old := had[id]; old {
				continue
			}
			mine := strings.Contains(out, id) && (m.Kind == mkContainer || m.Kind == mkNetwork || m.Kind == mkSimulator || m.Kind == mkImage && strings.HasPrefix(id, "sha256:"))
			name := id
			if m.Kind != mkImage && m.Kind != mkVolume && m.Name != "" {
				name = m.Name
			}
			mine = mine || slices.Contains(names[m.Kind], name)
			dir, _ := os.Getwd()
			if m.Kind == mkVolume && slices.Contains(names["composed"], name) && !own(dir) { // the project's own data, perhaps
				mine = false
			}
			if m.Kind == mkImage && strings.HasPrefix(id, "sha256:") && !mine {
				continue // a layer without a name
			}
			if mine && ok {
				ours = append(ours, m)
			} else {
				unsure = append(unsure, m)
			}
		}
	}
	order := func(a, b MadeThing) int { return strings.Compare(a.Kind+a.ID, b.Kind+b.ID) }
	slices.SortFunc(ours, order)
	slices.SortFunc(unsure, order)
	return ours, unsure
}

// namesMade is the names that the command gives to what it makes, by kind; "composed": the volumes of Docker's compose.
func namesMade(argv []string, out string) map[string][]string {
	names := map[string][]string{}
	add := func(kind, name string) {
		if name != "" {
			names[kind] = append(names[kind], name)
		}
	}
	image := func(s string) {
		if s != "" && !strings.Contains(s[strings.LastIndex(s, "/")+1:], ":") {
			s += ":latest"
		}
		add(mkImage, s)
	}
	for _, c := range shellCommands(shellLine(argv)) {
		w := c.words
		for len(w) > 0 && (toolName(w[0]) == "sudo" || strings.Contains(w[0], "=")) {
			w = w[1:]
		}
		if len(w) < 2 || !slices.Contains(madeTools, toolName(w[0])) {
			continue
		}
		tool, w := toolName(w[0]), w[1:]
		flag := func(i int, flags ...string) string { // the value of one of these at i
			for _, f := range flags {
				if w[i] == f && i+1 < len(w) {
					return w[i+1]
				}
				if v, ok := strings.CutPrefix(w[i], f+"="); ok {
					return v
				}
			}
			return ""
		}
		for i := range w {
			switch tool {
			case "docker":
				add(mkContainer, flag(i, "--name"))
				image(flag(i, "-t", "--tag"))
				if v, _, ok := strings.Cut(flag(i, "-v", "--volume"), ":"); ok && !strings.ContainsAny(v, "/.") {
					add(mkVolume, v)
				}
				for _, part := range strings.Split(flag(i, "--mount"), ",") {
					for _, k := range []string{"source=", "src="} {
						if v, ok := strings.CutPrefix(part, k); ok {
							add(mkVolume, v)
						}
					}
				}
			case "multipass":
				add(mkVM, flag(i, "--name", "-n"))
			case "limactl":
				add(mkVM, flag(i, "--name"))
			}
		}
		last := w[len(w)-1]
		switch {
		case tool == "docker" && (slices.Contains(w, "tag") || slices.Contains(w, "commit")):
			image(last)
		case tool == "docker" && w[0] == "volume" && len(w) > 2 && w[1] == "create":
			add(mkVolume, last)
		case tool == "docker" && w[0] == "network" && len(w) > 2 && w[1] == "create":
			add(mkNetwork, last)
		case tool == "tart" && (w[0] == "clone" || w[0] == "create" || w[0] == "import"), tool == "limactl" && (w[0] == "start" || w[0] == "create" || w[0] == "clone"):
			add(mkVM, strings.TrimSuffix(filepath.Base(last), ".yaml"))
		}
	}
	for _, m := range composeMade.FindAllStringSubmatch(out, -1) {
		kind := strings.ToLower(m[1])
		if kind == mkImage {
			image(m[2])
			continue
		}
		add(kind, m[2])
		if kind == mkVolume {
			add("composed", m[2])
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if n, ok := strings.CutPrefix(strings.TrimSpace(l), "Launched: "); ok {
			add(mkVM, n)
		}
		if l = strings.TrimSpace(l); slices.Contains(argv, "volume") && l != "" && !strings.Contains(l, " ") {
			add(mkVolume, l) // one without a name of its own
		}
	}
	return names
}

// madeNamed is what `lunokod task made <kind> <ID>` names.
func madeNamed(args []string) (m MadeThing, err error) {
	if len(args) < 2 || args[1] == "" {
		return m, errors.New(madeUsage)
	}
	m = MadeThing{Kind: args[0], ID: args[1]}
	switch m.Kind {
	case mkElsewhere:
		m.ID = strings.Join(args[1:], " ")
		return m, nil
	case mkContainer, mkImage, mkVolume, mkNetwork:
		if m.Host = dockerHost(); m.Host == "" {
			return m, errors.New("docker doesn't say where it goes: docker context inspect")
		}
	case mkVM: // lunokod task made vm [<tool>] <name>
		if len(args) == 3 {
			m.Tool, m.ID = toolName(args[1]), args[2]
			args = args[:2]
			break
		}
		for key, things := range thingsNow([]string{"multipass", "tart", "limactl"}, "") {
			for _, v := range things {
				if v.ID == m.ID || v.Name == m.ID {
					if m.Tool != "" {
						return m, errors.New("there are several of that name: lunokod task made vm <multipass | tart | limactl> <name>")
					}
					m.Tool, _ = strings.CutPrefix(key, mkVM+" ")
				}
			}
		}
		if m.Tool == "" {
			return m, fmt.Errorf("no virtual machine %s in multipass, tart or limactl: one of another program can't be looked after, remove it yourself", m.ID)
		}
		if m.Tool != "multipass" {
			m.ID = filepath.Join(vmHome(m.Tool), filepath.Base(m.ID))
		}
	case mkSimulator, mkProcess:
	default:
		return m, errors.New(madeUsage)
	}
	if len(args) != 2 {
		return m, errors.New(madeUsage)
	}
	return m, nil
}
