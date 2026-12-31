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

const releasesAt = "https://github.com/semenov/hegemon/releases"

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
	// Android's app has releases of its own, and "latest" at GitHub is always the server's (tools/android-release.py)
	tag := "v"
	if file == androidApp || file == androidSum {
		tag = "android-v"
		if version == "latest" {
			version = appsOut["android"] // "" isn't a version: not found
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
