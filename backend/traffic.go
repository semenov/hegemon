package main

import (
	"bytes"
	"fmt"
	"log"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// What goes through the relay, by kind, once an hour in the log (docs/traffic.md): 370 MB an hour went unnoticed until
// Dec 24.

type trafficKind struct{ n, bytes int }

var traffic struct {
	sync.Mutex
	kinds    map[string]*trafficKind
	received int
}

// countSent: a message of this many bytes, as on the wire, went to an app.
func countSent(kind string, bytes int) {
	traffic.Lock()
	defer traffic.Unlock()
	if traffic.kinds == nil {
		traffic.kinds = map[string]*trafficKind{}
	}
	k := traffic.kinds[kind]
	if k == nil {
		k = &trafficKind{}
		traffic.kinds[kind] = k
	}
	k.n++
	k.bytes += bytes
}

func countReceived(bytes int) {
	traffic.Lock()
	defer traffic.Unlock()
	traffic.received += bytes
}

// callKind names a request without its ids: "GET chats :id image".
func callKind(method, path string) string {
	u, err := url.Parse(path)
	if err != nil {
		return method
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(u.Path, "/api"), "/"), "/")
	if len(parts) > 1 && !slices.Contains([]string{"days", "history"}, parts[1]) {
		parts[1] = ":id"
	}
	return method + " " + strings.Join(parts[:min(len(parts), 3)], " ")
}

// trafficLine is what went since the last one, the most first; "" for nothing.
func trafficLine() string {
	traffic.Lock()
	defer traffic.Unlock()
	kinds, received := traffic.kinds, traffic.received
	traffic.kinds, traffic.received = nil, 0
	if len(kinds) == 0 {
		return ""
	}
	mb := func(n int) string { return fmt.Sprintf("%.2f MB", float64(n)/1e6) }
	total, names := 0, []string{}
	for k, v := range kinds {
		total += v.bytes
		names = append(names, k)
	}
	slices.SortFunc(names, func(a, b string) int {
		if d := kinds[b].bytes - kinds[a].bytes; d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	var most []string
	for _, k := range names[:min(len(names), 8)] {
		most = append(most, fmt.Sprintf("%s %s in %d", k, mb(kinds[k].bytes), kinds[k].n))
	}
	return fmt.Sprintf("sent %s, received %s: %s", mb(total), mb(received), strings.Join(most, ", "))
}

func watchTraffic() {
	for range time.Tick(time.Hour) {
		if l := trafficLine(); l != "" {
			log.Printf("traffic, last hour: %s", l)
		}
	}
}

// pushKind: a chat's snapshot, its events, or events with the project's tasks in them.
func pushKind(msg []byte) string {
	switch {
	case !bytes.HasPrefix(msg, []byte(`{"chat":`)) || !bytes.Contains(msg[max(0, len(msg)-40):], []byte(`"t":"evs"`)):
		return "chat whole"
	case bytes.Contains(msg, []byte(`"op":"todos`)):
		return "chat's tasks"
	}
	return "chat's events"
}
