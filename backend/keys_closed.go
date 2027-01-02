package main

import (
	"errors"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

// What an agent must not get at: a tie to this computer. Whoever has one reads every chat and gives every agent work, from
// anywhere and for good, so a page or a package that talks an agent round must not come out of its session with one (the audit, Dec 25).
//
//   - The local socket gives a link only to our Mac app (askedByApp), and the mail folders never do.
//   - The key files are closed in the sandboxes: Codex's own (cxClosed), and ours for tasks that change nothing (guarded).
//   - `lunokod pair` says no in an agent's session. That one is only a sign on the door: Claude and OpenCode run as the user, with
//     no sandbox, and can write these files themselves. docs/devices.md, What agents can't get.

// keyFiles are the computer's keys, the links that work now, the list of devices and of whose they are, the keys of the app on this
// computer, which is a device too, and wherever copies of these are.
func keyFiles() []string {
	out := []string{identityPath(), pairingPath(), devicesPath(), membersPath(), webPath(), filepath.Join(stateDir, "keys"), backupsDir(), damagedDir()}
	aside, _ := filepath.Glob(filepath.Join(stateDir, "before-restore-*")) // backup.go; it's made with no agent at work
	out = append(out, aside...)
	out = append(out, appKeys())
	out = append(out, windowKeys()...)
	dir := filepath.Dir
	for i, p := range out { // the file itself may not be there yet
		out[i] = filepath.Join(realPath(dir(p)), filepath.Base(p))
	}
	return out
}

// appKeys is where the app on this computer has its keys: ios/Lunokod/Net/Keychain.swift, and the window for Linux, ThisComputer.kt in android/desktop.
func appKeys() string {
	return filepath.Join(placeNow(filepath.Join(stateHome(), "app.lunokod"), filepath.Join(stateHome(), "ai.semenov.hegemon")), "keys")
}

// windowKeys are those of the two windows the user compares on a Mac (docs/electron-app.md): the one on Electron keeps its key in the
// page's store, so all its folder is closed (electron/src/main.js); the one on Compose was tied in a folder of its own (tools/compose-mac.py).
// On Linux there's none yet: bubblewrap would want the folders to be there.
func windowKeys() []string {
	if runtime.GOOS != "darwin" {
		return nil
	}
	return []string{filepath.Join(stateHome(), "app.lunokod.electron"), filepath.Join(homeDir, ".lunokod", "linux-look", "keys")}
}

// pairLocal gives the app on this very computer a link, so that it ties itself without a code.
func pairLocal(conn net.Conn) (a localReply) {
	if isOwn(stateDir) || os.Getenv("LUNOKOD_CHECK_PEER") != "" { // a scratch server's keys are nobody's
		if err := askedByApp(conn); err != nil {
			log.Printf("local socket: no link given: %v", err)
			a.Error = "Only the Lunokod app gets a link here. A code for a device: Settings, Devices in the app, or `lunokod pair` in a terminal"
			return a
		}
	}
	serving.RLock() // update.go
	defer serving.RUnlock()
	p, err := newPairing(false)
	if a.Out = p.Link; err != nil {
		a.Error = err.Error()
	}
	return a
}

// pairAllowed: not in an agent's session, but for a scratch server's. state is the server's folder.
func pairAllowed(state string) error {
	if os.Getenv("LUNOKOD_CHAT") == "" || !isOwn(state) {
		return nil
	}
	return errors.New("not from an agent's session: whoever has the code gets into this " + computer + ". The user can get one in the app, Settings, Devices, Add a device, or by `lunokod pair` in a terminal of their own")
}

// ownFolder makes a folder for this user alone, or takes the one that's there if it's such: in a /tmp shared with others anybody could
// have put one, or a link, under the name.
func ownFolder(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil && !os.IsExist(err) {
		return err
	}
	return ownFolderThere(dir)
}

// ownFolderThere is that for one that isn't to be made.
func ownFolderThere(dir string) error {
	st, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); !ok || !st.IsDir() || int(sys.Uid) != os.Getuid() {
		return errors.New(dir + " isn't a folder of this user's")
	}
	if st.Mode().Perm()&0o077 != 0 {
		return os.Chmod(dir, 0o700)
	}
	return nil
}
