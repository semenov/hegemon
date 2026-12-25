package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// placesHome is a home of our own with the projects' folder and some others beside it.
func placesHome(t *testing.T) string {
	t.Helper()
	focusSetup(t)
	home := realPath(t.TempDir())
	oldHome := homeDir
	homeDir = home
	cfg.ProjectsDir, cfg.SketchesDir = filepath.Join(home, "Dev"), filepath.Join(home, "Sketches")
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Cleanup(func() { homeDir = oldHome })
	for _, d := range []string{"Dev/shop", "work/client/api", "other/api", "Мои сайты/Мой блог", "Documents/thesis"} {
		os.MkdirAll(filepath.Join(home, d), 0o755)
		os.WriteFile(filepath.Join(home, d, "README.md"), []byte("x"), 0o644)
	}
	return home
}

func projectNames() (out []string) {
	for _, p := range listProjects() {
		out = append(out, p.Name)
	}
	slices.Sort(out)
	return out
}

func mustAdd(t *testing.T, path string) connected {
	t.Helper()
	c, err := addPlace(path, "", time.Second)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return c
}

func jsonOf(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func TestPlaces(t *testing.T) {
	home := placesHome(t)
	if c := mustAdd(t, "~/work/client/api"); c.Name != "api" || c.Path != "~/work/client/api" || c.Already {
		t.Fatalf("%+v", c)
	}
	if c := mustAdd(t, home+"/work/client/api/"); c.Name != "api" || !c.Already {
		t.Fatalf("twice: %+v", c)
	}
	if c := mustAdd(t, "~/other/api"); c.Name != "other-api" {
		t.Fatalf("the same name: %+v", c)
	}
	if c := mustAdd(t, "~/Мои сайты/Мой блог"); c.Name != "Мой блог" {
		t.Fatalf("%+v", c)
	}
	if c := mustAdd(t, "~/Dev/shop"); c.Name != "shop" || !c.Already {
		t.Fatalf("in the projects' folder: %+v", c)
	}
	os.Symlink(home+"/other/api", home+"/link")
	if c := mustAdd(t, "~/link"); c.Name != "other-api" || !c.Already {
		t.Fatalf("a link: %+v", c)
	}
	if c := mustAdd(t, "~/work"); c.Name != "work" {
		t.Fatalf("%+v", c)
	}
	os.MkdirAll(home+"/work/client/api/web", 0o755)
	if c := mustAdd(t, "~/work/client/api/web"); c.Inside == "" {
		t.Fatalf("inside another: %+v", c)
	}
	bads := []string{"~", "/", filepath.Dir(home), "~/Dev", "~/nothing", "work", stateDir, "~/Dev/shop/README.md"}
	if foldersGuarded { // elsewhere it's a folder like any other
		bads = append(bads, "~/Documents")
	}
	for _, bad := range bads {
		if c, err := addPlace(bad, "", time.Second); err == nil {
			t.Errorf("%s became %+v", bad, c)
		}
	}
	want := []string{"api", "other-api", "shop", "web", "work", "Мой блог"}
	if got := projectNames(); !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
	placesMu.Lock()
	places = nil // read back
	placesMu.Unlock()
	if got := projectNames(); !slices.Equal(got, want) {
		t.Fatalf("saved: %q", got)
	}
	// A folder made later in the projects' folder, by a name that's taken: both are there, the chat stays with the first.
	os.MkdirAll(home+"/Dev/api", 0o755)
	if got := projectNames(); !slices.Contains(got, "Dev-api") || dirOf("api") != home+"/work/client/api" || isConnected("Dev-api") {
		t.Fatalf("%q", got)
	}
	if n, err := projectNamed("API"); n != "api" || err != nil {
		t.Fatal(n, err)
	}
	if !strings.Contains(projectsText(), "- other-api (~/other/api)") {
		t.Fatal(projectsText())
	}
}

// All that goes by a project's name works with one from elsewhere, and its folder is never touched.
func TestPlaceOfAProject(t *testing.T) {
	home := placesHome(t)
	dir := home + "/Мои сайты/Мой блог"
	mustAdd(t, dir)
	if s, b := pinProject("Мой блог", jsonOf(map[string]bool{"pinned": true})); s != 200 {
		t.Fatal(b)
	}
	c := addChat("31111111-2222-4333-8444-555555555556", "Мой блог")
	if c.projectDir() != dir || dirOf("Мой блог") != dir {
		t.Fatal(c.projectDir())
	}
	if s, b := renameProject("Мой блог", jsonOf(map[string]string{"name": "Блог"})); s != 200 {
		t.Fatal(b)
	}
	if c.meta.Project != "Блог" || c.projectDir() != dir || !isDir(dir) || !getFolder("Блог").Pinned {
		t.Fatal("renamed:", c.meta.Project, c.projectDir())
	}
	if s, _ := renameProject("Блог", jsonOf(map[string]string{"name": "shop"})); s != 409 {
		t.Fatal("a taken name:", s)
	}
	if _, b := projectFolder("Блог"); !b.(folderInfo).Connected || b.(folderInfo).Deletable || !b.(folderInfo).Exists {
		t.Fatalf("%+v", b)
	}
	// Moved by the user: gone, then found where it is now.
	os.Rename(dir, home+"/blog")
	for _, p := range listProjects() {
		if p.Name == "Блог" && p.Folder != lookGone {
			t.Fatalf("%+v", p)
		}
	}
	if s, b := createChat(jsonOf(map[string]any{"project": "Блог", "text": "hi", "create": true})); s != 409 || isDir(dir) {
		t.Fatal("made anew:", s, b)
	}
	if s, b := placeProject("Блог", jsonOf(map[string]string{"path": "~/blog"})); s != 200 {
		t.Fatal(b)
	}
	if c.projectDir() != home+"/blog" || c.meta.MovedFrom != dir {
		t.Fatal(c.projectDir(), c.meta.MovedFrom)
	}
	// Moved again under its own name: hegemon add knows it.
	os.Mkdir(home+"/new", 0o755)
	os.Rename(home+"/blog", home+"/new/blog")
	if got := mustAdd(t, home+"/new/blog"); got.Name != "Блог" || got.Moved != "~/blog" {
		t.Fatalf("%+v", got)
	}
	if s, b := deleteProject("Блог"); s != 200 {
		t.Fatal(b)
	}
	if !isFile(home+"/new/blog/README.md") || chatOf("Блог") != nil || slices.Contains(projectNames(), "Блог") {
		t.Fatal("it's to be forgotten, and the folder to stay")
	}
}

// Copies: of two folders with one name apart, by a name without spaces, following a moved project, gone with a forgotten one.
func TestCopiesOfPlaces(t *testing.T) {
	home := placesHome(t)
	dirs := []string{home + "/work/client/api", home + "/other/api", home + "/Мои сайты/Мой блог"}
	seen := map[string]bool{}
	for _, d := range dirs {
		for _, a := range [][]string{{"init", "-b", "main"}, {"add", "."}, {"-c", "user.name=x", "-c", "user.email=x@x", "commit", "-m", "x"}} {
			if _, err := git(d, a...); err != nil {
				t.Fatal(err)
			}
		}
		mustAdd(t, d)
		w, err := openCopy(d, 1, "t-1", "")
		if err != nil {
			t.Fatal(d, err)
		}
		if seen[w.Dir] || !nameRe.MatchString(filepath.Base(w.Dir)) || !isFile(w.Dir+"/README.md") {
			t.Fatal(w.Dir)
		}
		seen[w.Dir] = true
		if got := outOfCopy(w.Dir); realPath(got) != d {
			t.Fatal("out of the copy:", got)
		}
	}
	now := home + "/api"
	os.Rename(dirs[0], now)
	if _, err := putPlace("api", now, time.Second); err != nil {
		t.Fatal(err)
	}
	if got := copiesOf(now); !slices.Equal(got, []int{1}) {
		t.Fatal("the copies didn't follow:", got)
	}
}

// A folder macOS guards hangs until its question is answered: the list doesn't wait for it, and whoever connects it is told.
func TestGuardedPlace(t *testing.T) {
	placesHome(t)
	old := guardedFolders
	guardedFolders = []string{"~/Documents"}
	answered := make(chan struct{})
	lookInside = func(dir string) looked { <-answered; return lookInto(dir) }
	defer func() { guardedFolders, lookInside = old, lookInto }()

	_, b := listFolders("~", false)
	for _, f := range b.(folderList).Folders {
		if f.Guarded != (f.Name == "Documents") {
			t.Fatalf("%+v", f)
		}
	}
	if _, b := listFolders("~/Documents", false); !b.(folderList).Guarded || b.(folderList).Asking {
		t.Fatalf("opened without a word: %+v", b)
	}
	start := time.Now()
	if _, err := addPlace("~/Documents/thesis", "", 50*time.Millisecond); !errors.Is(err, errAsking) || time.Since(start) > time.Second {
		t.Fatal(err, time.Since(start))
	}
	if len(allPlaces()) != 0 {
		t.Fatal("connected before it was allowed")
	}
	close(answered)
	if c, err := addPlace("~/Documents/thesis", "", time.Second); err != nil || c.Name != "thesis" {
		t.Fatal(c, err)
	}
	if _, b := listFolders("~/Documents", true); len(b.(folderList).Folders) != 1 || b.(folderList).Folders[0].Project != "thesis" {
		t.Fatalf("%+v", b)
	}
	c := addChat("31111111-2222-4333-8444-555555555555", "thesis")
	if foldersPrompt != "" && !strings.Contains(c.foldersWords(), "~/Documents/thesis: that folder is open to you") {
		t.Fatal(c.foldersWords())
	}
}

func TestFoundFolders(t *testing.T) {
	home := placesHome(t)
	os.MkdirAll(home+"/work/client/api/.git", 0o755)
	os.MkdirAll(home+"/work/client/api/src", 0o755)
	projects := map[string]any{}
	for _, d := range []string{home, "/", "/tmp", home + "/work/client/api/src", home + "/gone", home + "/Dev/shop", home + "/.hegemon/copies/x", home + "/Documents/thesis", home + "/Library/x"} {
		projects[d] = map[string]any{}
	}
	os.WriteFile(home+"/.claude.json", jsonOf(map[string]any{"projects": projects}), 0o600)
	os.MkdirAll(home+"/.codex/sessions/2026/12/24", 0o755)
	os.WriteFile(home+"/.codex/config.toml", []byte("[projects.\""+home+"/other/api\"]\ntrust_level = \"trusted\"\n"), 0o600)
	os.WriteFile(home+"/.codex/sessions/2026/12/24/rollout-1.jsonl", []byte(`{"type":"session_meta","payload":{"cwd":"`+home+`/work/client/api"}}`+"\n"), 0o600)
	got := map[string][]string{}
	for _, f := range foundFolders() {
		got[f.Path] = f.Agents
		if f.Guarded != (f.Path == "~/Documents/thesis" && len(guardedFolders) > 0) {
			t.Errorf("%+v", f)
		}
	}
	if len(got) != 3 || !slices.Equal(got["~/work/client/api"], []string{"claude", "codex"}) || !slices.Equal(got["~/other/api"], []string{"codex"}) || got["~/Documents/thesis"] == nil {
		t.Fatalf("%v", got)
	}
	if mustAdd(t, "~/other/api"); len(foundFolders()) != 2 {
		t.Fatal("a project is offered again")
	}
}

// What the app needs to say of a folder before it's connected: whose folder it's in, what's in it, the one for new projects.
func TestFoldersAround(t *testing.T) {
	placesHome(t)
	mustAdd(t, "~/work/client/api")
	list := func(path string) folderList {
		code, v := listFolders(path, false)
		if code != 200 {
			t.Fatal(path, code, v)
		}
		return v.(folderList)
	}
	if l := list("~/work"); !slices.Equal(l.Holds, []string{"api"}) || l.Inside != "" || l.Project != "" {
		t.Fatalf("%+v", l)
	}
	if l := list("~/work/client/api"); l.Project != "api" || l.Inside != "" {
		t.Fatalf("%+v", l)
	}
	os.Mkdir(expandHome("~/work/client/api/docs"), 0o755)
	if l := list("~/work/client/api/docs"); l.Inside != "api" || len(l.Holds) > 0 {
		t.Fatalf("%+v", l)
	}
	for _, f := range list("~").Folders {
		if f.Root != (f.Name == "Dev") {
			t.Fatalf("%+v", f)
		}
	}
}
