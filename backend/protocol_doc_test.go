package main

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// docs/protocol.md is what another app is written from. What's on the wire has to be named there: whoever adds a path, an event or a field
// is stopped here until it is, or is said there to be the server's own. After a change of the document or the relay alone: -count=1, Go's cache
// of tests doesn't look outside backend/.
func TestProtocolDoc(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	doc := read("../docs/protocol.md")
	// The text under a heading, up to the next one.
	part := func(heading string) string {
		_, s, ok := strings.Cut(doc, "\n"+heading+"\n")
		if !ok {
			t.Fatalf("no %q in docs/protocol.md", heading)
		}
		if i := strings.Index(s, "\n#"); i >= 0 {
			s = s[:i]
		}
		return s
	}
	has := func(text, word string) bool { // `word`, `word?`, or inside an example: {word, …}, "word":
		return regexp.MustCompile("[`{\", \\[]" + regexp.QuoteMeta(word) + "[`?\"},: \\]]").MatchString(text)
	}
	named := func(what string, words []string, text string) {
		t.Helper()
		if len(words) == 0 {
			t.Errorf("%s: none found in the code, the test looks for them in the wrong way", what)
		}
		for _, w := range words {
			if !has(text, w) {
				t.Errorf("%s: %q isn't in docs/protocol.md", what, w)
			}
		}
	}
	found := func(src, re string) (out []string) {
		for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(src, -1) {
			if !slices.Contains(out, m[1]) {
				out = append(out, m[1])
			}
		}
		return
	}

	// The paths, from callAPI. Those with a word where others have an id are written out.
	api := read("api.go")
	_, api, _ = strings.Cut(api, "func callAPI(")
	api, _, _ = strings.Cut(api, "\n}\n")
	words := map[string][]string{"GET agents :id": {"GET /api/agents/setup"}, "POST account :id": {"POST /api/account/erase"}, "GET inbox :id": {"GET /api/inbox/entry"}, "POST inbox :id": {"POST /api/inbox/read"}, "POST secrets :id": {"POST /api/secrets/given"}}
	for _, s := range found(api, `case "([a-z]+)":`) {
		words["GET tasks :id"] = append(words["GET tasks :id"], "GET /api/tasks/"+s)
	}
	routes := found(api, `"((?:GET|POST|PATCH|PUT|DELETE) [a-z :]+)"`)
	if len(routes) < 80 {
		t.Errorf("only %d paths found in callAPI", len(routes))
	}
	for _, r := range routes {
		want := words[r]
		if want == nil {
			method, path, _ := strings.Cut(r, " ")
			want = []string{method + " /api/" + strings.ReplaceAll(path, " ", "/")}
		}
		for _, w := range want {
			if !regexp.MustCompile("`" + regexp.QuoteMeta(w) + "[`?]").MatchString(doc) {
				t.Errorf("the path %s isn't in docs/protocol.md", w)
			}
		}
	}
	for _, r := range found(read("../relay/main.go"), `HandleFunc\("([^"]+)"`) {
		_, path, _ := strings.Cut(r, " ")
		if !strings.Contains(doc, path) {
			t.Errorf("the relay's %s isn't in docs/protocol.md", r)
		}
	}

	// What the server sends by itself.
	list := listNow()
	keys := []string{"chats", "tasks", "topics"}
	for k := range list.rest {
		keys = append(keys, k)
	}
	named("the list", keys, part("## The list: `SUB /chats` `{\"changes\":true}`"))
	all, kinds := "", []string{}
	files, _ := os.ReadDir(".")
	for _, f := range files {
		if n := f.Name(); strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
			src := read(n)
			all += src
			kinds = append(kinds, found(src, `Item\{[^}\n]*?\bKind: "([a-z]+)"`)...)
		}
	}
	ops := slices.DeleteFunc(found(all, `Event\{[^}\n]*?\bOp: "([a-z+]+)"`), func(s string) bool { return s == "list" }) // our own sign
	named("events", ops, part("## A chat: `SUB /chats/<id>` `{\"after\":0,\"changes\":true}`"))
	named("messages", found(all, `"t": "([a-z+]+)"`), doc)
	named("kinds of items", kinds, part("## Item"))
	named("kinds of a task's events", found(read("tasks.go"), `\bev[A-Z][a-z]+ += "([a-z]+)"`), part("## Task"))

	// The codes of errors, and the names of what each side can.
	named("codes", found(read("refusals.go"), `why[A-Z][A-Za-z]+ += "([a-z_]+)"`), doc)
	named("the relay's codes", found(read("../relay/about.go"), `return "([a-z_]+)"`), part("## The relay"))
	versions := part("# Versions")
	named("what the server can", serverCan, versions)
	_, can, _ := strings.Cut(read("../ios/Lunokod/Model/Versions.swift"), "static let can = [")
	can, _, _ = strings.Cut(can, "]")
	named("what our app can", found(can, `"([a-z_]+)"`), versions)

	// The fields of the main types.
	for _, x := range []struct {
		of any
		in string
	}{
		{wireItem{}, "## Item"}, {wireEvent{}, "## A chat: `SUB /chats/<id>` `{\"after\":0,\"changes\":true}`"}, {ChatState{}, "## Chat's state"},
		{wireRow{}, "## Chat"}, {wireQuestion{}, "## Chat"}, {wireTask{}, "## Task"}, {TaskEvent{}, "## Task"}, {wireAuto{}, "## Queue"},
		{Entry{}, "## Inbox entry"}, {Comment{}, "## Inbox entry"}, {Author{}, "## Whose words"}, {versionInfo{}, "## The computer, devices, account"},
	} {
		named(reflect.TypeOf(x.of).Name(), wireFields(reflect.TypeOf(x.of)), part(x.in))
	}
}

// TestAppKnowsKinds: an item of a kind that isn't in the app's list gets "This message isn't supported by this version of the app". A new kind goes
// into `Item.isUnknown` with its case in `ItemRow`, and has a `text` for the apps from before it (docs/protocol.md, Item).
func TestAppKnowsKinds(t *testing.T) {
	b, err := os.ReadFile("../ios/Lunokod/Model/RowByRow.swift")
	if err != nil {
		t.Fatal(err)
	}
	_, s, _ := strings.Cut(string(b), "var isUnknown: Bool")
	list, _, ok := strings.Cut(s, ": false")
	if !ok {
		t.Fatal("no list of kinds in Item.isUnknown")
	}
	files, _ := os.ReadDir(".")
	n := 0
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		src, _ := os.ReadFile(f.Name())
		for _, m := range regexp.MustCompile(`Item\{[^}\n]*?\bKind: "([a-z]+)"`).FindAllStringSubmatch(string(src), -1) {
			if n++; !strings.Contains(list, `"`+m[1]+`"`) {
				t.Errorf("%s: the app doesn't know items of the kind %q", f.Name(), m[1])
			}
		}
	}
	if n == 0 {
		t.Error("no items found in the code, the test looks for them in the wrong way")
	}
}

// wireFields are the names a type's fields have in JSON.
func wireFields(t reflect.Type) (out []string) {
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case f.Anonymous && name == "":
			out = append(out, wireFields(f.Type)...)
		case f.IsExported() && name != "-":
			out = append(out, name)
		}
	}
	return
}
