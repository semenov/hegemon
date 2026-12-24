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
