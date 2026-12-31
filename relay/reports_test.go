package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

func TestReport(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	rl, srv, letters := accountsRig(t)
	id := func(c string) string { return strings.Repeat(c, 32) }
	send := func(p map[string]string) int {
		t.Helper()
		body, _ := json.Marshal(p)
		status, _ := call(t, "POST", srv.URL+"/v1/report", "", body)
		return status
	}
	ours := reportNet
	reportNet = rate{100, time.Minute}
	defer func() { reportNet = ours }()

	words := "It <b>stops</b>\r\nwhen I open a chat"
	if s := send(map[string]string{"id": id("a"), "words": words, "mail": "Ann@Example.com", "attached": "Hegemon 0.1.0\n12:00 connected"}); s != 200 {
		t.Fatal(s)
	}
	for _, bad := range []map[string]string{
		{"id": "../../x", "words": "x"}, {"id": id("b"), "words": " \n"}, {"id": id("b"), "words": "x", "mail": "no"}, {"id": id("b"), "words": strings.Repeat("x", reportWords+1)},
	} {
		if s := send(bad); s != 400 {
			t.Errorf("%.60v: %d", bad, s)
		}
	}
	if s := send(map[string]string{"id": id("b"), "words": "x", "attached": strings.Repeat("x", maxReport)}); s != 413 {
		t.Errorf("too large: %d", s)
	}

	// Nowhere to send it to: it waits.
	rl.sendOn()
	if len(*letters) != 0 || len(rl.reports.waiting()) != 1 {
		t.Fatalf("%d letters, %d wait", len(*letters), len(rl.reports.waiting()))
	}
	// The letter doesn't go: it waits on.
	rl.reports.to = "us@example.com"
	works := rl.accounts.send
	rl.accounts.send = func(_, _, _, _ string) error { return errors.New("resend: 500") }
	rl.sendOn()
	if len(rl.reports.waiting()) != 1 {
		t.Fatal("lost without a letter")
	}
	rl.accounts.send = works
	rl.sendOn()
	if len(*letters) != 1 || len(rl.reports.waiting()) != 0 {
		t.Fatalf("%d letters, %d wait", len(*letters), len(rl.reports.waiting()))
	}
	l := (*letters)[0]
	if l.to != "us@example.com" || l.subject != "Lunokod: It <b>stops</b> when I open a chat" || strings.ContainsAny(l.subject, "\r\n") ||
		!strings.Contains(l.text, "when I open a chat\n\nAnswer to: ann@example.com\n") || !strings.Contains(l.text, "12:00 connected") || strings.Contains(l.html, "<b>") {
		t.Errorf("%+v", l)
	}
	// The app didn't hear the answer and sends the same again.
	if s := send(map[string]string{"id": id("a"), "words": words}); s != 200 {
		t.Fatal(s)
	}
	if rl.sendOn(); len(*letters) != 1 {
		t.Error("sent twice")
	}
	if s := logged.String(); strings.Contains(s, "stops") || strings.Contains(strings.ToLower(s), "example.com") {
		t.Errorf("words of theirs in the log: %s", s)
	}
}

func TestReportLimits(t *testing.T) {
	rl, srv, letters := accountsRig(t)
	rl.reports.to = "us@example.com"
	last := 0
	for i := range 6 {
		body, _ := json.Marshal(map[string]string{"id": strings.Repeat(string(rune('a'+i)), 32), "words": "x"})
		last, _ = call(t, "POST", srv.URL+"/v1/report", "", body)
	}
	if last != 429 {
		t.Errorf("the sixth at once from one network: %d", last)
	}
	for i := range 15 {
		rl.reports.keep(report{ID: strings.Repeat("0", 30) + string(rune('a'+i/10)) + string(rune('0'+i%10)), Words: "x", At: now()})
	}
	rl.reports.keep(report{ID: strings.Repeat("9", 32), Words: "x", At: now().Add(-reportLife - time.Hour)})
	rl.sendOn()
	if n, wait := len(*letters), len(rl.reports.waiting()); n != int(reportLetters.most) || wait != 20-n {
		t.Errorf("%d letters, %d wait: the sign-ins need the others, and the old one goes", n, wait)
	}
}
