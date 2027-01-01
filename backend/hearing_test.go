package main

import (
	"bufio"
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeHear is `hear` without a model: its text is how many bytes it was given, the language if one was named, and whether that's the end. The file HEAR_FAKE names, if it's
// there, makes it die at the next piece, once.
func fakeHear() {
	fmt.Println(`{"ready":true,"step_ms":20}`)
	in, sum, lang := bufio.NewReader(os.Stdin), map[string]int{}, map[string]string{}
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return
		}
		var o struct {
			ID                string
			Bytes             int
			First, Last, Drop bool
			Lang              string
		}
		json.Unmarshal(line, &o)
		if o.Drop {
			continue
		}
		io.CopyN(io.Discard, in, int64(o.Bytes))
		if os.Remove(os.Getenv("HEAR_FAKE")) == nil {
			os.Exit(3)
		}
		if o.First {
			sum[o.ID] = 0
			if o.Lang != "" {
				lang[o.ID] = " " + o.Lang
			}
		}
		sum[o.ID] += o.Bytes
		fmt.Printf("{\"id\":%q,\"text\":\"%07d%s%s\"}\n", o.ID, sum[o.ID], lang[o.ID], map[bool]string{true: " end"}[o.Last])
	}
}

// hearRig: a relay with two small "models" on it, the first one's id is hearFirst, the other's "two". breaks: the first answer for the largest file ends in its middle.
type hearRig struct {
	dies   string // see fakeHear
	asked  []string
	breaks bool
	spoil  bool
}

func newHearRig(t *testing.T) *hearRig {
	// The sweeping ends with its test: one that slept on for its 30 s kept the next test's from beginning (TestSeamHeardForgotten).
	was := heardLook
	heardLook = 10 * time.Millisecond
	t.Cleanup(func() {
		heardMu.Lock()
		clear(heardNow)
		heardMu.Unlock()
		waitFor(t, "the sweeping is over", func() bool { heardMu.Lock(); defer heardMu.Unlock(); return !heardSwept })
		heardLook = was
	})
	dir := t.TempDir()
	r := &hearRig{dies: filepath.Join(dir, "die")}
	me, _ := os.Executable()
	files := map[string][]byte{
		"one/tokens.txt": []byte("a 0\n"), "one/big": []byte(strings.Repeat("0123456789", 100_000)), "two/other": []byte("b 0\n"),
		hearProg + "/" + hearSystem() + "/hear": []byte("#!/bin/sh\nHEAR_FAKE='" + r.dies + "' exec '" + me + "'\n"),
	}
	list := func(pre string) (l []hearFile) {
		for p, b := range files {
			if strings.HasPrefix(p, pre) {
				sum := sha256.Sum256(b)
				l = append(l, hearFile{p, int64(len(b)), hex.EncodeToString(sum[:])})
			}
		}
		return
	}
	sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		p := strings.TrimPrefix(q.URL.Path, "/v1/model/")
		b := files[p]
		r.asked = append(r.asked, p+" "+q.Header.Get("Range"))
		if !strings.HasPrefix(q.Header.Get("Authorization"), "Bearer ") || b == nil {
			w.WriteHeader(403)
			return
		}
		if r.spoil && strings.HasSuffix(p, "big") {
			b = []byte(strings.Repeat("x", len(b)))
		}
		if r.breaks && strings.HasSuffix(p, "big") {
			r.breaks = false
			w.Header().Set("Content-Length", fmt.Sprint(len(b)))
			w.Write(b[:len(b)/2])
			return
		}
		http.ServeContent(w, q, "", time.Time{}, strings.NewReader(string(b)))
	}))
	conf()
	wasCfg, wasModels, wasProg := cfg, hearModels, hearProgFiles
	hearingAt = filepath.Join(dir, "state", "hearing")
	os.MkdirAll(filepath.Dir(hearingAt), 0o700)
	cfg.Relay = "ws" + strings.TrimPrefix(sv.URL, "http")
	hearModels = []*hearModel{
		{id: hearFirst, name: "One", languages: []string{"ru", "en"}, files: list("one/")},
		{id: "two", name: "Two", languages: []string{"ru", "en", "de"}, several: true, files: list("two/")},
	}
	hearProgFiles = map[string][]hearFile{hearSystem(): list(hearProg)}
	t.Cleanup(func() {
		stopHear("the test is over", hearFirst)
		stopHear("the test is over", "two")
		hearLoadMu.Lock()
		clear(hearLoads)
		hearLoadMu.Unlock()
		heardMu.Lock()
		clear(heardNow)
		heardMu.Unlock()
		sv.Close()
		cfg, hearingAt, hearModels, hearProgFiles = wasCfg, "", wasModels, wasProg
	})
	return r
}

func hearingIs(t *testing.T, id, want string) {
	t.Helper()
	var s hearState
	for range 600 {
		if s = hearModelOf(id).state(); s.State == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s: %v, want %s", id, s, want)
}

func aModel(id string) json.RawMessage { return json.RawMessage(fmt.Sprintf(`{"model":%q}`, id)) }

// hearSay: with `as`, by that model and, if there's a second one, in that language.
func hearSay(t *testing.T, id string, at int, pcm []byte, final bool, as ...string) (int, map[string]any) {
	t.Helper()
	as = append(as, "", "")
	b, _ := json.Marshal(map[string]any{"model": as[0], "language": as[1], "offset": at, "audio": base64.StdEncoding.EncodeToString(pcm), "final": final})
	st, v := hearPiece(id, b)
	b, _ = json.Marshal(v)
	var m map[string]any
	json.Unmarshal(b, &m)
	return st, m
}

func TestHearingLoad(t *testing.T) {
	r := newHearRig(t)
	hearingIs(t, "", "absent")
	if st, m := hearSay(t, "a", 0, tone(3200, 3000), false); st != 409 || m["code"] != whyNoModel {
		t.Fatal(st, m)
	}
	r.breaks = true
	if st, v := loadHearing(nil); st != 200 {
		t.Fatal(v)
	}
	hearingIs(t, "", "ready")
	if s := strings.Join(r.asked, ","); !strings.Contains(s, "big ,") || !strings.Contains(s, "big bytes=500000-") {
		t.Fatal("it didn't go on from where it broke off: ", s)
	}
	dropHearing(nil)
	hearingIs(t, "", "absent")
	if _, err := os.Stat(hearingDir()); err == nil {
		t.Fatal("removed, and still there")
	}
}

func TestHearingSpoiled(t *testing.T) {
	r := newHearRig(t)
	r.spoil = true
	f := hearModels[0].files[0]
	if !strings.HasSuffix(f.path, "big") {
		f = hearModels[0].files[1]
	}
	if _, err := fetchHearFile(t.Context(), f, func(int64) {}); err == nil {
		t.Fatal("another file than it should be, and taken")
	}
	left, _ := filepath.Glob(filepath.Join(hearingDir(), "*", "*"))
	if len(left) > 0 {
		t.Fatal(left)
	}
}

// Two models: each loaded, told of, used and removed by itself; the program goes with the last one.
func TestHearingModels(t *testing.T) {
	newHearRig(t)
	if st, _ := loadHearing(aModel("three")); st != 404 {
		t.Fatal("a model nobody knows: ", st)
	}
	loadHearing(aModel(hearFirst))
	loadHearing(aModel("two"))
	hearingIs(t, hearFirst, "ready")
	hearingIs(t, "two", "ready")
	sec := tone(bytesPerSec, 3000)
	for _, c := range []struct{ id, model, lang, want string }{
		{"a", "", "", "0032000 end"}, {"b", "two", "", "0032000 end"}, {"c", "two", "ru-en", "0032000 ru-en end"},
		{"d", "two", "zh", "0032000 end"},        // it doesn't know that one: finds out itself
		{"e", hearFirst, "ru-en", "0032000 end"}, // takes one only
		{"f", hearFirst, "en", "0032000 en end"},
	} {
		if st, m := hearSay(t, c.id, 0, sec, true, c.model, c.lang); st != 200 || m["text"] != c.want {
			t.Errorf("%v: %d %v", c, st, m)
		}
	}
	if len(hearNow) != 2 {
		t.Error("one for each model: ", len(hearNow))
	}
	hearNow[hearFirst].used = time.Now().Add(-time.Minute)
	stopHear("to start it again", "two")
	if _, err := ensureHear(hearModelOf("two")); err != nil || len(hearNow) != 1 {
		t.Error("the unused one should make room: ", err, len(hearNow))
	}
	dropHearing(aModel(hearFirst))
	hearingIs(t, hearFirst, "absent")
	hearingIs(t, "two", "ready")
	dropHearing(aModel("two"))
	if _, err := os.Stat(hearingDir()); err == nil {
		t.Fatal("both removed, and the program is still there")
	}
}

// What the apps show is there for every model, and its files are all under one name.
func TestHearModels(t *testing.T) {
	for _, m := range hearModels {
		if m.name == "" || m.about == "" || m.aboutRU == "" || len(m.languages) == 0 || m.least == 0 || m.room == 0 {
			t.Errorf("%s: something isn't filled in", m.id)
		}
		for _, f := range m.files {
			if filepath.Dir(f.path) != m.folder() || len(f.sha) != 64 || f.size == 0 {
				t.Errorf("%s: %v", m.id, f)
			}
		}
	}
}

func TestHearing(t *testing.T) {
	r := newHearRig(t)
	loadHearing(nil)
	hearingIs(t, "", "ready")
	sec := tone(bytesPerSec, 3000)
	want := func(at int, pcm []byte, final bool, status int, text string, have int) {
		t.Helper()
		st, m := hearSay(t, "a", at, pcm, final)
		if st != status || status == 200 && (m["text"] != text || int(m["have"].(float64)) != have || m["final"] != strings.HasSuffix(text, "end")) {
			t.Fatalf("%d %v, want %d %s %d", st, m, status, text, have)
		}
	}
	want(bytesPerSec, sec, false, 404, "", 0) // begun at another server: from the start again
	want(0, sec, false, 200, "0032000", bytesPerSec)
	if !dictating() {
		t.Fatal("a restart would cut it off")
	}
	want(0, sec, false, 200, "0032000", bytesPerSec)                 // the answer was lost, the same again
	want(3*bytesPerSec, sec, false, 200, "0032000", bytesPerSec)     // with a gap: it says where to go on
	want(bytesPerSec/2, sec, false, 200, "0048000", bytesPerSec*3/2) // half of it is known
	os.WriteFile(r.dies, nil, 0o600)
	want(bytesPerSec*3/2, sec, false, 200, "0080000", bytesPerSec*5/2) // the program died: the new one hears all again
	want(bytesPerSec*5/2, sec[:100], true, 200, "0080100 end", bytesPerSec*5/2+100)
	want(bytesPerSec*5/2, sec[:100], true, 200, "0080100 end", bytesPerSec*5/2+100) // that answer was lost too
	if dictating() {
		t.Fatal("it's over")
	}
	filepath.WalkDir(filepath.Dir(hearingAt), func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() && !strings.HasPrefix(p, hearingDir()) && filepath.Base(p) != "identity.json" && filepath.Base(p) != "identity.lock" {
			t.Errorf("written down: %s", p)
		}
		return nil
	})
	if h := heardNow["a"]; h.pcm != nil {
		t.Error("the sound is still in memory")
	}
	dropHeard("a")
	want(bytesPerSec, sec, false, 404, "", 0)
}

// Recordings through the real model, as a device sends them but one after another:
//
//	LUNOKOD_HEAR_WAVS='<dictations>/*/*.wav' LUNOKOD_HEAR_OUT=<file, "<name>\t<text>" a line, as -demoHear writes> [LUNOKOD_HEAR_FILES=~/.lunokod/speech-model]
//	[LUNOKOD_HEAR_MODEL=nemotron-3.5] [LUNOKOD_HEAR_LANG=ru]
func TestHearingArchive(t *testing.T) {
	pattern, out := os.Getenv("LUNOKOD_HEAR_WAVS"), os.Getenv("LUNOKOD_HEAR_OUT")
	if pattern == "" {
		t.Skip()
	}
	if from := os.Getenv("LUNOKOD_HEAR_FILES"); from != "" {
		hearingAt = filepath.Join(t.TempDir(), "hearing")
		os.Symlink(from, hearingDir())
		defer func() {
			stopHear("the test is over", cmp.Or(os.Getenv("LUNOKOD_HEAR_MODEL"), hearFirst))
			hearingAt = ""
		}()
	}
	files, _ := filepath.Glob(pattern)
	var said strings.Builder
	var sound, spent float64
	for i, f := range files {
		wav, _ := os.ReadFile(f)
		pcm, id, text := wav[44:], fmt.Sprint(i), ""
		start := time.Now()
		for at := 0; at < len(pcm); at += 4800 {
			to := min(len(pcm), at+4800)
			st, m := hearSay(t, id, at, pcm[at:to], to == len(pcm), os.Getenv("LUNOKOD_HEAR_MODEL"), os.Getenv("LUNOKOD_HEAR_LANG"))
			if st != 200 {
				t.Fatal(f, st, m)
			}
			if s := m["text"].(string); !strings.HasPrefix(s, strings.TrimRight(text, "\ufffd")) {
				t.Errorf("%s: what was shown has changed: %q, %q", filepath.Base(f), text, s)
			} else {
				text = s
			}
		}
		sound, spent = sound+float64(len(pcm))/bytesPerSec, spent+time.Since(start).Seconds()
		fmt.Fprintf(&said, "%s\t%s\n", filepath.Base(f), text)
		if i%20 == 19 {
			fmt.Printf("%d/%d\n", i+1, len(files))
		}
	}
	t.Logf("%d recordings, %.0f s of sound in %.0f s", len(files), sound, spent)
	os.WriteFile(out, []byte(said.String()), 0o600)
}
