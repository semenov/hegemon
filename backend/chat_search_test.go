package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSearchInChat(t *testing.T) {
	emptyState(t)
	c := longChat(t, 3000, ChatMeta{ID: "long-s", Project: "p"})
	c.mu.Lock()
	for id, text := range map[string]string{"i00008": "Старый ответ: **Ёлка** и ветка", "i02998": "Свежая елка, ветка"} {
		it := c.item(id)
		it.Kind, it.Text, it.Parent = "text", text, ""
	}
	c.item("i02997").Kind, c.item("i02997").Result = "tool", "елка ветка"
	c.mu.Unlock()
	if n := makePages(t, c); n < 3 {
		t.Fatal(n, "pages")
	}
	inList(t, c)
	find := func(q, before string) ([]foundItem, string) {
		t.Helper()
		status, resp := searchChat("long-s", q, before)
		if status != 200 {
			t.Fatal(status, resp)
		}
		m := resp.(map[string]any)
		return m["found"].([]foundItem), m["next"].(string)
	}
	got, next := find("ветка ЕЛКА", "")
	if len(got) != 2 || got[0].ID != "i02998" || got[1].ID != "i00008" || next != "" || !strings.Contains(got[1].Found, "Ёлка") || got[0].Mine {
		t.Fatal(got, next)
	}
	if got, _ = find("  ", ""); len(got) != 0 {
		t.Fatal(got)
	}

	// All that match, a page of the answer after another, each once and in order.
	seen, last := map[string]bool{}, ""
	for next = ""; ; {
		got, next = find("answer", next)
		for _, f := range got {
			if seen[f.ID] || last != "" && f.ID >= last {
				t.Fatal("out of order: ", f.ID, " after ", last)
			}
			seen[f.ID], last = true, f.ID
		}
		if next == "" {
			break
		}
	}
	want := 0
	c.mu.Lock()
	whole := forApps(c.whole())
	c.mu.Unlock()
	for _, it := range whole {
		if it.searched() && strings.Contains(it.Text, "answer") {
			want++
		}
	}
	if len(seen) != want || want < 2*foundPage {
		t.Fatalf("%d found of %d", len(seen), want)
	}
	if status, _ := searchChat("long-s", "x", "nothing"); status != 404 {
		t.Fatal(status)
	}

	// Around an old one, then on in both directions: the whole chat, once, in order.
	ask := func(item, before, after string) ([]*wireItem, int, int) {
		t.Helper()
		status, resp := chatAround("long-s", item, before, after)
		if status != 200 {
			t.Fatal(status, resp)
		}
		m := resp.(map[string]any)
		return m["items"].([]*wireItem), m["earlier"].(int), m["later"].(int)
	}
	items, earlier, later := ask("i01500", "", "")
	if len(items) == 0 || len(items) > 2*aroundItems+1 || earlier == 0 || later == 0 {
		t.Fatal(len(items), earlier, later)
	}
	for earlier > 0 {
		var more []*wireItem
		more, earlier, _ = ask("", items[0].ID, "")
		if len(more) == 0 {
			t.Fatal("nothing before ", items[0].ID)
		}
		items = append(more, items...)
	}
	for later > 0 {
		var more []*wireItem
		more, _, later = ask("", "", items[len(items)-1].ID)
		if len(more) == 0 {
			t.Fatal("nothing after ", items[len(items)-1].ID)
		}
		items = append(items, more...)
	}
	if len(items) != len(whole) {
		t.Fatalf("%d items of %d", len(items), len(whole))
	}
	for i, it := range whole {
		if items[i].ID != it.ID {
			t.Fatal(i, items[i].ID, it.ID)
		}
	}
	if status, _ := chatAround("long-s", "nothing", "", ""); status != 404 {
		t.Fatal(status)
	}
}

// On a copy of a real chat: LUNOKOD_BIG_STATE=<a state folder> LUNOKOD_BIG_CHAT=<id> LUNOKOD_QUERY=<words>.
func TestSearchMeasure(t *testing.T) {
	state, id := os.Getenv("LUNOKOD_BIG_STATE"), os.Getenv("LUNOKOD_BIG_CHAT")
	if state == "" {
		t.Skip()
	}
	emptyState(t)
	if err := os.CopyFS(chatsDir()+"/"+id, os.DirFS(state+"/chats/"+id)); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(state + "/chats/" + id + ".json")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(chatsDir()+"/"+id+".json", b, 0o600)
	c := readAgain(t, chatsDir(), id)
	inList(t, c)
	for _, q := range strings.Split(os.Getenv("LUNOKOD_QUERY")+"|нетакогословавчате", "|") {
		at := time.Now()
		_, resp := searchChat(id, q, "")
		found := resp.(map[string]any)["found"].([]foundItem)
		t.Logf("%q: %d found in %v, %d pages", q, len(found), time.Since(at), len(c.pages))
		if len(found) > 0 {
			at = time.Now()
			_, resp = chatAround(id, found[len(found)-1].ID, "", "")
			t.Logf("  around the last: %v, %d KB", time.Since(at), len(mustJSON(resp))/1000)
		}
	}
}
