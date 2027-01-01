package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// devicesRig: the home folder is a scratch one, simctl is staged.
func devicesRig(t *testing.T) (r *autoRig, main string, sims *[]simulator, gone *[]string) {
	if !hasSimulators {
		t.Skip("no simulators here")
	}
	r, main = twoRig(t)
	buildRig(t, main)
	home, real, run, of, settle := homeDir, realCopies, madeRun, devicesOf, devicesSettle
	sims, gone = &[]simulator{}, &[]string{}
	homeDir, realCopies, devicesSettle = t.TempDir(), func() bool { return true }, 0
	t.Cleanup(func() {
		homeDir, realCopies, madeRun, devicesOf, devicesSettle = home, real, run, of, settle
		clear(devicesSaid)
	})
	madeRun = func(limit time.Duration, env []string, name string, args ...string) (string, error) {
		if name != "xcrun" {
			return run(limit, env, name, args...)
		}
		if args[1] == "list" {
			b, _ := json.Marshal(map[string]any{"devices": map[string]any{"iOS": *sims}})
			return string(b), nil
		}
		*gone = append(*gone, strings.Join(args[1:], " "))
		*sims = slices.DeleteFunc(*sims, func(s simulator) bool { return s.UDID == args[2] })
		return "", nil
	}
	return r, main, sims, gone
}

func emulatorMade(t *testing.T, name string) (ini string) {
	t.Helper()
	write(t, filepath.Join(avdDir(), name+".avd", "userdata.img"), "x")
	ini = filepath.Join(avdDir(), name+".ini")
	write(t, ini, "x")
	return ini
}

// The copies' numbers are none of the real ones: a real emulator that runs has its name in its command line.
func TestDevicesGo(t *testing.T) {
	r, main, sims, gone := devicesRig(t)
	r.add("A")
	r.doing("A") // in copy 1
	workIn(t, main, 902, "hgm-bbbbbb")
	workIn(t, main, 903, "hgm-cccccc")
	for i, name := range []string{"Lunokod copy 1", "Lunokod copy 902", "Lunokod copy 902 iPad", "Lunokod copy 902 Duo", "Lunokod copy 9022", "Lunokod copy 902 mine", "My Lunokod copy 902", "iPhone 17", "Lunokod copy 903"} {
		*sims = append(*sims, simulator{UDID: "ID-" + strconv.Itoa(i), Name: name, State: "Shutdown", Data: filepath.Join(t.TempDir(), "data")})
	}
	(*sims)[8].State = "Booted"
	ours := []string{emulatorMade(t, "lunokod-902-29"), emulatorMade(t, "lunokod-902-36")}
	theirs := []string{emulatorMade(t, "lunokod-1-36"), emulatorMade(t, "lunokod-902-30"), emulatorMade(t, "lunokod-9022-36"), emulatorMade(t, "other-902-36")}

	now := time.Now()
	late := now.Add(buildIdle + time.Minute)
	r.c.dropDevices(late) // the project is "one"
	if len(*gone) > 0 {
		t.Fatal("another project's: ", *gone)
	}
	devicesOf = "one"
	r.c.dropDevices(now.Add(buildIdle - time.Minute))
	if len(*gone) > 0 || !there(ours[0]) {
		t.Fatal("too early: ", *gone)
	}
	diskFree = func(string) int64 { return buildRoom - 1 }
	r.c.dropDevices(now.Add(buildShort - time.Minute))
	if len(*gone) > 0 {
		t.Fatal("too early with little room: ", *gone)
	}
	r.c.dropDevices(now.Add(buildShort + time.Minute))
	if want := []string{"delete ID-1", "delete ID-2", "delete ID-3"}; !slices.Equal(*gone, want) {
		t.Fatalf("got %q, want %q", *gone, want)
	}
	for _, p := range ours {
		if there(p) || there(strings.TrimSuffix(p, ".ini")+".avd") {
			t.Fatal("stays: " + p)
		}
	}
	for _, p := range theirs {
		if !there(p) || !there(strings.TrimSuffix(p, ".ini")+".avd") {
			t.Fatal("gone: " + p)
		}
	}
	if there(goneDir(main)) {
		t.Fatal("moved, and not deleted")
	}
	// A scratch server has copies of the same names.
	(*sims)[len(*sims)-1].State = "Shutdown"
	realCopies = func() bool { return false }
	r.c.dropDevices(late)
	if len(*gone) != 3 {
		t.Fatal("by a scratch server: ", *gone)
	}
}

// One that's used stays, though no task is in its copy; and a task that comes just before it is removed keeps it.
func TestDevicesInUse(t *testing.T) {
	r, main, sims, gone := devicesRig(t)
	devicesOf = "one"
	dir := workIn(t, main, 902, "hgm-bbbbbb").Dir
	data := t.TempDir()
	*sims = []simulator{{UDID: "ABCD-2", Name: "Lunokod copy 902", State: "Shutdown", Data: data}}
	late := time.Now().Add(buildIdle + time.Minute)
	stays := func(what string) {
		t.Helper()
		if r.c.dropDevices(late); len(*gone) > 0 {
			t.Fatal("gone, though " + what)
		}
	}
	for _, x := range []struct{ what, dir, arg string }{
		{"a program names its ID", "/", "ABCD-2"},
		{"a program names it", "/", "Lunokod copy 902"},
		{"a program works in the copy", dir, "x"},
		{"a program works in its folder", data, "x"},
	} {
		cmd := exec.Command("/bin/sh", "-c", "echo up; cat", x.arg)
		cmd.Dir = x.dir
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		out.Read(make([]byte, 3))
		stays(x.what)
		in.Close()
		cmd.Wait()
	}
	asked := filepath.Join(homeDir, ".lunokod", "sims", "ABCD-2")
	write(t, asked, "")
	os.Chtimes(asked, late, late)
	stays("its script was just asked for it")
	os.Remove(asked)

	d := devicesOfCopy(902, *sims)[0]
	touch := copyUsed(dir)
	os.Chtimes(touch, late, late)
	if why, err := r.c.dropDevice(late, 902, d); why == "" || err != nil || len(*gone) > 0 {
		t.Fatalf("a task has just been there: %q %v", why, err)
	}
	old := time.Now()
	os.Chtimes(touch, old, old)
	if r.c.dropDevices(late); len(*gone) != 1 {
		t.Fatal("nobody uses it, and it stays: ", devicesSaid)
	}
}

// What would go from the real copies, nothing deleted: LUNOKOD_DEVICES_DRY=1 ../tools/go.sh test -run TestDevicesDry -v .
// (which copies tasks are in isn't known here). LUNOKOD_DEVICES_DROP=<n>: those of that copy really go, whoever is in it.
func TestDevicesDry(t *testing.T) {
	dry, drop := os.Getenv("LUNOKOD_DEVICES_DRY"), os.Getenv("LUNOKOD_DEVICES_DROP")
	if dry == "" && drop == "" {
		t.Skip("LUNOKOD_DEVICES_DRY isn't set")
	}
	sims := simulatorsHere()
	for n := 1; n < 100; n++ {
		dir := filepath.Join(homeDir, ".lunokod", "copies", devicesOf+"-"+strconv.Itoa(n))
		for _, d := range devicesOfCopy(n, sims) {
			used := time.Duration(0)
			if st, err := os.Stat(copyUsed(dir)); err == nil {
				used = time.Since(st.ModTime()).Round(time.Minute)
			}
			fmt.Printf("%s, on %q, used %v ago: %s, %d MB; stays: %q\n", filepath.Base(dir), gitBranch(dir), used, d.Name, ownSize(d.Data)>>20, d.stays(time.Now(), dir))
			if drop != strconv.Itoa(n) {
				continue
			}
			before, at := diskFree(homeDir), time.Now()
			if err := d.remove(filepath.Join(filepath.Dir(avdDir()), "gone-test")); err != nil {
				t.Fatal(err)
			}
			took := time.Since(at)
			os.RemoveAll(filepath.Join(filepath.Dir(avdDir()), "gone-test"))
			fmt.Printf("   removed in %v; free %d MB before, %d after\n", took, before>>20, diskFree(homeDir)>>20)
		}
	}
}
