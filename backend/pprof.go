//go:build pprof

// Profiles of a server built with -tags pprof, on the address in TOWER_PPROF (docs/speed.md). Never in what is installed.

package main

import (
	"net/http"
	_ "net/http/pprof"
	"os"
)

func init() {
	if a := os.Getenv("TOWER_PPROF"); a != "" {
		go http.ListenAndServe(a, nil)
	}
}
