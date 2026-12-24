package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The server builds for Linux too, its tests with it. To run them there: docs/testing.md, Linux.
func TestLinuxBuilds(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go here")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("go", "vet", ".")
			cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch, "CGO_ENABLED=0")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

// What only macOS has stays in platform_darwin.go, and the word "Mac" in texts is the const computer.
func TestPlatformKept(t *testing.T) {
	macs := regexp.MustCompile(`\bMacs?\b|launchctl|plutil|scutil|caffeinate|sandbox-exec|osascript|^sips$|/usr/bin/trash|/opt/homebrew|\bLibrary\b|LaunchAgents|/private/|\.plist`)
	// These name programs and folders in commands an agent runs, wherever they come from.
	names := map[string]bool{"command_title.go": true, "command_title_ru.go": true, "gate.go": true}
	files, _ := os.ReadDir(".")
	fset := token.NewFileSet()
	for _, f := range files {
		n := f.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || strings.HasSuffix(n, "_darwin.go") || names[n] {
			continue
		}
		tree, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				s, _ := strconv.Unquote(l.Value)
				if found := macs.FindString(s); found != "" {
					t.Errorf("%s: %q is macOS's: platform.go says where it goes", fset.Position(l.Pos()), found)
				}
			}
			return true
		})
	}
}

// A text that names the Mac is in russian.json for any other computer as well.
func TestRussianComputer(t *testing.T) {
	mac := regexp.MustCompile(`\bMac\b`)
	exact, ps := ruTable()
	keys := map[string]bool{}
	for k := range exact {
		keys[k] = true
	}
	for _, p := range ps {
		keys[strings.Join(p.en, "*")] = true
	}
	for k := range keys {
		if other := mac.ReplaceAllString(k, "computer"); !keys[other] {
			t.Errorf("no Russian for %q", other)
		}
	}
}
