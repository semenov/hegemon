package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"path"
	"strings"
)

// The page's files (docs/web-app.md) are in the program as they are, there's nothing to build: web/index.html is "/", the rest by their names.
// The words are those of the apps, a file for each language put together here.

//go:embed web
var webFS embed.FS

//go:embed words/app-*.json
var pageWords embed.FS

type webAsset struct {
	kind, tag string
	body      []byte
}

var webKinds = map[string]string{".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8",
	".svg": "image/svg+xml", ".woff2": "font/woff2", ".json": "application/json"}

// webAssets: by the path, and a mark of them all.
func webAssets() (map[string]webAsset, string) {
	out, all := map[string]webAsset{}, sha256.New()
	add := func(at string, body []byte) {
		sum := sha256.Sum256(body)
		out[at] = webAsset{webKinds[path.Ext(at)], `"` + hex.EncodeToString(sum[:12]) + `"`, body}
		all.Write([]byte(at))
		all.Write(sum[:])
	}
	fs.WalkDir(webFS, "web", func(p string, e fs.DirEntry, err error) error { // in the order of the names
		if err == nil && !e.IsDir() && webKinds[path.Ext(p)] != "" {
			body, _ := webFS.ReadFile(p)
			at := strings.TrimPrefix(p, "web")
			if at == "/index.html" {
				at = "/"
			}
			add(at, body)
		}
		return nil
	})
	add("/words/ru.json", mustJSON(map[string]json.RawMessage{"server": russianJSON}))
	files, _ := pageWords.ReadDir("words")
	for _, f := range files {
		lang := strings.TrimSuffix(strings.TrimPrefix(f.Name(), "app-"), ".json")
		app, _ := pageWords.ReadFile("words/" + f.Name())
		server, err := wordFiles.ReadFile("words/server-" + lang + ".json")
		if err != nil {
			server = []byte("{}")
		}
		add("/words/"+lang+".json", mustJSON(map[string]json.RawMessage{"app": app, "server": server}))
	}
	return out, hex.EncodeToString(all.Sum(nil)[:8])
}
