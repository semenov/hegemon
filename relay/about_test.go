package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestAbout(t *testing.T) {
	get := func(url string) (int, map[string]any) {
		r, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var m map[string]any
		json.NewDecoder(r.Body).Decode(&m)
		return r.StatusCode, m
	}
	srv, _ := newTestRelay(t)
	status, a := get(srv.URL + "/v1/about")
	can, _ := a["can"].([]any)
	if status != 200 || a["api"] != 1.0 || a["frame"] != float64(maxFrame) || !slices.Contains(can, any("files")) || slices.Contains(can, any("apple_push")) || slices.Contains(can, any("mail")) {
		t.Fatalf("%d %v", status, a)
	}
	withKey, _ := serveRelay(t, &apple{})
	relayOf(withKey).accounts.send = func(_, _, _, _ string) error { return nil }
	_, a = get(withKey.URL + "/v1/about")
	if can, _ = a["can"].([]any); !slices.Contains(can, any("apple_push")) || !slices.Contains(can, any("mail")) {
		t.Fatalf("with keys: %v", a)
	}
	if status, e := get(srv.URL + "/v1/code/999"); status != 404 || e["code"] != "not_found" || e["error"] != "no such code" {
		t.Fatalf("an error: %d %v", status, e)
	}
}
