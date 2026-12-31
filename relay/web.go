package main

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/coder/websocket"
)

// The page of Lunokod in a browser, for other devices than the computer itself (docs/web-app.md): it's on an address of its own, WEB_ORIGIN, and a
// browser lets a page speak to another address only if that one agrees. So this one page may be a device, by /v1/phone, /v1/code and /v1/blobs. Without
// WEB_ORIGIN no page of anybody's may, as it always was. The apps aren't pages and say no Origin: nothing changes for them.

// webOrigin: "https://web.lunokod.app", or a page on this very computer for a trial; anything else is none: a star would let in everybody.
func webOrigin(s string) string {
	u, err := url.Parse(s)
	if s == "" || err == nil && !strings.ContainsAny(s, `*?[\`) && u.Host != "" && s == u.Scheme+"://"+u.Host && (u.Scheme == "https" || u.Scheme == "http" && u.Hostname() == "127.0.0.1") {
		return s
	}
	log.Printf("WEB_ORIGIN isn't the address of a page (https://name): browsers aren't let in")
	return ""
}

func (rl *relay) webMay() *websocket.AcceptOptions {
	if rl.web == "" {
		return nil
	}
	return &websocket.AcceptOptions{OriginPatterns: []string{rl.web}}
}

func (rl *relay) forWeb(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if rl.web != "" {
			w.Header().Add("Vary", "Origin")
			if r.Header.Get("Origin") == rl.web {
				w.Header().Set("Access-Control-Allow-Origin", rl.web)
			}
		}
		h(w, r)
	}
}

// webAsks: before a page brings or takes a file, its browser asks whether it may. The word for the file is still the computer's (blobs.go).
func webAsks(w http.ResponseWriter, r *http.Request) {
	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization")
	w.Header().Set("Access-Control-Max-Age", "7200")
	w.WriteHeader(http.StatusNoContent)
}
