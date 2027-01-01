package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Types that are the same in the server and on the wire: small, and all in them is for the app. A new field in one goes to the apps at once.
var sharedTypes = strings.Fields(`Attached Author Background BgTask Brief ChatState Commit Continued Few FileRef Hold LineRow LineView Linked
	LongTask Named NewsLine Paced Picture SecretCard TalkLine TaskEvent TaskStep TaskWork Undoing WorkPart lacks rowAt rowsChange`)

// The server's own: what's stored of an item, a task, a chat and doesn't go to the apps. A new field is either here or in wire.go.
var ownFields = map[reflect.Type]string{
	reflect.TypeOf(Item{}): "review veiled thread",
	reflect.TypeOf(Todo{}): `queued group changed after brief tries session runs answer_id answer_from asked reopened ran talked for agreed answer_by
		permits need checked holds was undos no_copy drafts`,
	reflect.TypeOf(ChatMeta{}): `answering idea effort_said started titled turn_costs resumed_costs session next_compact after_compact handoff left joined
		prompt_rev moved_from was moving_to told heard thread_rev thread_told thread_heard tasks_told rules_told rules_in news telling telling_id unsorted later later_n by_itself
		question_n dropped permits authors cut becomes twin copy pages deleted`,
	reflect.TypeOf(Auto{}): "paused fails two now why_at",
}

// jsonFields: a struct's names on the wire, those of what's embedded in it too.
func jsonFields(t reflect.Type) map[string]reflect.StructField {
	out := map[string]reflect.StructField{}
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			maps.Copy(out, jsonFields(f.Type))
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		if name != "-" && f.IsExported() {
			out[name] = f
		}
	}
	return out
}

// fill puts something into every field.
func fill(v reflect.Value, deep int) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		v.SetInt(7)
	case reflect.Float64:
		v.SetFloat(7)
	case reflect.Pointer:
		if deep > 0 {
			v.Set(reflect.New(v.Type().Elem()))
			fill(v.Elem(), deep-1)
		}
	case reflect.Slice:
		if v.Type() == reflect.TypeOf(json.RawMessage{}) {
			v.SetBytes([]byte(`{"x":1}`))
		} else if deep > 0 {
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
			fill(v.Index(0), deep-1)
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			v.Set(reflect.ValueOf(time.Unix(1, 0)))
			return
		}
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				fill(v.Field(i), deep)
			}
		}
	}
}

func filled[T any]() (x T) {
	fill(reflect.ValueOf(&x).Elem(), 4)
	return
}

// wireStructs is the structs of ours in a type, by name.
func wireStructs(t reflect.Type, out map[string]reflect.Type) {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		wireStructs(t.Elem(), out)
	case reflect.Struct:
		if t.PkgPath() != reflect.TypeOf(Item{}).PkgPath() || out[t.Name()] != nil {
			return
		}
		out[t.Name()] = t
		for i := range t.NumField() {
			wireStructs(t.Field(i).Type, out)
		}
	}
}

// What goes to an app is made of the types in wire.go and of those named above, and nothing stored is forgotten there.
func TestWireTypes(t *testing.T) {
	types := map[string]reflect.Type{}
	for _, x := range []any{wireItem{}, wireTask{}, wireRow{}, wireEvent{}, wireStart{}} {
		wireStructs(reflect.TypeOf(x), types)
	}
	var shared []string
	for name := range types {
		if !strings.HasPrefix(name, "wire") {
			shared = append(shared, name)
		}
	}
	slices.Sort(shared)
	if want := slices.Sorted(slices.Values(sharedTypes)); !slices.Equal(shared, want) {
		t.Errorf("types shared with the wire: %v\nwant %v", shared, want)
	}

	// Each stored field is on the wire under its name or is the server's own; each of the wire's gets there.
	check := func(from, to reflect.Type, sent any, worked string) {
		t.Helper()
		own, stored, wire := strings.Fields(ownFields[from]), jsonFields(from), jsonFields(to)
		for name := range stored {
			if _, ok := wire[name]; ok == slices.Contains(own, name) {
				t.Errorf("%s.%s: on the wire %v, the server's own %v", from.Name(), name, ok, !ok)
			}
		}
		for _, name := range own {
			if _, ok := stored[name]; !ok {
				t.Errorf("%s has no %s", from.Name(), name)
			}
		}
		var m map[string]any
		json.Unmarshal(mustJSON(sent), &m)
		for name := range wire {
			if v, ok := m[name]; !slices.Contains(strings.Fields(worked), name) && (!ok || v == nil || v == "" || v == 0.0 || v == false) {
				t.Errorf("%s.%s isn't filled: %v", to.Name(), name, v)
			}
		}
	}
	check(reflect.TypeOf(Item{}), reflect.TypeOf(wireItem{}), new(filled[Item]()).wire(""), "role fold question replies tail pay")
	check(reflect.TypeOf(Todo{}), reflect.TypeOf(wireTodo{}), filled[Todo]().wire(), "question pay") // Failed
	check(reflect.TypeOf(ChatMeta{}), reflect.TypeOf(wireMeta{}), filled[ChatMeta]().wire(), "")
	auto := filled[Auto]()
	check(reflect.TypeOf(Auto{}), reflect.TypeOf(wireAuto{}), auto.wire(), "")
	var row, ev map[string]any
	json.Unmarshal(mustJSON(filled[Summary]().wire()), &row)
	for name := range jsonFields(reflect.TypeOf(wireRow{})) {
		if row[name] == nil {
			t.Errorf("a row's %s isn't filled", name)
		}
	}
	json.Unmarshal(mustJSON(filled[Event]().wire()), &ev)
	for name := range jsonFields(reflect.TypeOf(wireEvent{})) {
		if ev[name] == nil {
			t.Errorf("an event's %s isn't filled", name)
		}
	}
}

// Fields an app can't read a row without are there also when they're empty: no `omitempty`.
func TestOldAppsNeed(t *testing.T) {
	for _, x := range []struct {
		of   any
		need string
	}{
		{wireItem{}, "id kind"}, {wireTodo{}, "id text stage engine"}, {wireMeta{}, "id project title engine"}, {wireRow{}, "status running"},
		{wireAuto{}, "on at_once jobs"}, {wireJob{}, "task"}, {Few{}, "why"}, {wireQuestion{}, "id text replies"}, {ChatState{}, "status running"},
		{BgTask{}, "task type"}, {Background{}, "task status"},
	} {
		have := jsonFields(reflect.TypeOf(x.of))
		for _, name := range strings.Fields(x.need) {
			if f, ok := have[name]; !ok || strings.Contains(f.Tag.Get("json"), "omit") {
				t.Errorf("%T.%s has to be always there", x.of, name)
			}
		}
	}
}

func TestRole(t *testing.T) {
	news := func(what string) []NewsLine { return []NewsLine{{What: what}} }
	for name, x := range map[string]struct {
		it   Item
		want string
	}{
		"the user's":        {Item{ID: "u-1"}, roleUser},
		"from the list":     {Item{ID: "u-1", From: fromList}, roleUser},
		"a changed task":    {Item{ID: "u-1", From: fromTasks, Text: "Do it otherwise"}, roleUser},
		"a cancelled one":   {Item{ID: "u-1", From: fromTasks, Text: "hgm-aaaaaa is cancelled."}, roleNudge},
		"go on":             {Item{ID: "u-1", From: fromRestart, Text: "Go on."}, roleNudge},
		"signed in":         {Item{ID: "u-1", From: fromSignIn}, roleNudge},
		"a question":        {Item{ID: "u-" + askItem + "1", From: askedFrom + "hgm-aaaaaa of one"}, roleQuestion},
		"an answer to one":  {Item{ID: "u-" + askItem + "1", From: "Answer from one"}, roleLetter},
		"moved work":        {Item{ID: "u-1", From: "Moved from one"}, roleLetter},
		"news of the tasks": {Item{ID: "u-" + newsPrefix + "1", From: "News", News: news("done")}, roleNews},
		"news, older":       {Item{ID: "u-" + newsPrefix + "1", From: "News"}, roleNews},
		"a program's":       {Item{ID: "u-" + newsPrefix + "s1", From: "Message from cron", News: news(newsSaid)}, roleLetter},
		"both":              {Item{ID: "u-" + newsPrefix + "s1", From: "News", News: append(news(newsSaid), news("done")...)}, roleNews},
	} {
		x.it.Kind = "user"
		if got := x.it.wire("").Role; got != x.want {
			t.Errorf("%s: %q, want %q", name, got, x.want)
		}
	}
	if got := (&Item{Kind: "text"}).wire("").Role; got != "" {
		t.Error("an answer has a role:", got)
	}
}

func TestStage(t *testing.T) {
	for name, x := range map[string]struct {
		t    Todo
		want string
	}{
		"new":              {Todo{}, stageNew},
		"started by hand":  {Todo{Go: true}, stageNew},
		"done":             {Todo{Done: 1}, stageDone},
		"cancelled":        {Todo{Done: 1, Cancelled: true}, stageCancelled},
		"running":          {Todo{Running: true}, stageRunning},
		"a long command":   {Todo{Running: true, Keeps: "x", Long: []LongTask{{}}}, stageWaiting},
		"with others":      {Todo{Running: true, Keeps: "x", Long: []LongTask{{}}, With: []string{"b"}}, stageRunning},
		"waits to merge":   {Todo{Running: true, Merge: "waits"}, stageWaiting},
		"asks":             {Todo{Sent: true, Skipped: "Which one?"}, stageNeedsYou},
		"failed":           {Todo{Sent: true, Skipped: "It broke", Failed: true}, stageNeedsYou},
		"has the text":     {Todo{Sent: true}, stageWaiting},
		"put aside":        {Todo{Parked: true}, stageWaiting},
		"answered":         {Todo{Parked: true, Answer: "Yes"}, stageNew},
		"answered by file": {Todo{Parked: true, AnswerWith: &Attached{}}, stageNew},
		"to be merged":     {Todo{MergeAt: 1}, stageWaiting},
	} {
		if got := x.t.wire().Stage; got != x.want {
			t.Errorf("%s: %s, want %s", name, got, x.want)
		}
	}
	for model, want := range map[string]string{"": "claude", "opus": "claude", cxPrefix + "x": "codex", orPrefix + "x": "opencode", agPrefix + "x": "antigravity"} {
		if got := (Todo{Model: model}).wire().Engine; got != want || got == "" {
			t.Errorf("%q: %q, want %q", model, got, want)
		}
	}
	if got := (Todo{Skipped: "It's ready.\n\nShall the site go out now?"}).wire().Question; got != "Shall the site go out now?" {
		t.Error(got)
	}
	if got := (Todo{Skipped: "It broke.\n\nWhy?", Failed: true}).wire().Question; got != "" {
		t.Error("a failure asks:", got)
	}
}

func TestAsksWith(t *testing.T) {
	const yes = "\n\n- → Yes\n- → No"
	for _, x := range []struct{ text, question, tail string }{
		{"Done.\n\nShall it go out?" + yes, "Shall it go out?", "Shall it go out?" + yes},
		{"Shall it go out?" + yes, "Shall it go out?", "Shall it go out?" + yes},
		{"Same?\n\nSame?" + yes, "Same?", "Same?" + yes},
		{"Which?\n\n- one\n- two" + yes, "", "- → Yes\n- → No"},
		{"## Shall it?" + yes, "", "- → Yes\n- → No"},
		{"> Shall it?" + yes, "", "- → Yes\n- → No"},
		{"Shall it go out?", "", ""},
	} {
		w := (&Item{Kind: "text", State: "done", Text: x.text}).wire("")
		if w.Question != x.question || strings.TrimSpace(w.Tail) != x.tail || (len(w.Replies) == 2) != (x.tail != "") || !strings.HasSuffix(w.Text, w.Tail) {
			t.Errorf("%q: %q, %q, %q", x.text, w.Question, w.Replies, w.Tail)
		}
	}
	for _, it := range []*Item{{Kind: "text", State: "streaming"}, {Kind: "text", State: "done", Parent: "p"}, {Kind: "user"}} {
		it.Text = "Shall it?" + yes
		if w := it.wire(""); w.Question != "" || w.Replies != nil || w.Tail != "" {
			t.Errorf("%+v", w)
		}
	}
}

func TestFolds(t *testing.T) {
	news := &Item{ID: "u-" + newsPrefix + "1", Kind: "user", From: "News", State: "sent"}
	it := func(id, kind, state string) *Item { return &Item{ID: id, Kind: kind, State: state} }
	for name, x := range map[string]struct {
		items []*Item
		in    string
	}{
		"nothing said":   {[]*Item{news, it("h", "thinking", ""), it("c", "tool", ""), it("e", "turn", ""), it("t", "tool", "")}, "c e h"},
		"said something": {[]*Item{news, it("c", "tool", ""), it("x", "text", "done"), it("e", "turn", "")}, "c"},
		"the user wrote": {[]*Item{news, it("c", "tool", ""), it("me", "user", "sent"), it("d", "tool", "")}, "c"},
		"queued":         {[]*Item{news, it("me", "user", "queued"), it("d", "tool", "")}, "d"},
		"no news":        {[]*Item{it("me", "user", "sent"), it("d", "tool", "")}, ""},
	} {
		var got []string
		for id, card := range folds(x.items) {
			if card != news.ID {
				t.Error(name, id, card)
			}
			got = append(got, id)
		}
		slices.Sort(got)
		if strings.Join(got, " ") != x.in {
			t.Errorf("%s: %v, want %q", name, got, x.in)
		}
	}
	ask := &Item{ID: "u-" + askItem + "1", Kind: "user", From: askedFrom + "hgm-aaaaaa of one", State: "sent"}
	items := []*Item{it("t0", "text", "done"), ask, it("c", "tool", ""), it("t", "text", "done"), {ID: "e", Kind: "turn", About: ask.ID}, it("t2", "text", "done")}
	c := newChat(ChatMeta{ID: "folds"})
	for _, x := range items {
		c.index[x.ID] = len(c.items)
		c.items = append(c.items, x)
	}
	all := folds(items)
	if _, ok := all[ask.ID]; ok || len(all) != 3 {
		t.Error(all)
	}
	// One at a time, as they come in events, it's the same.
	for _, x := range items {
		if got, moved := c.refold(x); got != all[x.ID] || len(moved) > 0 {
			t.Errorf("%s alone: %q, all: %q", x.ID, got, all[x.ID])
		}
	}
}

// Whatever comes in between, an app that followed the events has every item in the card a fresh look has it in.
func TestFoldsLive(t *testing.T) {
	emptyState(t)
	c := addChat("aaaaaaaa-2222-4333-8444-666666666666", "one")
	have := map[string]string{}
	c.mu.Lock()
	defer c.mu.Unlock()
	from := c.seq
	same := func(when string) {
		t.Helper()
		for _, ev := range c.ring {
			if ev.Seq > from && ev.Op == "put" {
				have[ev.Item.ID] = ev.Fold
			}
		}
		from = c.seq
		for _, w := range wireItems(c.items, c.items) {
			if have[w.ID] != w.Fold {
				t.Errorf("%s: %s is in %q live, in %q afresh", when, w.ID, have[w.ID], w.Fold)
			}
		}
	}
	ask := "u-" + askItem + "1"
	put := func(it Item) { t.Helper(); c.put(&it); same(it.ID + " " + it.State) }
	put(Item{ID: ask, Kind: "user", From: askedFrom + "hgm-aaaaaa of two", Text: "Is it in use?", State: "sent"})
	put(Item{ID: "c1", Kind: "tool", Tool: "Bash", State: "done"})
	put(Item{ID: "me", Kind: "user", Text: "and?", State: "queued"})
	put(Item{ID: "c2", Kind: "tool", Tool: "Bash", State: "done"})
	put(Item{ID: "me", Kind: "user", Text: "and?", State: "sent"}) // c2 comes after it now
	put(Item{ID: "t1", Kind: "text", Text: "It is.", State: "streaming"})
	put(Item{ID: "t1", Kind: "text", Text: "It is.", State: "done"})
	if have["c1"] != ask || have["t1"] != "" {
		t.Error(have)
	}
	end := Item{ID: "end", Kind: "turn", About: ask} // the message was taken after it
	c.index[end.ID] = len(c.items)
	c.items = append(c.items, &end)
	c.emit(Event{Op: "put", Item: &end})
	same("the end")
	if have["t1"] != ask || have["c2"] != ask {
		t.Error(have)
	}
}

// What GETs answer holds nothing stored: only the wire's types.
func TestAnswersAreWire(t *testing.T) {
	r := newLinkRig(t)
	r.addTo(r.site, "S")
	id, room := r.site.meta.ID, r.room(r.site, "S")
	r.must(room, localRequest{To: "ask", Key: "two", Text: "Is it in use?"})
	waitFor(t, "the chat is asked", func() bool { return r.lastIn(r.home).Text == "Is it in use?" })
	inner := []reflect.Type{reflect.TypeOf(Item{}), reflect.TypeOf(Todo{}), reflect.TypeOf(ChatMeta{}), reflect.TypeOf(Summary{}), reflect.TypeOf(Event{}), reflect.TypeOf(Auto{}), reflect.TypeOf(OpenQuestion{})}
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		if slices.Contains(inner, v.Type()) {
			t.Errorf("%s: a %s goes out as it's stored", path, v.Type().Name())
			return
		}
		switch v.Kind() {
		case reflect.Interface, reflect.Pointer:
			if !v.IsNil() {
				walk(path, v.Elem())
			}
		case reflect.Slice:
			for i := range v.Len() {
				walk(path, v.Index(i))
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				walk(path, v.MapIndex(k))
			}
		case reflect.Struct:
			if v.Type().PkgPath() == inner[0].PkgPath() {
				for i := range v.NumField() {
					walk(path+"."+v.Type().Field(i).Name, v.Field(i))
				}
			}
		}
	}
	for _, path := range []string{"/api/chats", "/api/topics", "/api/chats/" + id + "/earlier?before=x", "/api/chats/" + r.home.meta.ID + "/earlier?before=" + r.lastIn(r.home).ID, "/api/chats/" + id + "/session?todo=S", "/api/chats/" + id + "/parallel", "/api/tasks", "/api/tasks/history", "/api/inbox"} {
		status, resp := callAPI(rpcRequest{Method: "GET", Path: path})
		if resp != nil {
			walk(path, reflect.ValueOf(resp))
		}
		t.Log(path, status)
	}
}
