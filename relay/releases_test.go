package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
)

func TestReleases(t *testing.T) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		rl.routes().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for path, want := range map[string]string{
		"/dl/latest/release.txt":              releasesAt + "/latest/download/release.txt",
		"/dl/0.1.0/hegemon-linux-amd64.gz":    releasesAt + "/download/v0.1.0/hegemon-linux-amd64.gz",
		"/dl/v0.1.0/release.txt":              "",
		"/dl/0.1.0/..%2f..%2f..%2fevil":       "",
		"/dl/0.1.0%2f..%2f..%2fx/release.txt": "",
		"/dl/latest/.hidden":                  "",
	} {
		w := get(path)
		if got := w.Header().Get("Location"); got != want || want != "" && w.Code != http.StatusFound || want == "" && w.Code != 404 {
			t.Errorf("%s: %d %q, want %q", path, w.Code, got, want)
		}
	}
	w := get("/install")
	if !strings.HasPrefix(w.Body.String(), "#!/bin/sh\n") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Errorf("the script: %v", w.Header())
	}
	cmd := exec.Command("sh", "-n")
	cmd.Stdin = w.Body
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("sh -n: %v %s", err, out)
	}
}

// The window for Linux: its own numbers, and nothing of it before it's out.
func TestLinuxWindow(t *testing.T) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	was := appsOut
	defer func() { appsOut = was }()
	for out, all := range map[string]map[string]string{
		"": {"latest/linux.txt": "", "latest/linux.txt.sig": ""},
		"0.2.0": {
			"latest/linux.txt":                  "/download/linux-v0.2.0/linux.txt",
			"latest/linux.txt.sig":              "/download/linux-v0.2.0/linux.txt.sig",
			"0.1.0/lunokod-linux-x64.tar.gz":    "/download/linux-v0.1.0/lunokod-linux-x64.tar.gz",
			"latest/hegemon-linux-amd64.gz":     "/latest/download/hegemon-linux-amd64.gz",
			"latest/lunokod-linux-arm64.tar.gz": "/download/linux-v0.2.0/lunokod-linux-arm64.tar.gz",
		},
	} {
		appsOut = map[string]string{"linux": out}
		for path, want := range all {
			w := httptest.NewRecorder()
			rl.routes().ServeHTTP(w, httptest.NewRequest("GET", "/dl/"+path, nil))
			if want != "" {
				want = releasesAt + want
			}
			if got := w.Header().Get("Location"); got != want || want == "" && w.Code != 404 {
				t.Errorf("%q out, %s: %d %q, want %q", out, path, w.Code, got, want)
			}
		}
	}
}

// The Mac app: nothing of it before it's out, then its own numbers.
func TestMacApp(t *testing.T) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	was := appsOut
	defer func() { appsOut = was }()
	for out, want := range map[string]string{"": "", "0.2.0": releasesAt + "/download/mac-v0.2.0/" + macApp} {
		appsOut = map[string]string{"mac": out}
		w := httptest.NewRecorder()
		rl.routes().ServeHTTP(w, httptest.NewRequest("GET", "/dl/latest/"+macApp, nil))
		if got := w.Header().Get("Location"); got != want || want == "" && w.Code != 404 {
			t.Errorf("%q out: %d %q, want %q", out, w.Code, got, want)
		}
	}
}

func TestAndroid(t *testing.T) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) (int, string, string) {
		w := httptest.NewRecorder()
		rl.routes().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Header().Get("Location"), w.Body.String()
	}
	was := appsOut
	defer func() { appsOut = was }()
	appsOut = map[string]string{}
	for _, path := range []string{"/android", "/.well-known/assetlinks.json", "/dl/latest/" + androidApp, "/dl/latest/" + androidSum} {
		if code, _, _ := get(path); code != 404 {
			t.Errorf("not out yet, %s: %d", path, code)
		}
	}
	for _, path := range []string{"/", "/pair"} {
		if _, _, body := get(path); strings.Contains(strings.ToLower(body), "android") {
			t.Errorf("not out yet, and %s speaks of it", path)
		}
	}
	appsOut = map[string]string{"android": "0.2.0"}
	for path, want := range map[string]string{
		"/dl/latest/" + androidSum: releasesAt + "/download/android-v0.2.0/" + androidSum,
		"/dl/0.1.0/" + androidApp:  releasesAt + "/download/android-v0.1.0/" + androidApp,
		"/dl/latest/release.txt":   releasesAt + "/latest/download/release.txt",
	} {
		if _, got, _ := get(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	for path, want := range map[string]string{"/": `href="/android?lang=en"`, "/pair": `href="/android"`, "/android": "/dl/0.2.0/" + androidApp, "/.well-known/assetlinks.json": androidPrint} {
		if code, _, body := get(path); code != 200 || !strings.Contains(body, want) || strings.Contains(body, "android-->") || strings.Contains(body, "{version}") {
			t.Errorf("%s: %d, has no %q or isn't whole", path, code, want)
		}
	}
}
