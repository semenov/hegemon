package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gen2brain/h265/heic"
	"golang.org/x/image/tiff"
)

const sandboxProgram = "bwrap"

// A project deleted on a machine without a desktop, and on one with it.
func TestTrash(t *testing.T) {
	emptyState(t)
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	dir := filepath.Join(conf().ProjectsDir, "an a%b")
	trash := func() {
		t.Helper()
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644)
		if _, err := trashFolder(dir); err != nil || isDir(dir) {
			t.Fatal(err)
		}
	}
	if !hasDesktop() {
		trash()
		trash()
		if got, _ := filepath.Glob(filepath.Join(ownTrash(), "an a%b-*", "f")); len(got) != 2 {
			t.Error(got)
		}
		if p := dirInfo(dir).Trash; p == "" {
			t.Error("the app isn't told where it goes")
		}
	}
	os.MkdirAll(filepath.Join(data, "Trash"), 0o700)
	trash()
	trash()
	if got, _ := filepath.Glob(filepath.Join(data, "Trash", "files", "an a%b*", "f")); len(got) != 2 {
		t.Error(got)
	}
	note, _ := os.ReadFile(filepath.Join(data, "Trash", "info", "an a%b.2.trashinfo"))
	if !strings.HasPrefix(string(note), "[Trash Info]\nPath="+conf().ProjectsDir+"/an%20a%25b\nDeletionDate=20") {
		t.Errorf("%s", note)
	}
	if p := dirInfo(dir).Trash; p != "" {
		t.Error(p)
	}
}

// Another disk: /dev/shm is one.
func TestTrashAcross(t *testing.T) {
	from, err := os.MkdirTemp("/dev/shm", "lunokod")
	if err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(from)
	os.WriteFile(filepath.Join(from, "f"), []byte("x"), 0o600)
	to := filepath.Join(t.TempDir(), "x")
	if err := moveAcross(from, to); err != nil || isDir(from) || !isFile(filepath.Join(to, "f")) {
		t.Fatal(err)
	}
}

// halves is red on the left and blue on the right.
func halves(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{255, 0, 0, 255}
			if x >= w/2 {
				c = color.RGBA{0, 0, 255, 255}
			}
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

// exifTurned is the picture as a JPEG that a camera held on its side has made, with a profile.
func exifTurned(m image.Image, how byte) []byte {
	var b bytes.Buffer
	jpeg.Encode(&b, m, nil)
	exif := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00")
	exif = append(exif, how, 0, 0, 0, 0, 0, 0)
	head := []byte{0xff, 0xd8, 0xff, 0xe1}
	head = binary.BigEndian.AppendUint16(head, uint16(2+len(exif)))
	return withProfile(append(append(head, exif...), b.Bytes()[2:]...), bytes.Repeat([]byte("p"), 70000))
}

func TestPictures(t *testing.T) {
	dir := t.TempDir()
	show := func(name string, data []byte, side string) image.Image {
		t.Helper()
		from, to := filepath.Join(dir, name), filepath.Join(dir, name+".jpg")
		os.WriteFile(from, data, 0o600)
		if err := toJPEG(from, to, side); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out, _ := os.ReadFile(to)
		m, err := jpeg.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return m
	}
	red := func(m image.Image, x, y int) bool { r, _, b, _ := m.At(x, y).RGBA(); return r > 2*b }
	var h, tf, big bytes.Buffer
	heic.Encode(&h, halves(400, 200))
	tiff.Encode(&tf, halves(400, 200), nil)
	png.Encode(&big, halves(4000, 2000))
	for name, data := range map[string][]byte{"a.heic": h.Bytes(), "a.tiff": tf.Bytes(), "a.png": big.Bytes()} {
		m := show(name, data, "100")
		if m.Bounds() != image.Rect(0, 0, 100, 50) || !red(m, 20, 25) || red(m, 80, 25) {
			t.Errorf("%s: %v", name, m.Bounds())
		}
	}
	m := show("turned.jpg", exifTurned(halves(400, 200), 6), "100") // the left is to be at the top
	if m.Bounds() != image.Rect(0, 0, 50, 100) || !red(m, 25, 20) || red(m, 25, 80) {
		t.Error(m.Bounds())
	}
	out, _ := os.ReadFile(filepath.Join(dir, "turned.jpg.jpg"))
	if turn, profile := pictureNotes(out); turn != 1 || len(profile) != 70000 {
		t.Error(turn, len(profile))
	}
	// From macOS, as an iPhone held upright makes them: 404×304, to be turned by a quarter.
	side, err := os.ReadFile("testdata/sideways.heic")
	if err != nil {
		t.Fatal(err)
	}
	if m := show("side.heic", side, "2560"); m.Bounds() != image.Rect(0, 0, 304, 404) {
		t.Error(m.Bounds())
	}
	bad := filepath.Join(dir, "bad.heic")
	os.WriteFile(bad, h.Bytes()[:h.Len()/2], 0o600)
	if err := toJPEG(bad, filepath.Join(dir, "x.jpg"), "100"); err == nil {
		t.Error("half a picture")
	}
}

func TestTurned(t *testing.T) {
	// 1 2      what each orientation makes of it, by rows
	// 3 4
	m := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range 4 {
		m.SetRGBA(i%2, i/2, color.RGBA{uint8(i + 1), 0, 0, 255})
	}
	for how, want := range []string{1: "1234", 2: "2143", 3: "4321", 4: "3412", 5: "1324", 6: "3142", 7: "4231", 8: "2413"} {
		if want == "" {
			continue
		}
		got, r := "", turned(m, how)
		for i := range 4 {
			got += string('0' + rune(r.RGBAAt(i%2, i/2).R))
		}
		if got != want {
			t.Errorf("%d: %s, want %s", how, got, want)
		}
	}
}

func TestUnit(t *testing.T) {
	text := unitText(`/home/me/a "b" $c 100%/lunokod`, "/bin:/x y%", "/home/me/a%b.log")
	for _, want := range []string{`ExecStart="/home/me/a \"b\" $$c 100%%/lunokod" serve`, `Environment="PATH=/bin:/x y%%"`, "StandardOutput=append:/home/me/a%%b.log"} {
		if !strings.Contains(text, want+"\n") {
			t.Errorf("no %s in\n%s", want, text)
		}
	}
	if _, err := exec.LookPath("systemd-analyze"); err == nil {
		f := filepath.Join(t.TempDir(), "x.service")
		os.WriteFile(f, []byte(unitText("/bin/true", "/bin", "/tmp/x.log")), 0o644)
		if out, err := exec.Command("systemd-analyze", "verify", "--user", f).CombinedOutput(); err != nil || strings.Contains(string(out), "x.service") {
			t.Errorf("%v %s", err, out)
		}
	}
	for in, want := range map[string]string{
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/lunokod.service\n": "lunokod.service",
		"0::/user.slice/user-1000.slice/user@1000.service/init.scope\n":                "",
		"0::/user.slice/user-1000.slice/session-3.scope\n":                             "",
		"0::/user.slice/user-1000.slice/user@1000.service\n":                           "",
	} {
		if got := unitOf(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

// After su there's no systemd of the user's to ask: what an installation left goes all the same.
func TestUninstallWithoutSystemd(t *testing.T) {
	config, run := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_RUNTIME_DIR", run)
	if runtimeDir() != run {
		t.Errorf("own folder: %s", runtimeDir())
	}
	link := filepath.Join(userUnits(), "default.target.wants", serviceLabel)
	os.MkdirAll(filepath.Dir(link), 0o755)
	os.WriteFile(serviceFile(serviceLabel), []byte(unitText("/bin/true", "/bin", "/tmp/x.log")), 0o644)
	os.Symlink(serviceFile(serviceLabel), link)
	if err := uninstallService(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{serviceFile(serviceLabel), link} {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s is still there", p)
		}
	}
	if err := uninstallService(); err != nil {
		t.Errorf("again: %v", err)
	}
	if os.Getuid() != 0 { // su leaves the variable of whoever called it
		t.Setenv("XDG_RUNTIME_DIR", "/")
		if want := "/run/user/" + strconv.Itoa(os.Getuid()); runtimeDir() != want {
			t.Errorf("somebody else's folder: %s", runtimeDir())
		}
	}
}

// A rented server opens nothing.
func TestCloudy(t *testing.T) {
	for _, x := range []struct {
		id, made string
		want     bool
	}{{"aws", "", true}, {"hetzner\n", "", true}, {"nocloud", "QEMU Standard PC", false}, {"", "LENOVO 20XW", false}, {"", "Amazon EC2 t3.small", true},
		{"", "Google Google Compute Engine", true}, {"", "Google Eve", false}, {"", "Microsoft Corporation Surface Laptop 4", false}, {"", "Microsoft Corporation Virtual Machine", true}} {
		if got := cloudy(x.id, x.made); got != x.want {
			t.Errorf("%q %q: %v", x.id, x.made, got)
		}
	}
}

// A folder made after another was deleted isn't taken for it, though it often gets its number on the disk.
func TestFileNumberIsItsOwn(t *testing.T) {
	dir := t.TempDir()
	had := map[uint64]bool{}
	for i := range 50 {
		at := filepath.Join(dir, "a")
		os.Mkdir(at, 0o755)
		n := fileNumber(at)
		os.Rename(at, at+"b")
		if n == 0 || had[n] || fileNumber(at+"b") != n {
			t.Fatal(i, n, had[n], fileNumber(at+"b"))
		}
		had[n] = true
		os.Remove(at + "b")
		time.Sleep(5 * time.Millisecond)
	}
}

// A task that changes nothing runs inside bubblewrap, which stays there as its parent: a command's endless output isn't Claude's own fault.
func TestRunawaySparesSandboxed(t *testing.T) {
	if err := trySandbox(); err != nil {
		t.Skip(err)
	}
	path := filepath.Join(realPath(t.TempDir()), "b.output")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	bin, args, err := sandboxed(nil, "/bin/sleep", []string{"60"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdout = f
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	in := cmd.Process.Pid
	defer func() { syscall.Kill(in, syscall.SIGKILL); cmd.Process.Kill(); cmd.Wait() }()
	waitFor(t, "sleep is there", func() bool {
		in = insideSandbox(cmd.Process.Pid)
		return strings.TrimSpace(textOf(fmt.Sprintf("/proc/%d/comm", in))) == "sleep"
	})
	pids, err := freezeWriters(path, in, cmd.Process.Pid)
	if err != nil || len(pids) != 0 {
		t.Fatal(pids, err)
	}
}
