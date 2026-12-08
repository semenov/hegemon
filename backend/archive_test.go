package main

import "testing"

// Only a project's or an idea's own folder may go to the Trash.
func TestTrashable(t *testing.T) {
	conf()
	old := cfg
	defer func() { cfg = old }()
	cfg.ProjectsDir, cfg.SketchesDir = "/Users/x/Dev", "/Users/x/Sketches"
	for dir, ok := range map[string]bool{
		"/Users/x/Dev/hegemon":           true,
		"/Users/x/Sketches/quick-walrus": true,
		"/Users/x/Dev/hegemon/ios":       false, // deeper
		"/Users/x/Dev":                   false, // the projects folder itself
		"/Users/x/Dev/":                  false,
		"/Users/x/Sketches":              false,
		"/Users/x":                       false,
		"/Users/x/Dev/../Documents":      false,
		"/tmp/x":                         false,
	} {
		if got := trashable(dir) == nil; got != ok {
			t.Errorf("trashable(%q) = %v, want %v", dir, got, ok)
		}
	}
}
