package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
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
		{"cd ~/Dev/hegemon/backend; grep -rn 'one\\|two' *.go | head", "Поиск в backend"},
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
