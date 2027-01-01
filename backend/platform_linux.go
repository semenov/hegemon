package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"log"
	"net"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gen2brain/h265/heic"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	"golang.org/x/sys/unix"
)

// All that ties the server to Linux; what each is for: platform.go, why it's so: docs/linux.md.

// ---- words ----

const (
	computer       = "computer"
	computerKind   = "linux" // for the relay's list and the app's icon
	serviceManager = "systemd"
	serviceTool    = "systemctl"
	outsideKinds   = `a browser, headless too (Playwright, Chromium, Chrome, Firefox); starting, stopping or restarting a service of the system (systemctl, and any program that calls it); a build tool with a sandbox of its own (bubblewrap, user namespaces)`
	startsAt       = "as a service of systemd's"
	madeThings     = "containers and their images, virtual machines"
	madeOnes       = "a virtual machine"
	madeKinds      = "container | image | volume | network | vm | process"
	whisperInstall = "build whisper.cpp"
)

// ---- guarded folders: Linux asks nothing ----

const (
	foldersPrompt = ""
	searchRefused = ""
)

const homeOfPrograms = "snap"

var foldersOfSystem = []string{"/proc", "/sys", "/run", "/snap", "/boot"}

var guardedFolders []string

// ---- places ----

const (
	packagesBin = "/usr/local/bin"
	usualPath   = packagesBin + ":/usr/bin:/bin:/usr/local/sbin:/usr/sbin:/sbin"
)

var buildCaches []string // ~/.cache, as everywhere

func stateHome() string {
	return cmp.Or(os.Getenv("XDG_STATE_HOME"), filepath.Join(homeDir, ".local", "state"))
}
func logsDir() string { return stateHome() }

func systemName() string { return "" } // the host's name does

// lanName is the name by which others in the same network find this computer whatever its address is, if Avahi is there to answer for it.
func lanName() string {
	if _, err := os.Stat("/run/avahi-daemon/socket"); err != nil {
		return ""
	}
	h, _ := os.Hostname()
	if h, _, _ = strings.Cut(h, "."); h == "" {
		return ""
	}
	return h + ".local"
}

// madeNet: a network that a program here has made, for containers, virtual machines or a VPN.
func madeNet(name string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "lxc", "lxd", "podman", "cni", "flannel", "tun", "tap", "wg", "tailscale", "zt", "nebula"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// inCloud: a rented server. There a private address may be a public one from outside (Amazon and Google pass on what comes to it), so nothing is
// opened at all. By what cloud-init says, else by the maker of the machine.
func inCloud() bool {
	id, _ := os.ReadFile("/run/cloud-init/cloud-id")
	vendor, _ := os.ReadFile("/sys/class/dmi/id/sys_vendor")
	product, _ := os.ReadFile("/sys/class/dmi/id/product_name")
	return cloudy(string(id), string(vendor)+" "+string(product))
}

func cloudy(cloudID, made string) bool {
	switch id := strings.TrimSpace(cloudID); id {
	case "", "nocloud", "none", "lxd", "multipass", "wsl": // a machine of one's own, or no cloud-init
	default:
		return true
	}
	for _, s := range []string{"Amazon EC2", "Google Compute Engine", "DigitalOcean", "Hetzner", "Microsoft Corporation Virtual Machine", "OpenStack", "Alibaba Cloud", "Tencent Cloud",
		"Scaleway", "Linode", "Akamai", "Vultr", "UpCloud", "OracleCloud", "Yandex", "OVH", "Exoscale"} {
		if strings.Contains(made, s) {
			return true
		}
	}
	return false
}

// ---- the Trash ----

func dataHome() string {
	return cmp.Or(os.Getenv("XDG_DATA_HOME"), filepath.Join(homeDir, ".local", "share"))
}

// removeWindow takes away the window (docs/linux-app.md, The package), by its own script; "" if there's none. drop: what it kept too.
func removeWindow(drop bool) (string, error) {
	script := filepath.Join(dataHome(), "lunokod", "current", "install")
	if _, err := os.Stat(script); err != nil {
		return "", nil
	}
	args := []string{script, "--remove"}
	if drop {
		args = append(args, "--delete-chats")
	}
	cmd := exec.Command("sh", args...)
	cmd.Env = append(os.Environ(), "HOME="+homeDir)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// ownTrash is where deleted projects go on a machine without a desktop. Nothing empties it.
func ownTrash() string { return filepath.Join(stateDir, "trash") }

// hasDesktop: there's a desktop, so somebody sees its Trash and can restore from it.
func hasDesktop() bool {
	if isDir(filepath.Join(dataHome(), "Trash")) {
		return true
	}
	for _, d := range []string{"/usr/share/xsessions", "/usr/share/wayland-sessions"} {
		if files, _ := os.ReadDir(d); len(files) > 0 {
			return true
		}
	}
	return false
}

func trashPlace() string {
	if hasDesktop() {
		return ""
	}
	return tildePath(ownTrash())
}

// moveToTrash says where it lies there.
func moveToTrash(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if !hasDesktop() {
		if err := os.MkdirAll(ownTrash(), 0o700); err != nil {
			return "", err
		}
		// The time says when, and keeps two of one name apart.
		base := filepath.Join(ownTrash(), filepath.Base(path)+"-"+time.Now().Format("20060102-150405"))
		to := base
		for n := 2; ; n++ {
			if _, err := os.Lstat(to); os.IsNotExist(err) {
				return to, moveAcross(path, to)
			}
			to = fmt.Sprintf("%s-%d", base, n)
		}
	}
	// freedesktop.org's Trash: a note of where it was, then the thing itself under the same name.
	files, info := filepath.Join(dataHome(), "Trash", "files"), filepath.Join(dataHome(), "Trash", "info")
	for _, d := range []string{files, info} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return "", err
		}
	}
	name := filepath.Base(path)
	for n := 2; ; n++ {
		note := filepath.Join(info, name+".trashinfo")
		f, err := os.OpenFile(note, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil && !os.IsExist(err) {
			return "", err
		}
		if err == nil {
			_, err = fmt.Fprintf(f, "[Trash Info]\nPath=%s\nDeletionDate=%s\n", (&url.URL{Path: path}).EscapedPath(), time.Now().Format("2006-01-02T15:04:05"))
			err = errors.Join(err, f.Close())
			to := filepath.Join(files, name)
			if _, there := os.Lstat(to); err == nil && os.IsNotExist(there) {
				if err = moveAcross(path, to); err == nil {
					return to, nil
				}
			}
			if _, there := os.Lstat(to); err != nil {
				if os.IsNotExist(there) {
					os.Remove(note)
				}
				return "", err
			}
			os.Remove(note) // something without a note has that name
		}
		name = fmt.Sprintf("%s.%d", filepath.Base(path), n)
	}
}

// trashNote is the path of freedesktop's note on what lies in its Trash, "" for our own.
func trashNote(path string) string {
	files := filepath.Dir(path)
	if filepath.Base(files) != "files" || filepath.Base(filepath.Dir(files)) != "Trash" {
		return ""
	}
	return filepath.Join(filepath.Dir(files), "info", filepath.Base(path)+".trashinfo")
}

func takeFromTrash(from, to string) error {
	if err := moveAcross(from, to); err != nil {
		return err
	}
	if note := trashNote(from); note != "" {
		os.Remove(note)
	}
	return nil
}

// moveAcross renames; to another disk mv copies it all first, and only then removes it here.
func moveAcross(from, to string) error {
	err := os.Rename(from, to)
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if out, err := exec.Command("mv", "-T", "--", from, to).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, lastLines(strings.TrimSpace(string(out)), 1))
	}
	return nil
}

// ---- staying awake ----

var awakeRefused sync.Once // said in the log once

// stayAwake holds a laptop from falling asleep by itself until stop, or until we end (its stdin closes then). A closed
// lid still puts it to sleep. The system may allow it only to somebody at the screen; a server doesn't sleep anyway.
func stayAwake() (stop func(), err error) {
	for _, what := range []string{"idle:sleep", "idle"} {
		if stop, err = inhibit(what); err == nil {
			return stop, nil
		}
	}
	awakeRefused.Do(func() { log.Printf("the computer may fall asleep during work: %v", err) })
	return func() {}, nil
}

// Not on Linux: a server there doesn't sleep, and a laptop's desktop has the same switch of its own; systemd-inhibit knows nothing of the
// charger. sleepNow is nil, so the app has no switch.
func awakeOnPower() (stop func(), ended <-chan struct{}, err error) {
	return nil, nil, errors.New("not on Linux")
}

func sleepNow() *sleepState { return nil }

func inhibit(what string) (stop func(), err error) {
	cmd := exec.Command("systemd-inhibit", "--what="+what, "--who=Lunokod", "--why=Tasks are being done", "sh", "-c", "echo held; exec cat")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var said bytes.Buffer
	cmd.Stderr = &said
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	end := func() { in.Close(); syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); cmd.Wait() }
	late := time.AfterFunc(10*time.Second, func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
	line, _ := bufio.NewReader(out).ReadString('\n')
	if !late.Stop() || line != "held\n" {
		end()
		return nil, fmt.Errorf("systemd-inhibit: %s", cmp.Or(lastLines(strings.TrimSpace(said.String()), 1), "no answer"))
	}
	return end, nil
}

// ---- pictures ----

// maxPixels: a decoded pixel takes 4 bytes and more, and a server may be small. A phone's largest photo has 48 million.
const maxPixels = 120_000_000

// The conversion runs in a process of its own, our program again: a broken picture may bring down only that, and its
// memory goes back at once.
const pictureCommand = "convert-picture"

func init() {
	if len(os.Args) == 5 && os.Args[1] == pictureCommand {
		if err := convertPicture(os.Args[2], os.Args[3], os.Args[4]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}

var converting sync.Mutex // one at a time

// toJPEG writes a picture as a JPEG at most side pixels on a side: HEIC, TIFF, BMP, WebP, PNG, GIF, JPEG.
func toJPEG(from, to, side string) error {
	converting.Lock()
	defer converting.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Not by its path: a new version may be there already.
	out, err := exec.CommandContext(ctx, "/proc/self/exe", pictureCommand, from, to, side).CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("it took over a minute")
	}
	if err != nil {
		first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return errors.New(cmp.Or(clip(first, 200), err.Error()))
	}
	return nil
}

func convertPicture(from, to, side string) error {
	most, err := strconv.Atoi(side)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	size, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if size.Width < 1 || size.Height < 1 || size.Width > maxPixels/size.Height {
		return fmt.Errorf("%d×%d pixels are too many", size.Width, size.Height)
	}
	var img image.Image
	var profile []byte
	turn := 1
	if kind == "heic" || kind == "heif" { // it turns them itself
		var ci heic.ColorInfo
		img, ci, err = heic.DecodeColor(bytes.NewReader(data), heic.Options{AutoRotate: true})
		profile = ci.ICCP
	} else {
		img, _, err = image.Decode(bytes.NewReader(data))
		turn, profile = pictureNotes(data)
	}
	if err != nil {
		return err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > most {
		w, h = max(1, w*most/long), max(1, h*most/long)
	}
	small := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(small, small.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.BiLinear.Scale(small, small.Bounds(), img, b, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, turned(small, turn), &jpeg.Options{Quality: 80}); err != nil {
		return err
	}
	return os.WriteFile(to, withProfile(out.Bytes(), profile), 0o600)
}

// turned is the picture as EXIF's orientation (1 to 8) says it's to be looked at.
func turned(m *image.RGBA, how int) *image.RGBA {
	if how < 2 || how > 8 {
		return m
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	size := image.Rect(0, 0, w, h)
	if how >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	out := image.NewRGBA(size)
	for y := range h {
		for x := range w {
			tx, ty := x, y
			switch how {
			case 2:
				tx = w - 1 - x
			case 3:
				tx, ty = w-1-x, h-1-y
			case 4:
				ty = h - 1 - y
			case 5:
				tx, ty = y, x
			case 6:
				tx, ty = h-1-y, x
			case 7:
				tx, ty = h-1-y, w-1-x
			case 8:
				tx, ty = y, w-1-x
			}
			out.SetRGBA(tx, ty, m.RGBAAt(x, y))
		}
	}
	return out
}

const iccMark = "ICC_PROFILE\x00"

// pictureNotes finds in a JPEG or a TIFF how it's turned and, in a JPEG, its colours' profile.
func pictureNotes(data []byte) (turn int, profile []byte) {
	if !bytes.HasPrefix(data, []byte{0xff, 0xd8}) {
		return tiffTurn(data), nil
	}
	turn = 1
	for at := 2; at+4 <= len(data) && data[at] == 0xff && data[at+1] != 0xda; {
		n := int(binary.BigEndian.Uint16(data[at+2:]))
		if n < 2 || at+2+n > len(data) {
			break
		}
		part := data[at+4 : at+2+n]
		switch {
		case data[at+1] == 0xe1 && bytes.HasPrefix(part, []byte("Exif\x00\x00")):
			turn = tiffTurn(part[6:])
		case data[at+1] == 0xe2 && bytes.HasPrefix(part, []byte(iccMark)) && len(part) > len(iccMark)+2:
			profile = append(profile, part[len(iccMark)+2:]...)
		}
		at += 2 + n
	}
	return turn, profile
}

// tiffTurn is the orientation in the first list of tags of a TIFF, which EXIF is too.
func tiffTurn(data []byte) int {
	var order binary.ByteOrder = binary.LittleEndian
	switch {
	case bytes.HasPrefix(data, []byte("MM\x00*")):
		order = binary.BigEndian
	case !bytes.HasPrefix(data, []byte("II*\x00")):
		return 1
	}
	if len(data) < 8 {
		return 1
	}
	at := int64(order.Uint32(data[4:]))
	if at+2 > int64(len(data)) {
		return 1
	}
	for n := range int64(order.Uint16(data[at:])) {
		tag := at + 2 + n*12
		if tag+12 > int64(len(data)) {
			break
		}
		if order.Uint16(data[tag:]) == 0x112 {
			return int(order.Uint16(data[tag+8:]))
		}
	}
	return 1
}

// withProfile puts the colours' profile into a JPEG: an iPhone's photos have wider colours than are taken for granted.
func withProfile(pic, profile []byte) []byte {
	const most = 65000
	parts := (len(profile) + most - 1) / most
	if parts == 0 || parts > 255 {
		return pic
	}
	out := bytes.NewBuffer(append([]byte{}, pic[:2]...))
	for i := range parts {
		p := profile[i*most : min(len(profile), (i+1)*most)]
		out.Write([]byte{0xff, 0xe2})
		binary.Write(out, binary.BigEndian, uint16(2+len(iccMark)+2+len(p)))
		out.WriteString(iccMark)
		out.Write([]byte{byte(i + 1), byte(parts)})
		out.Write(p)
	}
	out.Write(pic[2:])
	return out.Bytes()
}

const cloneHint = "cp -a --reflink=auto copies a folder from there, if it doesn't have its own path written into it"

const gitInstall = "sudo apt install git (or as your system does it)"

func gitThere() bool { _, err := exec.LookPath("git"); return err == nil }

func offerGit() bool { return false }

// ---- files and processes ----

func copyTree(from, into string) error {
	if out, err := exec.Command("cp", "-Rp", from, into).CombinedOutput(); err != nil {
		return fmt.Errorf("%s", lastLines(string(out), 2))
	}
	return nil
}

// processEnvs is the environment of every process of the user's, in one text.
func processEnvs() (string, error) {
	files, err := filepath.Glob("/proc/[0-9]*/environ")
	var b strings.Builder
	for _, f := range files {
		data, _ := os.ReadFile(f) // another user's, or just gone
		b.WriteString(strings.ReplaceAll(string(data), "\x00", " ") + "\n")
	}
	return b.String(), err
}

func processEnv(pid int) string {
	data, _ := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	return strings.ReplaceAll(string(data), "\x00", " ")
}

// programs is what the running programs have to do with folders; of another user's only the command can be read.
func programs() (ps []procFiles, err error) {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	for _, d := range dirs {
		p := procFiles{}
		p.Pid, _ = strconv.Atoi(filepath.Base(d))
		p.Name = strings.TrimSpace(textOf(d + "/comm"))
		p.Args = strings.ReplaceAll(textOf(d+"/cmdline"), "\x00", " ")
		p.Cwd, _ = os.Readlink(d + "/cwd")
		if exe, err := os.Readlink(d + "/exe"); err == nil {
			p.Files = append(p.Files, exe)
		}
		fds, _ := filepath.Glob(d + "/fd/*")
		for _, f := range fds {
			if to, err := os.Readlink(f); err == nil && strings.HasPrefix(to, "/") {
				p.Files = append(p.Files, to)
			}
		}
		for _, l := range strings.Split(textOf(d+"/maps"), "\n") {
			if i := strings.Index(l, "/"); i >= 0 {
				p.Files = append(p.Files, l[i:])
			}
		}
		ps = append(ps, p)
	}
	if !slices.ContainsFunc(ps, func(p procFiles) bool { return p.Pid == os.Getpid() && p.Cwd != "" }) {
		return nil, errors.New("/proc doesn't show them")
	}
	return ps, nil
}

// writersOf is the user's programs that have one of the files open for writing.
func writersOf(paths ...string) (pids []int, err error) {
	fds, err := filepath.Glob("/proc/[0-9]*/fd/*")
	for _, f := range fds {
		if to, err := os.Readlink(f); err != nil || !slices.Contains(paths, to) {
			continue
		}
		dir := filepath.Dir(filepath.Dir(f))
		_, flags, _ := strings.Cut(textOf(filepath.Join(dir, "fdinfo", filepath.Base(f))), "flags:")
		words := strings.Fields(flags)
		if len(words) == 0 {
			continue
		}
		mode, _ := strconv.ParseInt(words[0], 8, 64)
		if pid, _ := strconv.Atoi(filepath.Base(dir)); pid > 0 && mode&syscall.O_ACCMODE != syscall.O_RDONLY && !slices.Contains(pids, pid) {
			pids = append(pids, pid)
		}
	}
	return pids, err
}

// insideSandbox is the program that bubblewrap runs, if that's what was started: it stays there itself, as its parent.
func insideSandbox(pid int) int {
	if strings.TrimSpace(textOf(fmt.Sprintf("/proc/%d/comm", pid))) != "bwrap" {
		return pid
	}
	for _, s := range strings.Fields(textOf(fmt.Sprintf("/proc/%d/task/%d/children", pid, pid))) {
		if in, err := strconv.Atoi(s); err == nil {
			return in
		}
	}
	return pid
}

// listenersOn is the user's programs that take connections on this port of the computer.
func listenersOn(port int) (all []listener, err error) {
	found := map[string]string{} // by socket
	for _, l := range tcpTable() {
		if l.port == port && l.state == "0A" {
			found["socket:["+l.inode+"]"] = net.JoinHostPort(l.host, strconv.Itoa(port))
		}
	}
	if len(found) == 0 {
		return nil, nil
	}
	fds, err := filepath.Glob("/proc/[0-9]*/fd/*")
	seen := map[string]bool{}
	for _, f := range fds {
		to, _ := os.Readlink(f)
		addr, ok := found[to]
		pid := strings.Split(f, "/")[2]
		if !ok || seen[pid+addr] {
			continue
		}
		seen[pid+addr] = true
		n, _ := strconv.Atoi(pid)
		all = append(all, listener{n, addr})
	}
	return all, err
}

// connectedTo: somebody is connected to a server on this port.
func connectedTo(port int) bool {
	return slices.ContainsFunc(tcpTable(), func(l tcpLine) bool { return l.port == port && l.state == "01" })
}

type tcpLine struct {
	host, state, inode string
	port               int
}

// tcpTable is /proc/net/tcp and tcp6: the addresses in hex, each four bytes backwards.
func tcpTable() (out []tcpLine) {
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		for _, l := range strings.Split(textOf(f), "\n") {
			w := strings.Fields(l)
			if len(w) < 10 {
				continue
			}
			host, port, ok := strings.Cut(w[1], ":")
			n, err := strconv.ParseInt(port, 16, 32)
			raw, bad := hex.DecodeString(host)
			if !ok || err != nil || bad != nil || len(raw)%4 != 0 {
				continue
			}
			for i := 0; i < len(raw); i += 4 {
				raw[i], raw[i+1], raw[i+2], raw[i+3] = raw[i+3], raw[i+2], raw[i+1], raw[i]
			}
			ip := net.IP(raw)
			if ip.IsUnspecified() {
				ip = net.IPv4(127, 0, 0, 1)
				if len(raw) == 16 {
					ip = net.IPv6loopback
				}
			}
			out = append(out, tcpLine{ip.String(), w[3], w[9], int(n)})
		}
	}
	return out
}

// folderOfProcess is where it works.
func folderOfProcess(pid int) string {
	dir, _ := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
	return dir
}

func byXcode(string) bool { return false }

func textOf(path string) string {
	data, _ := os.ReadFile(path) // it may just have ended
	return string(data)
}

func codePrint(path string) (string, error) { return fileHash(path) }

// ---- the sandbox: bubblewrap (lanes.go) ----

// trySandbox: whether bubblewrap is there, may work (Ubuntu since 24.04 forbids it by itself, docs/linux.md), and does
// close a folder.
func trySandbox() error {
	dir, err := os.MkdirTemp("", "lunokod-sandbox")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	closed := filepath.Join(dir, "closed")
	if err := os.Mkdir(closed, 0o700); err != nil {
		return err
	}
	bin, args, err := sandboxed([]string{closed}, "/bin/sh", []string{"-c", `echo x > "$0/open" && ! (echo x > "$0/closed/f") 2>/dev/null`, dir})
	if err != nil {
		return err
	}
	if out, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("bubblewrap: %v: %s", err, lastLines(strings.TrimSpace(string(out)), 1))
	}
	return nil
}

// sandboxed is the command run so that it can write nothing in these folders, given by their real paths: it sees the
// whole system as it is, with them mounted read-only. Landlock wouldn't do: it can only allow folders, and a new file right in
// the home folder, which Claude Code makes, can't be allowed without allowing all that's in it.
// The keys (keyFiles) aren't there for it: our state folder is an empty one with all the rest put back. Not each key covered by itself:
// the server puts those files in place anew, and the cover would go with the old one.
func sandboxed(dirs []string, bin string, args []string) (string, []string, error) {
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		return "", nil, errors.New("bubblewrap isn't installed")
	}
	// Without --die-with-parent: bwrap would be gone in the moment the server dies, before the leash has seen whose commands to end (leash.go).
	a := []string{"--dev-bind", "/", "/"}
	state := realPath(stateDir)
	if list, err := os.ReadDir(state); err == nil {
		a = append(a, "--tmpfs", state)
		keys := keyFiles()
		for _, e := range list {
			p := filepath.Join(state, e.Name())
			if key := slices.ContainsFunc(keys, func(k string) bool { return p == k || p == k+".tmp" }); !key && e.Type()&os.ModeSymlink == 0 {
				a = append(a, "--bind-try", p, p)
			}
		}
	}
	// The app's keys lie outside of it. The folder is made here if the app was never there: it can't be covered once the command runs.
	if k := appKeys(); os.MkdirAll(k, 0o700) == nil {
		a = append(a, "--tmpfs", realPath(k))
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil { // the copies' folder, before the first one: it can't be closed later
			return "", nil, err
		}
		a = append(a, "--ro-bind", d, d)
	}
	return bwrap, append(append(a, "--", bin), args...), nil
}

// askedByApp: nobody here gets a link by the socket: the window takes one from `lunokod pair` (docs/linux-app.md).
func askedByApp(net.Conn) error { return errors.New("no app gets one here") }

// ---- the service: systemd's, of the user's own ----

var serviceLabel = envOr("LUNOKOD_SERVICE", "lunokod") + ".service"

const oldServiceName = "hegemon.service"

// swapPaths has two paths change places in one step.
func swapPaths(a, b string) error {
	return unix.Renameat2(unix.AT_FDCWD, a, unix.AT_FDCWD, b, unix.RENAME_EXCHANGE)
}

func userUnits() string {
	return filepath.Join(cmp.Or(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(homeDir, ".config")), "systemd", "user")
}

func serviceFile(unit string) string { return filepath.Join(userUnits(), unit) }

// runtimeDir is this user's own: `su me` leaves the variable of whoever called it.
func runtimeDir() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if s, err := os.Stat(dir); err == nil && int(s.Sys().(*syscall.Stat_t).Uid) == os.Getuid() {
		return dir
	}
	return "/run/user/" + strconv.Itoa(os.Getuid())
}

// userSystemd: the user's own systemd runs and can be asked.
func userSystemd() bool {
	_, err := os.Stat(filepath.Join(runtimeDir(), "systemd", "private"))
	return err == nil
}

func lingers(name string) bool { return isFile(filepath.Join("/var/lib/systemd/linger", name)) }

// serviceReady is asked before anything is put on the disk: whether the user has a systemd of their own to run the service. After su
// or sudo there's none, unless they linger or are logged in elsewhere too. No systemd at all is installService's to say.
func serviceReady() error {
	if !isDir("/run/systemd/system") {
		return nil
	}
	u, err := user.Current()
	if err != nil {
		return err
	}
	// It starts with the computer then, and doesn't end with the last login. Not allowed to everybody: installService says what to do.
	lingering := lingers(u.Username) || exec.Command("loginctl", "--no-ask-password", "enable-linger").Run() == nil
	for range 50 { // it may be just starting
		if userSystemd() {
			return nil
		}
		if !lingering && !isDir(runtimeDir()) {
			break // nothing is starting it
		}
		time.Sleep(100 * time.Millisecond)
	}
	return noSystemd(u.Username)
}

func noSystemd(name string) error {
	return fmt.Errorf(`the service can't be set up from here: systemd isn't running for the user %[1]s, as happens after su or sudo. Do one of these, then run the same command again:
  - sign in to this computer as %[1]s, over ssh for example
  - as an administrator, run: sudo loginctl enable-linger %[1]s`, name)
}

// userctl asks the user's own systemd; without a login of theirs (su, a script) its place isn't in the environment.
func userctl(args ...string) (string, error) {
	cmd := exec.Command("systemctl", append([]string{"--user"}, args...)...)
	cmd.Env = append(os.Environ(), "XDG_RUNTIME_DIR="+runtimeDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("systemctl %s: %v %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// unitText is the service. Why each line: docs/linux.md.
func unitText(self, path, logPath string) string {
	percent := strings.NewReplacer("%", "%%")
	quote := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%")
	env := `"PATH=` + quote.Replace(path) + `"`
	for _, kv := range trialEnv() {
		env += ` "` + quote.Replace(kv) + `"`
	}
	return fmt.Sprintf(`# Written by "lunokod install".
[Unit]
Description=Lunokod: chats and tasks of coding agents
StartLimitIntervalSec=0

[Service]
Type=exec
ExecStart="%s" serve
Environment=%s
StandardOutput=append:%s
StandardError=inherit
Restart=always
RestartSec=1
KillMode=process
TimeoutStopSec=30
OOMPolicy=continue
TasksMax=infinity

[Install]
WantedBy=default.target
`, strings.ReplaceAll(quote.Replace(self), "$", "$$"), env, percent.Replace(logPath))
}

// installService has `<self> serve` run in the background now, from the computer's start, whether the user is logged in or
// not, and again whenever it ends.
func installService(self, path, logPath string) (notes []serviceNote, err error) {
	if !isDir("/run/systemd/system") {
		return nil, errors.New("this system isn't run by systemd: have `lunokod serve` started some way of your own, then `lunokod login` and `lunokod pair`")
	}
	if err := serviceReady(); err != nil {
		return nil, err
	}
	u, err := user.Current()
	if err != nil {
		return nil, err
	}
	os.MkdirAll(filepath.Dir(logPath), 0o755)
	if err := os.MkdirAll(userUnits(), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(serviceFile(serviceLabel), []byte(unitText(self, path, logPath)), 0o644); err != nil {
		return nil, err
	}
	if err := registerService(serviceLabel, serviceFile(serviceLabel)); err != nil {
		return nil, err
	}
	if !lingers(u.Username) {
		notes = append(notes, serviceNote{"linger", "It ends when you log out, and doesn't start with the computer, until this is run once: sudo loginctl enable-linger " + u.Username})
	}
	if err := trySandbox(); err != nil {
		notes = append(notes, serviceNote{"bubblewrap", fmt.Sprintf("If you like: tasks that only look into something could run beside the others, but %v. How: github.com/semenov/lunokod, docs/linux.md, Bubblewrap", err)})
	}
	return notes, nil
}

// programOf is the file that the unit starts, "" if there's no such unit.
func programOf(unit string) string {
	data, _ := os.ReadFile(serviceFile(unit))
	m := regexp.MustCompile(`(?m)^ExecStart="((?:[^"\\]|\\.)+)" serve$`).FindSubmatch(data)
	if m == nil {
		return ""
	}
	return strings.NewReplacer(`\\`, `\`, `\"`, `"`, "%%", "%", "$$", "$").Replace(string(m[1]))
}

func uninstallService() error { return dropService(serviceName()) }

// dropService ends the unit and forgets it.
func dropService(unit string) error {
	if !isFile(serviceFile(unit)) {
		return nil
	}
	if !userSystemd() { // so the service doesn't run either, and what "disable" does is done by hand
		links, _ := filepath.Glob(filepath.Join(userUnits(), "*.wants", unit))
		for _, l := range links {
			os.Remove(l)
		}
		return os.Remove(serviceFile(unit))
	}
	if _, err := userctl("disable", "--now", unit); err != nil {
		return err
	}
	os.Remove(serviceFile(unit))
	_, err := userctl("daemon-reload")
	return err
}

// stopService ends the server until registerService.
func stopService() error {
	_, err := userctl("stop", serviceName())
	return err
}

// openLink opens the user's own browser, if there's a screen.
func openLink(link string) bool {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" || os.Getenv("SSH_CONNECTION") != "" {
		return false
	}
	return exec.Command("xdg-open", link).Start() == nil
}

// sayOnScreen: nobody may be at the screen of a server; `lunokod` in the terminal and the log say it.
func sayOnScreen(string) {}

// ownService is the unit this process is, "" if systemd doesn't run it: what a chat runs is in the same group of
// processes, but isn't its main one.
func ownService() string {
	data, _ := os.ReadFile("/proc/self/cgroup")
	unit := unitOf(string(data))
	if unit == "" {
		return ""
	}
	if pid, _ := serviceJob(unit); pid != os.Getpid() {
		return ""
	}
	return unit
}

// unitOf is the innermost service in /proc/<pid>/cgroup, unless it's the user's systemd itself.
func unitOf(cgroup string) string {
	for _, l := range strings.Split(cgroup, "\n") {
		if name := filepath.Base(l); strings.HasSuffix(name, ".service") && !strings.HasPrefix(name, "user@") {
			return name
		}
	}
	return ""
}

func serviceJob(label string) (pid int, file string) {
	out, _ := userctl("show", "-p", "MainPID", "-p", "FragmentPath", label)
	for _, l := range strings.Split(out, "\n") {
		switch k, v, _ := strings.Cut(l, "="); k {
		case "MainPID":
			pid, _ = strconv.Atoi(v)
		case "FragmentPath":
			file = v
		}
	}
	return pid, file
}

// registerService has systemd read the unit's file again and start it anew.
func registerService(label, file string) error {
	if _, err := userctl("daemon-reload"); err != nil {
		return err
	}
	if _, err := userctl("enable", label); err != nil {
		return err
	}
	userctl("reset-failed", label)
	_, err := userctl("restart", label)
	return err
}

// servicesNaming is the user's unit that names this folder or something in it, "" if none does.
func servicesNaming(dir string) string {
	names := regexp.MustCompile("(" + regexp.QuoteMeta(dir) + "|" + regexp.QuoteMeta(strings.Replace(dir, homeDir, "%h", 1)) + `)(/|\s|"|'|$)`)
	units, _ := filepath.Glob(filepath.Join(userUnits(), "*.service"))
	for _, u := range units {
		if data, err := os.ReadFile(u); err == nil && names.Match(data) {
			return strings.TrimSuffix(filepath.Base(u), ".service")
		}
	}
	return ""
}

// dupTo makes the open file `to` the same as `from` (logsize.go). Dup3: arm64 has no dup2.
func dupTo(from, to int) error { return syscall.Dup3(from, to, 0) }

// ownPids: a sandbox with process numbers of its own ends with its first process, and all in it does too.
func ownPids() string {
	s, _ := os.Readlink("/proc/self/ns/pid")
	return s
}

const hasSimulators = false

// folderBorn is when it was made, unix ms, 0 if that can't be told: Go's Stat doesn't have it here.
func folderBorn(dir string) int64 {
	out, _ := exec.Command("stat", "-c", "%W", dir).Output()
	sec, _ := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	return max(sec, 0) * 1000
}

// ---- how busy it is (load.go) ----

// memoryGives: MemAvailable has it all already.
const memoryGives = false

// memoryNow never only warns: what it goes by is time really lost.
func memoryNow() (total, free int64, warned, pressed bool, err error) {
	total, free, pressed, err = memoryAt("/")
	return total, free, false, pressed, err
}

// processMemory: Pss, so that what several share counts once; with what's in the swap.
func processMemory(pid int) (sum int64) {
	for l := range strings.Lines(textOf(fmt.Sprintf("/proc/%d/smaps_rollup", pid))) {
		if w := strings.Fields(l); len(w) >= 2 && (w[0] == "Pss:" || w[0] == "SwapPss:") {
			n, _ := strconv.ParseInt(w[1], 10, 64)
			sum += n << 10
		}
	}
	return sum
}

// memoryAt: the computer's memory, or less if this process may only have so much: in a container, or by its service's limit.
func memoryAt(root string) (total, free int64, pressed bool, err error) {
	in := func(path string) string { return textOf(filepath.Join(root, path)) }
	for l := range strings.Lines(in("proc/meminfo")) {
		if w := strings.Fields(l); len(w) >= 2 {
			n, _ := strconv.ParseInt(w[1], 10, 64)
			switch w[0] {
			case "MemTotal:":
				total = n << 10
			case "MemAvailable:":
				free = n << 10
			}
		}
	}
	if total == 0 {
		return 0, 0, false, errors.New("the memory can't be told")
	}
	whole := total
	for l := range strings.Lines(in("proc/self/cgroup")) {
		w := strings.SplitN(strings.TrimSpace(l), ":", 3)
		if len(w) != 3 {
			continue
		}
		dir, most, now, files := "sys/fs/cgroup", "memory.max", "memory.current", "inactive_file "
		if slices.Contains(strings.Split(w[1], ","), "memory") {
			dir, most, now, files = "sys/fs/cgroup/memory", "memory.limit_in_bytes", "memory.usage_in_bytes", "total_inactive_file "
		} else if w[1] != "" {
			continue
		}
		for at := filepath.Clean("/" + w[2]); ; at = filepath.Dir(at) { // each one above may have a limit too
			limit, err := strconv.ParseInt(strings.TrimSpace(in(filepath.Join(dir, at, most))), 10, 64) // "max" for none
			if err == nil && limit > 0 && limit <= whole {
				used, _ := strconv.ParseInt(strings.TrimSpace(in(filepath.Join(dir, at, now))), 10, 64)
				for l := range strings.Lines(in(filepath.Join(dir, at, "memory.stat"))) {
					if n, ok := strings.CutPrefix(l, files); ok { // files kept in memory, given back when needed
						back, _ := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
						used -= back
					}
				}
				total, free = min(total, limit), max(min(free, limit-used), 0)
			}
			if at == "/" {
				break
			}
		}
	}
	for l := range strings.Lines(in("proc/pressure/memory")) { // the share of the time in which everything stood waiting for memory
		if w := strings.Fields(l); len(w) > 1 && w[0] == "full" {
			share, _ := strconv.ParseFloat(strings.TrimPrefix(w[1], "avg10="), 64)
			pressed = share > 10
		}
	}
	return total, free, pressed, nil
}

func loadNow() (float64, error) {
	w := strings.Fields(textOf("/proc/loadavg"))
	if len(w) == 0 {
		return 0, errors.New("the load can't be told")
	}
	return strconv.ParseFloat(w[0], 64)
}

// fileNumber knows a folder again wherever it's moved to. ext4 gives the number of one that's gone to the next one made, often at once: so the
// time it was made counts too, where the file system knows it. 0: it isn't there.
func fileNumber(dir string) uint64 {
	var st unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, dir, 0, unix.STATX_INO|unix.STATX_BTIME, &st) != nil {
		return 0
	}
	if st.Mask&unix.STATX_BTIME == 0 {
		return st.Ino
	}
	h := fnv.New64a()
	fmt.Fprint(h, st.Ino, st.Btime.Sec, st.Btime.Nsec)
	return h.Sum64()
}
