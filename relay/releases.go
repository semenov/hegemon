package main

import (
	_ "embed"
	"net/http"
	"os"
	"regexp"
	"strings"
)

// The one command that installs Lunokod (docs/release.md): the script is here, a few KB; the programs are where they were released
// (GitHub), and this only says where, so they don't go through the relay and can be moved without anybody's computer noticing.

//go:embed install.sh
var installScript []byte

const releasesAt = "https://github.com/semenov/lunokod/releases"

// The window for Linux (docs/linux-app.md, The package): lunokod-linux-x64.tar.gz, -arm64, and their signed list.
const (
	linuxPackage = "lunokod-linux-"
	linuxList    = "linux.txt"
)

// The app for the Mac (tools/mac-release.py).
const macApp, macSum = "lunokod-mac.zip", "mac.txt"

var (
	releaseVersion = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}$`)
	releaseName    = regexp.MustCompile(`^[a-z0-9][a-zA-Z0-9.-]{0,60}$`)
)

func serveInstall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "max-age=300")
	w.Write(installScript)
}

func serveRelease(w http.ResponseWriter, r *http.Request) {
	at := strings.TrimSuffix(os.Getenv("RELEASES_URL"), "/") // for a trial
	if at == "" {
		at = releasesAt
	}
	version, file := r.PathValue("version"), r.PathValue("file")
	// The apps for Android, Linux and the Mac have releases of their own, and "latest" at GitHub is always the server's (tools/android-release.py, linux-release.py, mac-release.py)
	tag, app := "v", ""
	switch {
	case file == androidApp || file == androidSum:
		app = "android"
	case file == linuxList || file == linuxList+".sig" || strings.HasPrefix(file, linuxPackage) && strings.HasSuffix(file, ".tar.gz"): // the server's is lunokod-linux-amd64.gz
		app = "linux"
	case file == macApp || file == macSum:
		app = "mac"
	}
	if app != "" {
		tag = app + "-v"
		if version == "latest" {
			version = appsOut[app] // "" isn't a version: not found
		}
	}
	switch {
	case !releaseName.MatchString(file):
		http.NotFound(w, r)
		return
	case version == "latest":
		at += "/latest/download/" + file
	case releaseVersion.MatchString(version):
		at += "/download/" + tag + version + "/" + file
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "max-age=300")
	http.Redirect(w, r, at, http.StatusFound)
}
