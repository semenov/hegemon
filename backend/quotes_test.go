package main

import "testing"

func TestAfterQuotes(t *testing.T) {
	for in, want := range map[string]string{
		"> a\n>\n> b\n\n> `x.go:1`\n\nWhy?\n> c": "Why?\n> c",
		"Why?":                                   "Why?",
		"> only a":                               "> only a",
		"> a\n\n":                                "> a\n\n",
	} {
		if got := afterQuotes(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
}
