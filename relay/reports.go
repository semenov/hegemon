package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// "Report a problem" in the apps: POST /v1/report {id, words, mail, attached}, by anybody, also with no computer. What the person wrote, where to
// answer if they said so, and the versions and logs just as the app showed them. It goes on as a letter to REPORT_MAIL. On the way it lies in
// <data>/reports and is deleted once the letter is out: so none is lost while letters don't go. The log here says only that one came.

const (
	maxReport    = 256 << 10
	maxReports   = 200                 // waiting for their letters
	reportLife   = 30 * 24 * time.Hour // one whose letter never went
	reportWords  = 8000                // characters
	reportRetry  = 10 * time.Minute
	reportArrive = 30 * time.Second // all of the request
	reportCosts  = 4 * maxReport    // memory: the body as it's read, and what's made of it (memory.go counts less for the others)
)

var (
	reportNet = rate{5, 10 * time.Minute}
	reportAll = rate{60, 5 * time.Minute}
	// Out of the 100 letters a day that Resend gives, of which the sign-ins have most.
	reportLetters = rate{10, 72 * time.Minute}
)

type report struct {
	ID       string    `json:"id"` // 32 hex digits, by the app: the same one sent again is taken once
	Words    string    `json:"words"`
	Mail     string    `json:"mail,omitempty"`
	Attached string    `json:"attached,omitempty"`
	At       time.Time `json:"at"`
}

type reports struct {
	dir  string
	to   string // REPORT_MAIL; "": they wait until there is one
	come chan struct{}

	mu   sync.Mutex
	done []string // whose letters went lately
}

func openReports(dataDir string) (*reports, error) {
	dir := filepath.Join(dataDir, "reports")
	return &reports{dir: dir, come: make(chan struct{}, 1)}, os.MkdirAll(dir, 0o700)
}

// reportText leaves the lines and tabs, and takes out other control characters.
func reportText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s))
}

func (rl *relay) serveReport(w http.ResponseWriter, r *http.Request) {
	if who := rl.accounts.limits.use(limit{"this network", "reports " + clientAddress(r), reportNet}, limit{"all", "reports", reportAll}); who != "" {
		tooMany(w, who)
		return
	}
	if !holdOf(r).take(reportCosts) {
		tooMany(w, "this network")
		return
	}
	http.NewResponseController(w).SetReadDeadline(time.Now().Add(reportArrive))
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxReport))
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		fail(w, http.StatusRequestEntityTooLarge, errors.New("too large"))
		return
	}
	var p report
	if err != nil || json.Unmarshal(data, &p) != nil || !blobIDRe.MatchString(p.ID) {
		fail(w, http.StatusBadRequest, errors.New("bad request"))
		return
	}
	if p.Words, p.Attached = reportText(p.Words), reportText(p.Attached); p.Words == "" || len([]rune(p.Words)) > reportWords {
		fail(w, http.StatusBadRequest, errors.New("no words, or too many"))
		return
	}
	if p.Mail = strings.TrimSpace(p.Mail); p.Mail != "" {
		to, ok := cleanMail(p.Mail)
		if !ok {
			fail(w, http.StatusBadRequest, errors.New("not an email address"))
			return
		}
		p.Mail = to
	}
	p.At = now()
	if status, err := rl.reports.keep(p); err != nil {
		log.Printf("report: %v", err)
		fail(w, status, errors.New("couldn't take it"))
		return
	}
	select {
	case rl.reports.come <- struct{}{}:
	default:
	}
	answer(w, map[string]bool{"ok": true})
}

func (q *reports) keep(p report) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	at := filepath.Join(q.dir, p.ID+".json")
	if _, err := os.Lstat(at); err == nil || slices.Contains(q.done, p.ID) {
		return 0, nil
	}
	if len(q.waiting()) >= maxReports {
		return http.StatusInsufficientStorage, errors.New("too many wait for their letters")
	}
	data, _ := json.Marshal(p)
	err := os.WriteFile(at+".new", data, 0o600)
	if err == nil {
		err = os.Rename(at+".new", at)
	}
	if err != nil {
		os.Remove(at + ".new")
		return http.StatusInternalServerError, err
	}
	log.Printf("report: one came, %d bytes", len(data))
	return 0, nil
}

func (q *reports) waiting() []string {
	all, _ := filepath.Glob(filepath.Join(q.dir, "*.json"))
	return all
}

// sendOn sends the letters of those that wait, the oldest first.
func (rl *relay) sendOn() {
	q := rl.reports
	var list []report
	for _, at := range q.waiting() {
		var p report
		data, err := os.ReadFile(at)
		if err != nil {
			log.Printf("report: %v", err)
			continue
		}
		if json.Unmarshal(data, &p) != nil || time.Since(p.At) > reportLife {
			log.Print("report: one is deleted, too old or damaged")
			os.Remove(at)
			continue
		}
		p.Words, p.Attached = "", "" // they may be many: read anew, one at a time
		list = append(list, p)
	}
	if q.to == "" || rl.accounts.send == nil {
		return
	}
	slices.SortFunc(list, func(a, b report) int { return a.At.Compare(b.At) })
	for _, p := range list {
		if rl.accounts.limits.use(limit{"all", "report letters", reportLetters}) != "" {
			return
		}
		at := filepath.Join(q.dir, p.ID+".json")
		data, err := os.ReadFile(at)
		if err == nil {
			err = json.Unmarshal(data, &p)
		}
		if err == nil {
			err = rl.accounts.send(q.to, reportSubject(p), reportLetter(p), "<pre style=\"white-space:pre-wrap\">"+html.EscapeString(reportLetter(p))+"</pre>")
		}
		if err != nil {
			log.Printf("report: no letter yet: %v", err)
			return
		}
		q.mu.Lock()
		if q.done = append(q.done, p.ID); len(q.done) > 1000 {
			q.done = q.done[500:]
		}
		os.Remove(at)
		q.mu.Unlock()
	}
}

func reportSubject(p report) string { return "Hegemon: " + cleanName(p.Words, 70) }

func reportLetter(p report) string {
	from := p.Mail
	if from == "" {
		from = "not given"
	}
	return fmt.Sprintf("%s\n\nAnswer to: %s\nCame: %s\n\n----\n\n%s\n", p.Words, from, p.At.Format("2006-01-02 15:04 MST"), p.Attached)
}

func (rl *relay) sendReports() {
	for {
		rl.sendOn()
		select {
		case <-rl.reports.come:
		case <-time.After(reportRetry):
		}
	}
}
