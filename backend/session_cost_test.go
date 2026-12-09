package main

import (
	"testing"
	"time"
)

// A compact doesn't end the session's count; Start fresh does, and its item keeps the old one's.
func TestTallySession(t *testing.T) {
	t0 := time.Unix(1_800_000_000, 0)
	c := &Chat{items: []*Item{
		{Kind: "user", TS: t0},
		{Kind: "turn", CostUSD: 0.5},
		{Kind: "compact"},
		{Kind: "turn", CostUSD: 0.25},
		{Kind: "fresh", TS: t0.Add(time.Hour)},
		{Kind: "turn", CostUSD: 0.125},
	}}
	c.tallySession()
	if c.items[4].CostUSD != 0.75 || c.items[4].Turns != 2 {
		t.Fatalf("fresh item: %v, %d turns; want 0.75, 2", c.items[4].CostUSD, c.items[4].Turns)
	}
	if c.meta.SessionCost != 0.125 || c.meta.SessionTurns != 1 || c.meta.SessionSince != t0.Add(time.Hour).Unix() {
		t.Fatalf("session: %+v", c.meta)
	}
	c.items = c.items[:4]
	c.tallySession()
	if c.meta.SessionCost != 0.75 || c.meta.SessionTurns != 2 || c.meta.SessionSince != t0.Unix() {
		t.Fatalf("across a compact: %+v", c.meta)
	}
}
