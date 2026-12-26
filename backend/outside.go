package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// `hegemon outside -- <command>`: a command of Codex's that its reviewer has let through runs really outside of the sandbox.
//
// Codex itself doesn't do that for us: where a profile closes any file for reading, an approved command stays in the sandbox, which then
// only lets it write everywhere (0.180.0, sandbox_override_for_first_attempt). Ours closes the computer's keys (cxAccess), so from Dec 25
// on nothing that needs macOS's own services ran there, approved or not: browsers, launchctl, build tools with a sandbox of their own.
//
// So the server starts it. That the command was approved shows by what it can do: outsideDir is closed for writing in the sandbox, and open
// once approved. The server gives each connection a word, and only who has made a file of that name there gets anything started. Tasks that
// change nothing can never write there: Codex's may not ask, the others' sandbox is ours (guarded).
//
// The server only hands over: a process of its own (`hegemon beyond`) gets the asker's input and output and the connection, starts the
// command and says how it ended. So it doesn't end with the server, and does end with the one who asked.

const outsideUsage = `usage: hegemon outside -- <command>: runs it outside of the agent's sandbox, once that's approved
  several commands: hegemon outside -- sh -c '<commands>'`

func outsideDir() string { return filepath.Join(stateDir, "outside") }

type outsideAsk struct {
	Args []string `json:"args"`
	Dir  string   `json:"dir"`
	Env  []string `json:"env"`
}

type outsideEnd struct {
	Exit  int    `json:"exit"`
	Error string `json:"error,omitempty"`
}

func serveOutside() {
	if err := ownFolder(outsideDir()); err != nil {
		log.Printf("outside: %v", err)
		return
	}
	old, _ := filepath.Glob(filepath.Join(outsideDir(), "*")) // the last server's socket, and words nobody took back
	for _, p := range old {
		os.Remove(p)
	}
	path := filepath.Join(outsideDir(), "sock")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		log.Printf("outside: %v", err)
		return
	}
	os.Chmod(path, 0o600)
	for {
		conn, err := l.AcceptUnix()
		if err != nil {
			log.Printf("outside: %v", err)
			return
		}
		go func() {
			defer conn.Close()
			if err := handOver(conn); err != nil {
				json.NewEncoder(conn).Encode(outsideEnd{Exit: 1, Error: err.Error()})
			}
		}()
	}
}

// handOver gives the connection to a process of its own, if the asker may write in outsideDir.
func handOver(conn *net.UnixConn) error {
	conn.SetDeadline(time.Now().Add(time.Minute))
	word := newUUID()
	if _, err := io.WriteString(conn, word+"\n"); err != nil {
		return err
	}
	one, oob := make([]byte, 1), make([]byte, syscall.CmsgSpace(3*4))
	_, n, _, _, err := conn.ReadMsgUnix(one, oob)
	if err != nil {
		return err
	}
	var files []*os.File
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()
	msgs, _ := syscall.ParseSocketControlMessage(oob[:n])
	for _, m := range msgs {
		fds, _ := syscall.ParseUnixRights(&m)
		for _, fd := range fds {
			syscall.CloseOnExec(fd)
			files = append(files, os.NewFile(uintptr(fd), "asker"))
		}
	}
	proof := filepath.Join(outsideDir(), word)
	if st, err := os.Lstat(proof); err != nil || !st.Mode().IsRegular() {
		return errors.New("not approved")
	}
	os.Remove(proof)
	if len(files) != 3 {
		return errors.New("no input and output came with it")
	}
	conn.SetDeadline(time.Time{})
	link, err := conn.File()
	if err != nil {
		return err
	}
	defer link.Close()
	cmd := exec.Command(selfCommand(), "beyond")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = files[0], files[1], files[2]
	cmd.ExtraFiles = []*os.File{link}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// cmdBeyond is that process: the connection is its file 3.
func cmdBeyond() error {
	link := os.NewFile(3, "link")
	conn, err := net.FileConn(link)
	if err != nil {
		return errors.New(outsideUsage)
	}
	link.Close()
	say := func(e outsideEnd) { json.NewEncoder(conn).Encode(e) }
	in := json.NewDecoder(conn)
	var ask outsideAsk
	if err := in.Decode(&ask); err != nil || len(ask.Args) == 0 {
		return err
	}
	for _, kv := range ask.Env { // before the program is looked for: PATH is the asker's
		k, v, _ := strings.Cut(kv, "=")
		os.Setenv(k, v)
	}
	if err := os.Chdir(ask.Dir); err != nil {
		say(outsideEnd{1, err.Error()})
		return nil
	}
	cmd := exec.Command(ask.Args[0], ask.Args[1:]...)
	cmd.Env = ask.Env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		say(outsideEnd{127, err.Error()})
		return nil
	}
	go func() { // the asker sends signals, a line each; gone, it takes the command along
		for {
			var sig int
			if in.Decode(&sig) != nil {
				break
			}
			syscall.Kill(-cmd.Process.Pid, syscall.Signal(sig))
		}
		syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		time.Sleep(3 * time.Second)
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}()
	err = cmd.Wait()
	end := outsideEnd{Exit: cmd.ProcessState.ExitCode()}
	if end.Exit < 0 { // by a signal, as a shell says it
		end.Exit = 128 + int(cmd.ProcessState.Sys().(syscall.WaitStatus).Signal())
	} else if end.Exit == 0 && err != nil {
		end = outsideEnd{1, err.Error()}
	}
	say(end)
	return nil
}

func cmdOutside(args []string) error {
	if len(args) < 2 || args[0] != "--" {
		return errors.New(outsideUsage)
	}
	if args = args[1:]; len(args) == 1 && strings.ContainsAny(args[0], " \t\n;|&<>$") { // a whole line in quotes
		args = []string{"/bin/sh", "-c", args[0]}
	}
	here, err := os.Getwd()
	if err != nil {
		return err
	}
	dir := envOr("HEGEMON_OUTSIDE", outsideDir())
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: filepath.Join(dir, "sock"), Net: "unix"})
	if err != nil {
		return fmt.Errorf("the server doesn't answer: %v", err)
	}
	defer conn.Close()
	back := bufio.NewReader(conn)
	word, err := back.ReadString('\n')
	if err != nil {
		return fmt.Errorf("the server doesn't answer: %v", err)
	}
	word = strings.TrimSpace(word)
	if len(word) != 36 || strings.Contains(word, "/") {
		return errors.New("the server doesn't answer as it should")
	}
	f, err := os.OpenFile(filepath.Join(dir, word), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EROFS) {
		return errors.New(`not approved, so nothing was run. Run this same command again and ask for approval in that call (sandbox_permissions "require_escalated", with a justification). In a task that changes nothing in the project there's no approval, and no way outside`)
	} else if err != nil {
		return err
	}
	f.Close()
	defer os.Remove(f.Name())
	if _, _, err := conn.WriteMsgUnix([]byte{0}, syscall.UnixRights(0, 1, 2), nil); err != nil {
		return err
	}
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "CODEX_SANDBOX") }) // it's in none now
	out := json.NewEncoder(conn)
	if err := out.Encode(outsideAsk{Args: args, Dir: here, Env: env}); err != nil {
		return err
	}
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for s := range sig {
			out.Encode(int(s.(syscall.Signal)))
		}
	}()
	var end outsideEnd
	if err := json.NewDecoder(back).Decode(&end); err != nil {
		return errors.New("the command was cut off: what ran it is gone")
	}
	if end.Error != "" {
		return errors.New(end.Error)
	}
	conn.Close()
	os.Exit(end.Exit)
	return nil
}
