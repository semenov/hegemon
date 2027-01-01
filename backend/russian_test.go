package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestRussianText(t *testing.T) {
	for _, k := range [][2]string{
		{"No such chat", "Такого чата нет"},
		{"Renamed to list, in ~/Dev/list", "Новое имя: list, папка ~/Dev/list"},
		{"Claude stopped the tasks: the disk is full", "Claude остановил задачи: the disk is full"},
		{"The tasks stopped: two tasks in a row failed", "Задачи остановились: две задачи подряд не получились"},
		{"Background command “build it” failed (exit code 2)", "Команда в фоне «build it» не удалась (код 2)"},
		{"Merged into main: 3 commits", "Влита в main, коммитов: 3"},
		{"Merged into main: 1 commit", "Влита в main, 1 коммит"},
		{"Switched to the default model", "Теперь модель по умолчанию"},
		{"Moved from Planning", "Перенесено из «Общий чат»"}, // said before Dec 25
		{"From " + planningName, "Из общего чата"},
		{"From HQ", "Из общего чата"}, // before Dec 29
		{"Task for shop: Fix it: now", "Задача для «shop»: Fix it: now"},
		{"something else entirely", "something else entirely"},
		{"Renamed to ", "Renamed to "},
		{"", ""},
	} {
		if got := russian(k[0]); got != k[1] {
			t.Errorf("%q: %q, want %q", k[0], got, k[1])
		}
	}
}

func TestRussianTitles(t *testing.T) {
	for _, k := range [][2]string{
		{"cat backend/tasks.go", "Чтение tasks.go"},
		{"cat a.go b.go c.go", "Чтение a.go и ещё 2"},
		{"cd ~/Dev/lunokod/backend; grep -rn 'one\\|two' *.go | head", "Поиск в backend"},
		{"grep -n \"func summaries\" api.go", "Поиск «func summaries» в api.go"},
		{"cd x; python3 - <<'E'\np='chat.go'; s=open(p).read()\nopen(p,'w').write(s)\nE\ngo test ./...", "Правка chat.go скриптом, запуск тестов"},
		{"git commit -qm 'Notes: one' && git push", "Коммит «Notes: one», отправка в git"},
		{"ssh -o BatchMode=yes root@10.0.0.1 'journalctl -u x -n 5'", "Чтение логов на 10.0.0.1"},
		{"sleep 100", "Ожидание 100 с"},
		{"python3 - <<'E'\nprint(1)\nE", "Запуск скрипта Python"},
		{"xcodebuild -destination 'platform=iOS Simulator,id=1' build", "Сборка приложения для симулятора"},
		{"python3 -c \"open(f,'w').write('')\"", "Правка файлов скриптом"},
		{"find . -name '*.go'", "Поиск файлов *.go"},
		{"./filmdb pk-discover", ""},
	} {
		if got := commandTitle(k[0]).ru; got != k[1] {
			t.Errorf("%q: %q, want %q", k[0], got, k[1])
		}
	}
}

// Every text the server gives the app is in russian.json, and every name for a command has Russian.
func TestRussianComplete(t *testing.T) {
	files, _ := os.ReadDir(".")
	fset := token.NewFileSet()
	missing := func(p token.Pos, s string) { t.Errorf("%s: no Russian for %q", fset.Position(p), s) }
	text := func(e ast.Expr) {
		s, words := skeleton(e), ""
		if words = strings.ReplaceAll(s, "*", ""); strings.TrimSpace(words) == "" {
			return // an error's own text
		}
		if filled := strings.ReplaceAll(s, "*", "Xx7"); russian(filled) == filled {
			missing(e.Pos(), s)
		}
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(fset, f.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		title := func(e ast.Expr) {
			if l, ok := e.(*ast.BasicLit); ok && f.Name() == "command_title.go" {
				if s, _ := strconv.Unquote(l.Value); s != "" && ruTitle(s) == s {
					missing(e.Pos(), s)
				}
			}
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				name := ""
				switch f := n.Fun.(type) {
				case *ast.Ident:
					name = f.Name
				case *ast.SelectorExpr:
					name = f.Sel.Name
				}
				switch {
				case name == "errBody" || name == "autoStop":
					text(n.Args[0])
				case name == "taskOver":
					text(n.Args[2])
				case name == "setStatus" && len(n.Args) == 2:
					text(n.Args[1])
				case name == "notifyStopped":
					text(n.Args[0])
				case name == "one" && len(n.Args) == 2:
					title(n.Args[1])
				case name == "with" && len(n.Args) == 4:
					title(n.Args[1])
					title(n.Args[3])
				}
			case *ast.CompositeLit:
				if id, ok := n.Type.(*ast.Ident); ok && (id.Name == "Item" || id.Name == "messageIn") {
					kind := ""
					for _, e := range n.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok && kv.Key.(*ast.Ident).Name == "Kind" {
							kind = skeleton(kv.Value)
						}
					}
					for _, e := range n.Elts {
						kv, ok := e.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						if k := kv.Key.(*ast.Ident).Name; k == "From" || k == "Error" || k == "Text" && (kind == "notice" || id.Name == "messageIn") {
							text(kv.Value)
						}
					}
				}
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "step" {
					for _, e := range n.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok && (kv.Key.(*ast.Ident).Name == "verb" || kv.Key.(*ast.Ident).Name == "in") {
							title(kv.Value)
						}
					}
				}
			}
			return true
		})
	}
}

var verbRe = regexp.MustCompile(`%[+#]?[a-z]`)

// skeleton is a text as the code puts it together, "*" for what isn't known here.
func skeleton(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.BasicLit:
		s, _ := strconv.Unquote(e.Value)
		return s
	case *ast.Ident:
		if e.Name == "computer" {
			return computer
		}
	case *ast.BinaryExpr:
		return strings.ReplaceAll(skeleton(e.X)+skeleton(e.Y), "**", "*")
	case *ast.CallExpr:
		if s, ok := e.Fun.(*ast.SelectorExpr); ok && (s.Sel.Name == "Sprintf" || s.Sel.Name == "Errorf") {
			return verbRe.ReplaceAllString(skeleton(e.Args[0]), "*")
		}
	}
	return "*"
}

func TestPushLanguage(t *testing.T) {
	n := pushNote{Title: "a: done", TitleRu: "a: готово", Body: "Claude's words"}
	if r := n.in("ru"); r.Title != "a: готово" || r.Body != "Claude's words" {
		t.Errorf("Russian: %+v", r)
	}
	if e := n.in(""); e.Title != "a: done" {
		t.Errorf("English: %+v", e)
	}
}

// ---- the other languages (languages.go) ----

func TestWords(t *testing.T) {
	de := newWords(map[string]string{"No such chat": "Diesen Chat gibt es nicht", "Merged into *: * commits": "{2} {2|Commit|Commits} in {1} gemergt", "*: * has finished": "{1}: {2} ist fertig",
		"The tasks stopped: *": "Aufgaben gestoppt: {1}", "two tasks in a row failed": "zwei Aufgaben nacheinander fehlgeschlagen", "Open {app}": "{app} öffnen", "▸ Edit *": "x", "Jan *, *": "{1}. Jan., {2}", "*. It resets *": "{1}. Neu ab {2}"})
	for _, k := range [][2]string{
		{"No such chat", "Diesen Chat gibt es nicht"},
		{"Merged into main: 3 commits", "3 Commits in main gemergt"},
		{"Merged into main: 1 commits", "1 Commit in main gemergt"},
		{"The tasks stopped: two tasks in a row failed", "Aufgaben gestoppt: zwei Aufgaben nacheinander fehlgeschlagen"},
		{"Used up. It resets Jan 2, 15:04", "Used up. Neu ab 2. Jan., 15:04"},
		{"Open " + appName, appName + " öffnen"},
		{"Edit a.go", "Edit a.go"}, // only a command's name, the apps' business
		{"something else", "something else"},
		{"", ""},
	} {
		if got := de.say("de", k[0]); got != k[1] {
			t.Errorf("%q: %q, want %q", k[0], got, k[1])
		}
	}
	for _, k := range [][3]string{{"fr", "0", "a"}, {"pt-BR", "1", "a"}, {"es", "0", "b"}, {"de", "shop", "b"}} {
		if got := fillWords(k[0], "{1|a|b}", []string{k[1]}); got != k[2] {
			t.Errorf("%v: %q", k, got)
		}
	}
	if got := sayIn("../x", "No such chat"); got != "No such chat" {
		t.Error(got)
	}
	// An agent's words are the same in both, and stay so.
	if got := ownIn("xx", "No such chat\nClaude's words", "Такого чата нет\nClaude's words"); got != "No such chat\nClaude's words" {
		t.Error(got)
	}
}

// What the server puts together in the code with its Russian beside it, instead of in russian.json, is in words/pieces.json, for the translators.
func TestPieces(t *testing.T) {
	var p struct{ Texts, Names []string }
	b, _ := wordFiles.ReadFile("words/pieces.json")
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	for en := range ruVerbs {
		if !slices.Contains(p.Names, wordPiece+en) {
			t.Errorf("not in words/pieces.json, names: %q", wordPiece+en)
		}
	}
	all := map[string]string{}
	if err := json.Unmarshal(russianJSON, &all); err != nil {
		t.Fatal(err)
	}
	for _, s := range p.Texts {
		all[s] = "~"
	}
	known := newWords(all)
	files, _ := os.ReadDir(".")
	fset := token.NewFileSet()
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") || f.Name() == "command_title.go" {
			continue
		}
		tree, err := parser.ParseFile(fset, f.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		check := func(en, ru ast.Expr) {
			s, r := skeleton(en), skeleton(ru)
			if !hasCyrillic(r) || !hasLatin(s) {
				return
			}
			if filled := strings.ReplaceAll(s, "*", "Xx7"); known.say("xx", filled) == filled {
				t.Errorf("%s: not in words/pieces.json: %q", fset.Position(en.Pos()), s)
			}
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "titled" && len(n.Elts) == 2 {
					check(n.Elts[0], n.Elts[1])
				}
			case *ast.AssignStmt: // n.Title, n.TitleRu = …
				if len(n.Lhs) >= 2 && len(n.Rhs) == len(n.Lhs) {
					if l, ok := n.Lhs[1].(*ast.SelectorExpr); ok && strings.HasSuffix(l.Sel.Name, "Ru") {
						check(n.Rhs[0], n.Rhs[1])
					}
				}
			}
			return true
		})
	}
}

func hasCyrillic(s string) bool { return regexp.MustCompile(`\p{Cyrillic}`).MatchString(s) }
func hasLatin(s string) bool    { return regexp.MustCompile(`[A-Za-z]{2}`).MatchString(s) }
