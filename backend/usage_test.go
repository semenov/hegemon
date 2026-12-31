package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func startTestMeter(t *testing.T) string {
	dir := t.TempDir()
	meter.start(dir)
	t.Cleanup(func() {
		meter.mu.Lock()
		defer meter.mu.Unlock()
		meter.dir = ""
		meter.seen = nil
		meter.high = nil
		meter.tail = nil
		meter.pages = nil
		meter.since = 0
		meter.quotas = nil
	})
	return dir
}

func usageFor(q string) usageReport {
	v, _ := url.ParseQuery(q)
	return meter.report(v, time.Now())
}

func TestUsageSilent(t *testing.T) {
	r := newNewsRig(t)
	dir := startTestMeter(t)
	r.add("A")
	r.told()
	r.got("has started. Done by ")
	r.lineIn(r.c, `{"type":"assistant","message":{"id":"some","content":[{"type":"text","text":"SILENT"}]}}`)
	raw := `{"type":"result","uuid":"private","result":"private","usage":{"input_tokens":999},"total_cost_usd":888,"model_usage_since_last_result":{"haiku":{"inputTokens":4,"cacheReadInputTokens":20,"cacheCreationInputTokens":6,"outputTokens":8,"thinkingTokens":5,"costUSD":0.03},"other":{"inputTokens":1,"outputTokens":2}}}`
	r.lineIn(r.c, raw)
	got := usageFor("by=purpose")
	if len(got.Rows) != 1 || got.Rows[0].Name != "events" || got.Total.Values["total"] != 41 || got.Total.Values["estimate"] != 0.03 || got.Total.Known["reason"] != 1 {
		t.Fatalf("%+v", got)
	}
	meter.start(dir)
	claudeCharge(allocation{}, []byte(raw))
	claudeCharge(allocation{}, []byte(`{"usage":{"input_tokens":999},"model_usage_since_last_result":{}}`))
	if after := usageFor("by=model"); after.Total.N != 2 || after.Since != got.Since {
		t.Fatalf("%+v", after)
	}
	b, e := os.ReadFile(filepath.Join(dir, "000000001.json"))
	if e != nil || strings.Contains(string(b), "private") || strings.Contains(string(b), "SILENT") {
		t.Fatal("bad journal")
	}
}

func TestUsageAgents(t *testing.T) {
	emptyState(t)
	dir := startTestMeter(t)
	c := &Chat{meta: ChatMeta{ID: "c", Session: "s", Model: "cx:luna", Project: "one"}}
	c.cx.turn = "t"
	var p cxParams
	json.Unmarshal([]byte(`{"threadId":"s","turnId":"t","tokenUsage":{"total":{"totalTokens":87800},"last":{"totalTokens":100,"inputTokens":81,"cachedInputTokens":70,"outputTokens":19,"reasoningOutputTokens":12}}}`), &p)
	c.codexCharge(&p)
	meter.start(dir)
	if c.codexCharge(&p) {
		t.Fatal("duplicate")
	}
	p.Usage.Total.Total += 100
	c.codexCharge(&p)
	got := usageFor("by=purpose&pool=Codex&task=@none")
	if got.Total.Values["total"] != 200 || got.Total.Values["read"] != 140 || got.Total.Known["write"] != 0 || got.Total.Values["reason"] != 24 {
		t.Fatalf("%+v", got)
	}
	c.meta.Model = goGateModel
	raw := []byte(`{"assistantMessageID":"a","sessionID":"child","cost":0,"tokens":{"input":253,"output":193,"reasoning":205,"cache":{"read":16384,"write":0}}}`)
	var d ocData
	json.Unmarshal(raw, &d)
	c.ocCharge(&d, raw, true)
	c.ocCharge(&d, raw, true)
	if g := usageFor("by=model&pool=OpenCode+Go"); g.Total.N != 1 || g.Total.Values["total"] != 17035 || g.Total.Known["usd"] != 0 || g.Total.Known["write"] != 1 {
		t.Fatalf("%+v", g)
	}
	c.meta.Model = agPrefix + "gemini-helium-medium"
	c.ag.turn = 1
	c.agCharge([]byte(`{"inputTokens":20267,"outputTokens":357,"thoughtTokens":125,"totalTokens":20624,"cachedReadTokens":0}`))
	for range 2 {
		c.agCharge([]byte(`{"inputTokens":23142,"outputTokens":947,"thoughtTokens":510,"totalTokens":41976,"cachedReadTokens":17887}`))
	}
	if g := usageFor("by=pool&model=gemini-helium-medium"); g.Total.Values["total"] != 41976 || g.Total.Values["reason"] != 510 || g.Total.Values["input"] != 41029 {
		t.Fatalf("%+v", g)
	}
	putTasks(&storedTask{Todo: Todo{ID: "a", Key: "hgm-b", Runs: []TaskRun{{With: []string{"hgm-a"}}}}})
	c.meta.Of, c.meta.Task = "parent", "a"
	a := c.allocation()
	recordCharge("", a.openCode(orPrefix+"flash", amounts{"usd": .02, "total": 100})) // as it was until Dec 31: it stays in the statistics
	if g := usageFor("by=task&purpose=task"); len(g.Rows) != 1 || g.Rows[0].Name != "hgm-a + hgm-b" || g.Total.Values["usd"] != .02 {
		t.Fatalf("%+v", g)
	}
}

// What belongs to no task is last on every page, however large, and takes no place in the offset.
func TestUsageRestLast(t *testing.T) {
	startTestMeter(t)
	recordCharge("rest", allocation{Purpose: "chat"}.on("Claude", "haiku", amounts{"total": 9000}))
	for i := range 101 {
		recordCharge(fmt.Sprint(i), allocation{Purpose: "task", Task: fmt.Sprint("t", i)}.on("Claude", "haiku", amounts{"total": float64(1000 - i)}))
	}
	one, two := usageFor("by=task"), usageFor("by=task&offset=100")
	if len(one.Rows) != 101 || !one.More || one.Rows[0].Name != "t0" || one.Rows[100].Name != "@none" {
		t.Fatalf("%d %v", len(one.Rows), one.More)
	}
	if len(two.Rows) != 2 || two.More || two.Rows[0].Name != "t100" || two.Rows[1].Name != "@none" {
		t.Fatalf("%+v", two.Rows)
	}
}

func TestUsageLimits(t *testing.T) {
	startTestMeter(t)
	for _, v := range []float64{.2, .4} {
		recordLimits("Codex", "plus", []codexWindow{{Minutes: 300, Used: v}})
	}
	recordLimits("Antigravity", "", []codexWindow{{Minutes: 300, Group: "gemini", Used: 0}, {Minutes: 300, Group: "others", Used: .1}})
	g := usageFor("by=pool")
	if len(g.Limits) != 3 || g.Limits[2].Used != .4 || g.Total.N != 0 {
		t.Fatal(g)
	}
	if s := meter.report(url.Values{"days": {"1"}}, time.Now().Add(48*time.Hour)); len(s.Limits) != 3 || s.Limits[2].State != "stale" { // whatever the period
		t.Fatal(s)
	}
	if s := meter.report(url.Values{}, time.Now().Add(8*24*time.Hour)); len(s.Limits) > 0 {
		t.Fatal(s)
	}
}

func TestUsageService(t *testing.T) {
	startTestMeter(t)
	a := allocation{Purpose: "name", Project: "@new/test"}
	if got := a.codexResult("cx:luna", `{"type":"item.completed","item":{"type":"agent_message","text":"bread"}}
{"type":"turn.completed","usage":{"input_tokens":300,"cached_input_tokens":200,"output_tokens":45}}`); got != "bread" {
		t.Fatal(got)
	}
	meter.record(observation{Named: &projectName{"@new/test", "bread"}})
	a.Project = "bread"
	a.Purpose = "title"
	if got := a.haikuResult(`{"result":"bread","uuid":"id","model_usage_since_last_result":{"haiku":{"inputTokens":8,"outputTokens":20}}}`); got != "bread" {
		t.Fatal(got)
	}
	a.Purpose = "gate"
	recordCharge("", a.openCode(goGateModel, amounts{}))
	g := usageFor("by=purpose&project=bread")
	if g.Total.N != 3 || g.Total.Known["total"] != 2 || g.Service == nil || g.Service.Values["total"] != 373 {
		t.Fatalf("%+v", g)
	}
}

func TestUsageOneShot(t *testing.T) {
	startTestMeter(t)
	allocation{Purpose: "title"}.haikuResult(`{"result":"ok","uuid":"x","usage":{"input_tokens":2},"modelUsage":{"claude-haiku-5-5":{"inputTokens":2,"outputTokens":4,"cacheReadInputTokens":649,"cacheCreationInputTokens":3794,"costUSD":0.0007}}}`)
	if g := usageFor("by=model"); g.Total.N != 1 || g.Rows[0].Name != "claude-haiku-5-5" || g.Total.Values["total"] != 4449 || g.Total.Values["estimate"] != .0007 {
		t.Fatalf("%+v", g)
	}
}

// Codex's reviews of permissions run in threads the app-server says nothing of.
func TestUsageCodexReviews(t *testing.T) {
	startTestMeter(t)
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	now := time.Now()
	dir := filepath.Join(home, "sessions", now.Format("2006/01/02"))
	os.MkdirAll(dir, 0o755)
	count := func(at time.Time, total, last int) string {
		return `{"timestamp":"` + at.UTC().Format(time.RFC3339Nano) + `","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":` + strconv.Itoa(total) +
			`},"last_token_usage":{"input_tokens":` + strconv.Itoa(last-10) + `,"cached_input_tokens":5,"output_tokens":10,"total_tokens":` + strconv.Itoa(last) + `}}}}` + "\n"
	}
	meta := func(id, parent, source string) string {
		return `{"type":"session_meta","payload":{"id":"` + id + `","parent_thread_id":"` + parent + `","source":{"subagent":{"other":"guardian"}},"thread_source":"` + source + `"}}` + "\n" +
			`{"type":"turn_context","payload":{"model":"codex-auto-review"}}` + "\n"
	}
	os.WriteFile(filepath.Join(dir, "rollout-1.jsonl"), []byte(meta("g", "s", "guardian_review")+count(now.Add(-time.Hour), 70, 70)+count(now, 170, 100)+count(now, 170, 100)+count(now, 300, 130)+`{"type":"event_msg","payl`), 0o600)
	os.WriteFile(filepath.Join(dir, "rollout-2.jsonl"), []byte(meta("other", "t", "guardian_review")+count(now, 900, 900)), 0o600)
	os.WriteFile(filepath.Join(dir, "rollout-3.jsonl"), []byte(meta("sub", "s", "subagent")+count(now, 900, 900)), 0o600) // counted as it goes
	for range 2 {
		codexReviews(allocation{Project: "p", Purpose: "task", Task: "hgm-a"}, "s", now.Add(-time.Minute))
	}
	g := usageFor("by=purpose&task=hgm-a&model=codex-auto-review")
	if g.Total.N != 2 || g.Total.Values["total"] != 230 || g.Total.Values["read"] != 10 || g.Rows[0].Name != "gate" {
		t.Fatalf("%+v", g)
	}
}

func TestUsagePages(t *testing.T) {
	dir := startTestMeter(t)
	for i := range 132 {
		id := strconv.Itoa(i)
		recordCharge(id, allocation{Project: id, Purpose: "chat"}.on("Codex", "luna", amounts{"total": float64(i)}))
	}
	meter.start(dir)
	recordCharge("12", allocation{}.on("Codex", "luna", amounts{"total": 1500}))
	g := usageFor("by=project&offset=100")
	if g.Total.N != 132 || g.More || len(g.Rows) != 32 || g.Rows[0].Name != "31" || g.Gap {
		t.Fatal(g.Total)
	}
	if err := os.Remove(filepath.Join(dir, "000000001.json")); err != nil {
		t.Fatal(err)
	}
	meter.start(dir)
	if g := usageFor("by=pool"); !g.Gap || g.Total.N != 5 {
		t.Fatal(g)
	}
}
