package main

// Tasks on OpenRouter's models, paid by use. Until hgm-ez4vnk (Dec 24) none went there: a chat on such a model had its
// tasks done on the Go subscription, or without it by Claude, and nobody was told. The user: "yes, the same model
// everywhere"; they agree to the money where they picked the model themselves, in the chat or for the task, and it's
// never put in by itself. So that it's no surprise, the task says it's paid and what it has taken (Todo.Cost), and with
// the money gone it stops and says so.

import (
	"encoding/json"
	"regexp"
	"strings"
	"sync"
)

// paid: the model takes money, from the OpenRouter balance.
func paid(model string) bool { return strings.HasPrefix(model, ocPrefix) }

const (
	orNoMoney  = "There's no money left on OpenRouter: add credits at openrouter.ai/settings/credits, then send the message again"
	orKeyLimit = "The OpenRouter key has reached its own limit: raise it at openrouter.ai/settings/keys, then send the message again"
	orNoKey    = "OpenRouter doesn't take the key on the " + computer + ": put one that works into the file .openrouter_token in the home folder there, then send the message again"

	orTaskNoMoney  = "The money on OpenRouter ran out, and this task's model is paid from there. Nothing is lost: add credits at openrouter.ai/settings/credits and tap Continue, or pick another model for it"
	orTaskKeyLimit = "The OpenRouter key has reached its own limit, and this task's model is paid through it. Nothing is lost: raise the limit at openrouter.ai/settings/keys and tap Continue, or pick another model for it"
	orTaskNoKey    = "OpenRouter doesn't take the key on the " + computer + ", and this task's model is paid through it. Put one that works into the file .openrouter_token in the home folder there and tap Continue, or pick another model for it"
)

var (
	orKeyRe   = regexp.MustCompile(`(?i)key limit exceeded`)
	orMoneyRe = regexp.MustCompile(`(?i)insufficient credits|requires more credits`)
)

// orError puts what OpenRouter says of money and keys into words that tell what to do.
func orError(raw json.RawMessage, text string) string {
	var e struct {
		Type   string `json:"type"`
		Status int    `json:"status"`
	}
	json.Unmarshal(raw, &e)
	switch {
	case orKeyRe.MatchString(text):
		return orKeyLimit
	case e.Status == 402, orMoneyRe.MatchString(text):
		return orNoMoney
	case e.Type == "provider.auth", e.Status == 401, strings.HasPrefix(text, "Model unavailable") && openrouterKey() == "":
		return orNoKey
	}
	return text
}

// What the last paid turn ran into: one of the three above. Its tasks wait then, except one the user starts, until
// credits are bought, the key is another one, or a turn goes through.
var orHalts struct {
	sync.Mutex
	why, key string
	total    float64 // bought by then, -1 when not known
}

func orHalt(why string) {
	total := -1.0
	if b := currentBalance(); b != nil {
		total = b.Total
	}
	orHalts.Lock()
	defer orHalts.Unlock()
	switch why {
	case "":
		orHalts.why = ""
	case orNoMoney, orKeyLimit, orNoKey:
		orHalts.why, orHalts.key, orHalts.total = why, openrouterKey(), total
	}
}

func orHalted() string {
	b := currentBalance()
	orHalts.Lock()
	defer orHalts.Unlock()
	h := &orHalts
	if h.why == "" {
		return ""
	}
	if b != nil && h.total < 0 {
		h.total = b.Total
	}
	if openrouterKey() != h.key || b != nil && b.Total > h.total {
		h.why = ""
	}
	return h.why
}

// ---- what a task has taken ----

// roomCost is what a task's conversation has taken from the balance in all, if it's on a paid model.
func roomCost(id string) (float64, bool) {
	r := getChat(id)
	if r == nil {
		return 0, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.meta.CostUSD + r.ocCost, paid(r.meta.Model)
}

// costFrom notes where the run that has just begun starts from. Caller holds c.mu.
func (c *Chat) costFrom(t *Todo) {
	if cost, ok := roomCost(t.Room); ok {
		t.Runs[len(t.Runs)-1].CostFrom = cost
	}
}

// countCost puts down what the run under way has taken; before it's ended. Caller holds c.mu.
func (c *Chat) countCost(t *Todo) {
	n := len(t.Runs) - 1
	if n < 0 || t.Runs[n].Ended > 0 {
		return
	}
	if cost, ok := roomCost(t.Room); ok {
		t.Runs[n].Cost = max(0, cost-t.Runs[n].CostFrom)
	}
}

// cost is what all its runs have taken. Those done in one session with others count what the session took meanwhile.
func (t Todo) cost() float64 {
	sum := 0.0
	for _, r := range t.Runs {
		sum += r.Cost
	}
	return sum
}
