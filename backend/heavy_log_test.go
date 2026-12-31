package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProcessMemory(t *testing.T) {
	if m := processMemory(os.Getpid()); m < 1<<20 || m > 64*gb {
		t.Error("this one:", m)
	}
	if m := processMemory(1 << 30); m != 0 {
		t.Error("one that isn't there:", m)
	}
}

// What a heavy command took is written down: also of a program that left its tree, and what it waited for.
func TestHeavyWritten(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no python3")
	}
	r := newHeavyRig(t)
	setMachine(t, func(m *machine) { m.Free = m.keep() + gb })
	hold := "import time,os\nif %s: os.setsid()\nb=bytearray(os.urandom(1<<20))*60\ntime.sleep(4)"
	mine, left := strings.Replace(hold, "%s", "0", 1), strings.Replace(hold, "%s", "1", 1)
	script := python + " -c '" + left + "' & " + python + " -c '" + mine + "'; exit 3"
	cmd := exec.Command(r.bin, "heavy", "--memory", "4G", "--", "sh", "-c", "("+strings.Replace(script, "& ", "&) ; ", 1))
	cmd.Env = append(os.Environ(), "HEGEMON_CHAT=x")
	done := make(chan error, 1)
	go func() { _, err := cmd.CombinedOutput(); done <- err }()
	waitFor(t, "it to wait", func() bool {
		return slices.ContainsFunc(readLine(), func(x ticket) bool { return x.Lacks != nil && x.Lacks.What == "memory" })
	})
	time.Sleep(1500 * time.Millisecond)
	setMachine(t, nil)
	if err := <-done; err == nil || !strings.Contains(err.Error(), "status 3") {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(heavyLogFile())
	var run heavyRun
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	if run.Asked != 4096 || run.Code != 3 || run.For["memory"] < 1 || run.Waited < 1 || run.Ran < 3 || run.Peak < 115 || run.Peak > 1000 {
		t.Errorf("%+v", run)
	}
	if s := heavyLogText(); !strings.Contains(s, "4096") || !strings.Contains(s, "python3 -c") {
		t.Error(s)
	}
	// It doesn't grow for ever.
	os.WriteFile(heavyLogFile(), make([]byte, heavyLogMost+1), 0o600)
	run.write()
	if st, err := os.Stat(heavyLogFile()); err != nil || st.Size() > 2000 {
		t.Error("not begun anew:", err)
	}
}

func TestHeavyName(t *testing.T) {
	a := heavyName("/Users/me/copies/shop-1/android/gradlew -p /Users/me/copies/shop-1/android :app:assembleDebug")
	if b := heavyName("/Users/me/copies/shop-2/android/gradlew -p /Users/me/copies/shop-2/android :app:assembleDebug"); a != b || !strings.HasPrefix(a, "gradlew ") {
		t.Error(a, b)
	}
}
