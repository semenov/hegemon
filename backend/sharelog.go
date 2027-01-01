package main

// The log as it can be given to somebody: `lunokod log --share <file>`. The log itself has projects' names, paths, commands and pushes'
// words in it. So nothing is taken out of a line; the other way round, a line is put together anew from the words our own source has for
// it (log_formats.txt, which TestLogFormats keeps up with the source), with numbers and the like, and of an error only what's known to
// say nothing of anybody (harmless). Any line we don't know is only counted.

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed log_formats.txt
var logFormats string

const (
	shareLines = 5000
	shareBytes = 4 << 20
	hidden     = "…"
)

type logFormat struct {
	start string // before its first value
	words int    // how much of it is ours: of several that fit, the one with the most
	re    *regexp.Regexp
	parts []string // what's between the values
	free  []bool   // the value may be anything
}

var verbRE = regexp.MustCompile(`%[+#-]?\d*(?:\.\d+)?([a-zA-Z%])`)

var readFormats = sync.OnceValue(func() (out []logFormat) {
	for _, l := range strings.Split(strings.TrimSpace(logFormats), "\n") {
		f, at := logFormat{}, 0
		var re strings.Builder
		part := ""
		for _, m := range verbRE.FindAllStringSubmatchIndex(l, -1) {
			part += l[at:m[0]]
			at = m[1]
			verb := l[m[2]:m[3]]
			if verb == "%" {
				part += "%"
				continue
			}
			f.parts = append(f.parts, part)
			re.WriteString(regexp.QuoteMeta(part))
			part = ""
			switch verb {
			case "d":
				re.WriteString(`(-?\d+)`)
			case "f":
				re.WriteString(`(-?[\d.]+)`)
			default:
				re.WriteString(`(.*?)`)
			}
			f.free = append(f.free, verb != "d" && verb != "f")
		}
		part += l[at:]
		f.parts = append(f.parts, part)
		re.WriteString(regexp.QuoteMeta(part))
		f.start, f.words = f.parts[0], len(strings.Join(f.parts, ""))
		f.re = regexp.MustCompile(`^` + re.String() + `$`)
		out = append(out, f)
	}
	return out
})

var (
	logTime = regexp.MustCompile(`^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d `)
	chatID  = regexp.MustCompile(`^([0-9a-f]{8})[0-9a-f-]*$`)
	bare    = regexp.MustCompile(`^(?:[\d.,:]+(?:ns|µs|ms|s|m|h|MB|kB)?|(?:\d+h)?(?:\d+m)?[\d.]+s|GET|POST|PUT|DELETE|SUB|UNSUB|claude|codex|opencode|antigravity|install|login|done|blocked|failed|update|restart|terminated|interrupt|set|cleared|true|false|gigaam|whisper|steno)$`)
	apiPath = regexp.MustCompile(`^/api/([a-z]+)(/[^?]*)?(\?.*)?$`)
	apiWord = regexp.MustCompile(`^[a-z]{1,16}$`)
	// What the system and Go say in an error, whole, with nothing of the person's in it.
	harmless = regexp.MustCompile(`no such file or directory|permission denied|operation not permitted|no space left on device|file exists|is a directory|not a directory|too many open files|input/output error|read-only file system|` +
		`connection refused|connection reset by peer|connection timed out|network is unreachable|network is down|no route to host|no such host|can't assign requested address|broken pipe|use of closed network connection|i/o timeout|TLS handshake timeout|` +
		`certificate has expired|(?:400 Bad Request|401 Unauthorized|403 Forbidden|404 Not Found|413 Request Entity Too Large|429 Too Many Requests|500 Internal Server Error|502 Bad Gateway|503 Service Unavailable|504 Gateway Timeout)|context deadline exceeded|context canceled|unexpected EOF|\bEOF\b|exit status \d{1,3}|signal: [a-z]{1,12}\b|StatusCode\(\d+\)|status = Status[A-Za-z]+|` +
		`unexpected end of JSON input|executable file not found|bad file descriptor|address already in use|resource temporarily unavailable|spawn failed|` +
		`invalid memory address or nil pointer dereference|index out of range|assignment to entry in nil map|concurrent map (?:read and map write|writes|iteration and map write)|all goroutines are asleep - deadlock`)
)

// shown is what may be said of a value.
func shown(v string) string {
	switch m := chatID.FindStringSubmatch(v); {
	case m != nil && strings.ContainsAny(v, "0123456789"):
		return m[1]
	case bare.MatchString(v):
		return v
	}
	if m := apiPath.FindStringSubmatch(v); m != nil {
		out := "/api/" + m[1]
		for i, s := range strings.Split(strings.TrimPrefix(m[2], "/"), "/") {
			switch {
			case s == "":
			case i == 0: // a chat's ID, or a project's name
				if s = shown(s); strings.HasPrefix(s, "/") {
					s = hidden
				}
				out += "/" + s
			case i == 1 && apiWord.MatchString(s):
				out += "/" + s
			default:
				out += "/" + hidden
			}
		}
		return out
	}
	if known := harmless.FindAllString(v, 4); known != nil {
		return hidden + " " + strings.Join(known, "; ")
	}
	return hidden
}

// shownLine is a line of the log as it can be shown, without its time; "" if it isn't one of ours.
func shownLine(l string) string {
	var best *logFormat
	var values []string
	for i, f := range readFormats() {
		if f.words == 0 || !strings.HasPrefix(l, f.start) || best != nil && f.words <= best.words {
			continue
		}
		if m := f.re.FindStringSubmatch(l); m != nil {
			best, values = &readFormats()[i], m[1:]
		}
	}
	if best == nil {
		return ""
	}
	var b strings.Builder
	for i, p := range best.parts {
		b.WriteString(p)
		if i < len(values) {
			if v := values[i]; best.free[i] {
				b.WriteString(shown(v))
			} else {
				b.WriteString(v)
			}
		}
	}
	return b.String()
}

var (
	crash     = regexp.MustCompile(`^(?:panic|fatal error): `)
	goroutine = regexp.MustCompile(`^goroutine \d+ (?:gp=\S+ m=\S+ (?:mp=\S+ )?)?\[[a-zA-Z ,\d()]+\]:$`)
	frame     = regexp.MustCompile(`^((?:main|runtime|sync|net|os|syscall|encoding/json|internal/[a-z/]+)\.[A-Za-z0-9_.()*]+)\(`)
	frameAt   = regexp.MustCompile(`^\t.*/([a-z0-9_]+\.go:\d+)(?: \+0x[0-9a-f]+)?$`)
)

// shownCrash is a line of what Go says as it dies.
func shownCrash(l string) string {
	switch {
	case crash.MatchString(l):
		return crash.FindString(l) + shown(crash.ReplaceAllString(l, ""))
	case goroutine.MatchString(l):
		return l
	}
	if m := frame.FindStringSubmatch(l); m != nil {
		return m[1]
	}
	if m := frameAt.FindStringSubmatch(l); m != nil {
		return "\t" + m[1]
	}
	return ""
}

// shareLog writes the log so that it can be given to anybody.
func shareLog(r io.Reader, w io.Writer) error {
	in := bufio.NewScanner(r)
	in.Buffer(nil, shareBytes+1)
	out := bufio.NewWriter(w)
	left, last := 0, ""
	flush := func() {
		if left > 0 {
			fmt.Fprintf(out, "    (%d more lines, not shown)\n", left)
		}
		left = 0
	}
	for in.Scan() {
		l := in.Text()
		at, said := logTime.FindString(l), ""
		if at != "" {
			last = at
			said = shownLine(strings.TrimPrefix(l, at))
		} else {
			said = shownCrash(l)
		}
		if said == "" {
			left++
			continue
		}
		flush()
		if at == "" && crash.MatchString(l) {
			at = last // the time of what came before
		}
		fmt.Fprintln(out, at+said)
	}
	flush()
	if err := in.Err(); err != nil {
		return err
	}
	return out.Flush()
}

// lastLog is the end of the log, the part put aside included (logsize.go).
func lastLog(path string) []byte {
	var all []byte
	for _, p := range []string{path + ".1", path} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		if fi, err := f.Stat(); err == nil && fi.Size() > shareBytes {
			f.Seek(-shareBytes, io.SeekEnd)
		}
		data, _ := io.ReadAll(io.LimitReader(f, shareBytes))
		f.Close()
		all = append(all, data...)
	}
	lines := bytes.SplitAfter(all, []byte("\n"))
	return bytes.Join(lines[max(0, len(lines)-shareLines):], nil)
}

// sharedLog is all of it with what's installed and how the server is.
func sharedLog(version string, built bool, state string, n *serverNow) ([]byte, error) {
	var b bytes.Buffer
	if built {
		version = "built from the sources"
	}
	fmt.Fprintf(&b, "Lunokod %s, %s %s, %s\nThe server: %s\n", version, runtime.GOOS+"/"+runtime.GOARCH, systemVersion(), time.Now().Format("2006-01-02 15:04 MST"), state)
	if n != nil {
		fmt.Fprintf(&b, "Running since %s, connected to the relay: %v, at work: %d\n", time.UnixMilli(n.Since).Format("2006-01-02 15:04"), n.Online, len(n.Working))
	}
	b.WriteString("Names, paths, commands and messages aren't in here: " + hidden + " stands for them.\n\n")
	err := shareLog(bytes.NewReader(lastLog(logPath())), &b)
	return b.Bytes(), err
}

// reportLog is how much of it goes with a report of a problem (GET /api/log): a letter, not a file.
const reportLog = 48 << 10

// logForApp is the same for an app: its beginning and the last lines.
func logForApp() (int, any) {
	now := serverStatus()
	all, err := sharedLog(now.Version, now.Version == "", stateRunning, &now)
	if err != nil {
		log.Printf("log: %v", err)
		return 500, errBody("The log can't be read")
	}
	return 200, map[string]string{"log": endOfLog(string(all), reportLog)}
}

// endOfLog keeps what's before the first empty line, and of the rest the last whole lines.
func endOfLog(all string, most int) string {
	head, lines, _ := strings.Cut(all, "\n\n")
	if len(lines) > most {
		lines = lines[len(lines)-most:]
		_, lines, _ = strings.Cut(lines, "\n")
	}
	return head + "\n\n" + lines
}

func cmdLog(args []string) error {
	args, share := takeFlag(args, "--share")
	if !share && len(args) == 0 {
		fmt.Println(logPath())
		return nil
	}
	if !share || len(args) > 1 {
		return errors.New("usage: lunokod log (where it is), lunokod log --share [<file>] (without names, paths and words of yours, to give to somebody)")
	}
	s := statusNow(false)
	b, err := sharedLog(s.Version, s.Built, s.State, s.Server)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		_, err := os.Stdout.Write(b)
		return err
	}
	return os.WriteFile(args[0], b, 0o600)
}

var versionLike = regexp.MustCompile(`^[\d.]+$`)

func systemVersion() string {
	for _, c := range [][]string{{"/usr/bin/sw_vers", "-productVersion"}, {"uname", "-r"}} {
		if out, err := exec.Command(c[0], c[1:]...).Output(); err == nil {
			if v, _, _ := strings.Cut(strings.TrimSpace(string(out)), "-"); versionLike.MatchString(v) {
				return v
			}
		}
	}
	return ""
}
