package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Only these dimensions and numeric counters cross the boundary into the journal.
// Input and output include their respective subsets. Missing counters stay absent.
type amounts map[string]float64
type allocation struct {
	Project string `json:"project"`
	Chat    string `json:"chat"`
	Task    string `json:"task"`
	Purpose string `json:"purpose"`
	Pool    string `json:"pool"`
	Model   string `json:"model"`
}

type charge struct {
	allocation
	Values amounts `json:"values"`
}

// Account-wide monetary and credit readings are never allocated to chats.
type accountReading struct {
	Pool   string  `json:"pool"`
	Group  string  `json:"group,omitempty"`
	Values amounts `json:"values"`
}

// A new project's final name is known only after the naming call.
type projectName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type observation struct {
	Named   *projectName    `json:"named,omitempty"`
	Account *accountReading `json:"account,omitempty"`
	At      int64           `json:"at"`
	ID      string          `json:"id,omitempty"`
	Charges []charge        `json:"charges,omitempty"`
	Limits  []quota         `json:"limits,omitempty"`
	Thread  string          `json:"thread,omitempty"`
	High    int64           `json:"high,omitempty"`
}

type quota struct {
	Pool string `json:"pool"`
	Plan string `json:"plan,omitempty"`
	At   int64  `json:"at"`
	codexWindow
	First   *float64 `json:"first,omitempty"`
	FirstAt int64    `json:"first_at,omitempty"`
}

func (c *Chat) allocation() allocation {
	m := &c.meta
	a := allocation{Project: c.folderKey(), Chat: m.ID, Purpose: "chat"}
	switch {
	case c.isRoom():
		a.Task, a.Purpose = m.Task, "task"
		if t, ok := storedByID(m.Task); ok {
			keys := []string{t.Key}
			if n := len(t.Runs); n > 0 {
				keys = append(keys, t.Runs[n-1].With...)
			}
			slices.Sort(keys)
			a.Task = strings.Join(keys, " + ")
		}
	case c.isTopic():
		a.Project, a.Purpose = "@topics", "topic"
	case c.isPlanning():
		a.Project = "@hq"
	}
	if c.compacting != nil {
		a.Purpose = "compact"
	} else if !c.isRoom() {
		if len(m.Telling) > 0 && (c.item(m.TellingID) == nil || c.item(m.TellingID).State != "queued") {
			a.Purpose = "events"
			var keys []string
			for _, n := range m.Telling {
				if n.What == newsSaid && len(m.Telling) == 1 {
					a.Purpose = "script"
				}
				if n.Key != "" {
					keys = append(keys, n.Key)
				}
			}
			slices.Sort(keys)
			a.Task = strings.Join(slices.Compact(keys), " + ")
		} else if by := c.turnBy(nil); by != "" {
			a.Purpose = by
			if by == "tasks" {
				a.Purpose = "check"
			}
		} else {
			for i := len(c.items) - 1; i >= 0; i-- {
				it := c.items[i]
				if it.Kind == "turn" {
					break
				}
				if it.Kind != "user" || it.State == "queued" {
					continue
				}
				if appSaid(it.From) {
					a.Purpose = "resume"
				}
				break
			}
		}
	}
	return a
}

func (a allocation) on(pool, model string, v amounts) charge {
	a.Pool, a.Model = pool, model
	return charge{a, v}
}

func (a allocation) openCode(model string, v amounts) charge {
	pool := "OpenRouter"
	if isGo(model) {
		pool = "OpenCode Go"
		delete(v, "usd")
	}
	return a.on(pool, ocModelID(model), v)
}

func (a allocation) gravity(model string, v amounts) charge {
	return a.on("Antigravity · "+agGroup(model), strings.TrimPrefix(model, agPrefix), v)
}

// A bounded final page is replaced atomically. Completed pages are immutable.
// Replay keys and cumulative watermarks live in the very same record as the charge.
type journal struct {
	mu         sync.Mutex
	dir        string
	standalone bool
	pages      []string
	ends       []int64
	number     int
	tail       []observation
	seen       map[string]bool
	high       map[string]int64
	named      map[string]string
	since      int64
	gap        bool
}

var meter journal

func usageID(parts ...string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, "\x00"))))[:32]
}

func (j *journal) index(o observation) {
	if o.Named != nil {
		j.named[o.Named.ID] = o.Named.Name
	}
	if o.ID != "" {
		j.seen[o.ID] = true
	}
	if o.Thread != "" {
		j.high[o.Thread] = o.High
	}
	if j.since == 0 {
		j.since = o.At
	}
}

func readObservations(path string) ([]observation, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	var rows []observation
	e = json.Unmarshal(b, &rows)
	return rows, e
}

func (j *journal) start(dir string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.dir, j.seen, j.high = dir, map[string]bool{}, map[string]int64{}
	j.named = map[string]string{}
	j.since, j.tail, j.gap = 0, nil, false
	if os.MkdirAll(dir, 0700) != nil {
		j.gap = true
	}
	files, err := os.ReadDir(dir)
	j.pages, j.ends, j.number = nil, nil, 0
	if err != nil {
		j.gap = true
	}
	for _, f := range files {
		if n, e := strconv.Atoi(strings.TrimSuffix(f.Name(), ".json")); e == nil && fmt.Sprintf("%09d.json", n) == f.Name() {
			if n != j.number+1 {
				j.gap = true
			}
			j.number = n
			j.pages = append(j.pages, filepath.Join(dir, f.Name()))
		}
	}
	for _, path := range j.pages {
		rows, err := readObservations(path)
		j.ends = append(j.ends, 0)
		if err != nil || len(rows) == 0 {
			j.gap = true
			j.tail = nil
			continue
		}
		for _, o := range rows {
			j.index(o)
		}
		j.tail = rows
		j.ends[len(j.ends)-1] = rows[len(rows)-1].At
	}
	if j.since == 0 {
		j.append(observation{})
	}
}

func (j *journal) append(o observation) {
	if j.dir == "" {
		return
	}
	o.At = time.Now().UnixMilli()
	n := j.number
	fresh := len(j.tail) == 0 || len(j.tail) >= 128
	rows := j.tail
	if fresh {
		n++
		rows = nil
	}
	rows = append(rows, o)
	path := filepath.Join(j.dir, fmt.Sprintf("%09d.json", n))
	if err := writeAside(path, mustJSON(rows)); err != nil {
		j.gap = true
		return
	}
	if fresh {
		j.pages = append(j.pages, path)
		j.number = n
		j.ends = append(j.ends, 0)
	}
	j.ends[len(j.ends)-1] = o.At
	j.tail = rows
	j.index(o)
}

func (j *journal) record(o observation) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.standalone {
		// A simultaneous hegemon describe must never write the server's open page.
		o.At = time.Now().UnixMilli()
		return writeAside(filepath.Join(j.dir, "cli-"+o.ID+".json"), mustJSON([]observation{o})) == nil
	}
	if j.seen[o.ID] || o.Thread != "" && o.High <= j.high[o.Thread] {
		return false
	}
	j.append(o)
	return true
}

func recordAccount(pool, group string, v amounts) {
	if len(v) > 0 {
		meter.record(observation{Account: &accountReading{pool, group, v}})
	}
}

func recordCharge(id string, rows ...charge) {
	if len(rows) > 0 {
		meter.record(observation{ID: id, Charges: rows})
	}
}

type usageRow struct {
	Name   string         `json:"name"`
	N      int            `json:"n"`
	Values amounts        `json:"values"`
	Known  map[string]int `json:"known"`
}

func (r *usageRow) add(v amounts) {
	if r.Values == nil {
		r.Values = amounts{}
		r.Known = map[string]int{}
	}
	r.N++
	for k, x := range v {
		r.Values[k] += x
		r.Known[k]++
	}
}

type usageReport struct {
	Since   int64      `json:"since"`
	Gap     bool       `json:"gap"`
	Service *usageRow  `json:"service,omitempty"`
	Total   usageRow   `json:"total"`
	Rows    []usageRow `json:"rows"`
	More    bool       `json:"more"`
	Limits  []quota    `json:"limits"`
}

func (j *journal) report(q url.Values, now time.Time) usageReport {
	loc, err := time.LoadLocation(q.Get("tz"))
	if err != nil || q.Get("tz") == "" {
		loc = time.Local
	}
	from := int64(0)
	if days, _ := strconv.Atoi(q.Get("days")); days > 0 {
		from = dayStart(now.UnixMilli(), loc).AddDate(0, 0, 1-min(days, 36500)).UnixMilli()
	}
	j.mu.Lock()
	out := usageReport{Since: j.since, Gap: j.gap, Total: usageRow{Values: amounts{}, Known: map[string]int{}}, Rows: []usageRow{}, Limits: []quota{}}
	dir := j.dir
	names := maps.Clone(j.named)
	var pages []string
	for i, path := range j.pages {
		if j.ends[i] >= from {
			pages = append(pages, path)
		}
	}
	j.mu.Unlock()
	if dir != "" {
		if entries, e := os.ReadDir(dir); e == nil {
			for _, f := range entries {
				if strings.HasPrefix(f.Name(), "cli-") && strings.HasSuffix(f.Name(), ".json") {
					pages = append(pages, filepath.Join(dir, f.Name()))
				}
			}
		} else {
			out.Gap = true
		}
	}
	groups := map[string]*usageRow{}
	windows := map[string]quota{}
	for _, path := range pages {
		rows, err := readObservations(path)
		if err != nil {
			out.Gap = true
			continue
		}
		for _, o := range rows {
			if o.At < from || o.At > now.UnixMilli() {
				continue
			}
			for _, w := range o.Limits {
				key := fmt.Sprint(w.Pool, "/", w.Group, "/", w.Minutes)
				if prev, ok := windows[key]; ok && w.Resets > 0 && prev.Resets == w.Resets && prev.Plan == w.Plan {
					w.First, w.FirstAt = prev.First, prev.FirstAt
					if w.First == nil {
						w.First, w.FirstAt = &prev.Used, prev.At
					}
				}
				windows[key] = w
			}
			for _, c := range o.Charges {
				if c.Purpose == "name" {
					c.Project = cmp.Or(names[c.Project], c.Project)
					if strings.HasPrefix(c.Project, "@new/") {
						c.Project = ""
					}
				}
				fields := map[string]string{"pool": c.Pool, "model": c.Model, "project": c.Project, "task": c.Task, "purpose": c.Purpose, "chat": c.Chat}
				match := true
				for k, s := range fields {
					if q.Has(k) && q.Get(k) != cmp.Or(s, "@none") {
						match = false
						break
					}
				}
				if !match {
					continue
				}
				name := cmp.Or(fields[q.Get("by")], "@none")
				if groups[name] == nil {
					groups[name] = &usageRow{Name: name}
				}
				groups[name].add(c.Values)
				out.Total.add(c.Values)
				switch c.Purpose {
				case "chat", "topic", "task":
				default:
					if out.Service == nil {
						out.Service = &usageRow{}
					}
					out.Service.add(c.Values)
				}
			}
		}
	}
	for _, r := range groups {
		out.Rows = append(out.Rows, *r)
	}
	slices.SortFunc(out.Rows, func(a, b usageRow) int {
		return cmp.Or(cmp.Compare(b.Values["total"], a.Values["total"]), strings.Compare(a.Name, b.Name))
	})
	start, _ := strconv.Atoi(q.Get("offset"))
	start = max(0, min(start, len(out.Rows)))
	out.More = len(out.Rows)-start > 100
	out.Rows = out.Rows[start:min(len(out.Rows), start+100)]
	for _, w := range windows {
		out.Limits = append(out.Limits, w)
	}
	slices.SortFunc(out.Limits, func(a, b quota) int {
		return cmp.Or(strings.Compare(a.Pool, b.Pool), strings.Compare(a.Group, b.Group), cmp.Compare(a.Minutes, b.Minutes))
	})
	return out
}
