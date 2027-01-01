package main

import (
	"cmp"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The simulators and Android emulators of this project's own copies go when no task has been in the copy for some hours, by the
// builds' rule (builds.go; the user, Dec 31: "yes, let it delete them itself", after 17 simulators and 14 emulators had taken up to
// 90 GB in a night). tools/sim.sh and tools/android.sh make them, by these very names, and make them anew when they're gone.
// Nothing else is touched: no other simulator, no emulator in ~/.android. docs/task-copies.md, In copies.

// devicesOf is the project whose tools name them so. A variable for the tests.
var devicesOf = "lunokod"

// namesDevices: the project's folder may still have the old name.
func namesDevices(project string) bool {
	return project == devicesOf || devicesOf == nowWord && project == oldWord
}

var emulatorAPIs = []string{"29", "36"}

// realCopies: these are the copies the devices are named after, not a scratch server's or a test's, which would hit the real ones by
// the same names. A variable for the tests.
var realCopies = func() bool { return copiesRoot() == ourHome("copies") }

// devicesSettle: simctl answers in 0.1 s, and the room of nine came back in 40 s, not in 15. A variable for the tests.
var devicesSettle = time.Minute

type copyDevice struct {
	Name  string
	ID    string // a simulator's; an emulator has none
	State string // a simulator's
	Data  string // its folder
	Asked string // the file its script touches when it's wanted
}

func avdDir() string { return ourHome("android", "avd") }

// devicesOfCopy is those of copy n, by their exact names.
func devicesOfCopy(n int, sims []simulator) (out []copyDevice) {
	for _, s := range sims {
		for _, word := range []string{"Lunokod", "Hegemon"} { // the second until Jan 1, 2027
			name := word + " copy " + strconv.Itoa(n)
			if (s.Name == name || s.Name == name+" iPad" || s.Name == name+" Duo") && s.UDID != "" && s.Data != "" {
				out = append(out, copyDevice{s.Name, s.UDID, s.State, s.Data, ourHome("sims", s.UDID)})
			}
		}
	}
	for _, word := range []string{nowWord, oldWord} {
		for _, api := range emulatorAPIs {
			d := copyDevice{Name: word + "-" + strconv.Itoa(n) + "-" + api, Asked: ourHome("android", "emulator-"+strconv.Itoa(5600+2*n))}
			d.Data = filepath.Join(avdDir(), d.Name+".avd")
			if isDir(d.Data) || isFile(d.ini()) {
				out = append(out, d)
			}
		}
	}
	return out
}

func (d copyDevice) ini() string { return strings.TrimSuffix(d.Data, ".avd") + ".ini" }

// needed says why it stays, "" if nobody uses it.
func (d copyDevice) needed(now time.Time, procs []procFiles) string {
	if d.ID != "" && d.State != "Shutdown" { // tools/sim-idle.py shuts it down within minutes
		return "it's " + cmp.Or(d.State, "in an unknown state")
	}
	if st, err := os.Stat(d.Asked); err == nil && now.Sub(st.ModTime()) < idleNow() {
		return "it was asked for lately"
	}
	named := regexp.MustCompile(`\b` + regexp.QuoteMeta(d.Name) + `\b`)
	real, err := filepath.EvalSymlinks(d.Data)
	if err != nil {
		real = d.Data
	}
	for _, p := range procs {
		if p.worksIn(real, real) || p.worksIn(d.Data, d.Data) || named.MatchString(p.Args) || d.ID != "" && strings.Contains(p.Args, d.ID) {
			return "program " + strconv.Itoa(p.Pid) + " " + p.Name + " uses it"
		}
	}
	return ""
}

// stays also looks at who works in its copy.
func (d copyDevice) stays(now time.Time, dir string) string {
	procs, err := programs()
	if err != nil {
		return "the running programs can't be seen: " + err.Error()
	}
	return cmp.Or(copyNeeded(dir, func() ([]procFiles, error) { return procs, nil }), d.needed(now, procs))
}

// remove takes it away; what's left to delete of an emulator is in gone.
func (d copyDevice) remove(gone string) error {
	if d.ID != "" {
		_, err := madeRun(time.Minute, nil, "xcrun", "simctl", "delete", d.ID)
		if err == nil {
			os.Remove(d.Asked)
		}
		return err
	}
	// The .ini first: without it the script makes the emulator anew, whatever is left of it.
	if err := os.Remove(d.ini()); err != nil && !os.IsNotExist(err) {
		return err
	}
	to := filepath.Join(gone, strconv.FormatInt(time.Now().UnixNano(), 36))
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	if err := os.Rename(d.Data, filepath.Join(to, filepath.Base(d.Data))); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

var devicesSaid = map[string]string{} // what the log says of one that stays; under buildsMu

// dropDevices removes those of the copies no task is in. No lock held.
func (c *Chat) dropDevices(now time.Time) {
	if !realCopies() {
		return
	}
	buildsMu.Lock()
	defer buildsMu.Unlock()
	main, free := c.freeCopiesNow(now)
	if len(free) == 0 || !namesDevices(copiesName(main)) {
		return
	}
	sims := simulatorsHere()
	before, count, sum := diskFree(homeDir), 0, int64(0)
	for _, f := range free {
		for _, d := range devicesOfCopy(f.n, sims) {
			why, size := d.stays(now, f.dir), int64(0)
			var err error
			if why == "" {
				size = ownSize(d.Data) // it takes a while, so before the lock
				why, err = c.dropDevice(now, f.n, d)
			}
			if err != nil {
				log.Printf("copy %s: %s can't be deleted: %v", f.dir, d.Name, err)
				continue
			}
			if why != "" {
				if devicesSaid[d.Name] != why {
					log.Printf("copy %s: %s stays: %s", f.dir, d.Name, why)
				}
				devicesSaid[d.Name] = why
				continue
			}
			delete(devicesSaid, d.Name)
			count, sum = count+1, sum+size
			log.Printf("copy %s: device removed, %s, %d MB, not used for %v", f.dir, d.Name, size>>20, now.Sub(f.used).Round(time.Minute))
		}
	}
	if gone := goneDir(main); there(gone) {
		if err := removeAll(gone); err != nil {
			log.Printf("copy %s: %v", gone, err)
		}
	}
	if count > 0 {
		time.Sleep(devicesSettle)
		log.Printf("copies: devices removed: %d, %d MB by their files; free on the disk: %d MB before, %d MB after", count, sum>>20, before>>20, diskFree(homeDir)>>20)
	}
}

func simulatorsHere() []simulator {
	if !hasSimulators {
		return nil
	}
	sims, err := simulators()
	if err != nil {
		log.Printf("copies: the simulators can't be seen: %v", err)
	}
	return sims
}

// dropDevice looks once more, at everything, and removes it, while no task can get a copy. why: it stays.
func (c *Chat) dropDevice(now time.Time, n int, d copyDevice) (why string, err error) {
	if !serving.TryRLock() {
		return "the server is going over to a new version", nil
	}
	defer serving.RUnlock()
	c.autoMu.Lock()
	defer c.autoMu.Unlock()
	main, free := c.freeCopies(now)
	if !slices.ContainsFunc(free, func(f freeCopy) bool { return f.n == n }) {
		return "the copy is in use again", nil
	}
	if d.ID != "" { // on again, or another by now
		sims := devicesOfCopy(n, simulatorsHere())
		at := slices.IndexFunc(sims, func(x copyDevice) bool { return x.ID == d.ID && x.Name == d.Name })
		if at < 0 {
			return "it can't be seen", nil
		}
		d = sims[at]
	}
	if why := d.stays(now, copyDir(main, n)); why != "" {
		return why, nil
	}
	return "", d.remove(goneDir(main))
}
