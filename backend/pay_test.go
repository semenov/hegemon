package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPayless(t *testing.T) {
	for _, x := range [][3]string{
		{"You've hit your usage limit. Upgrade to Pro (https://chatgpt.com/explore/pro), visit https://chatgpt.com/settings/usage to purchase more credits or try again at 3:05 PM.",
			"You've hit your usage limit.", "https://chatgpt.com/explore/pro"},
		{"You've hit your usage limit. Visit https://chatgpt.com/settings/usage to purchase more credits or try again later.", "You've hit your usage limit.", "https://chatgpt.com/settings/usage"},
		{"You've hit your session limit · resets 3pm\n/usage-credits to buy more", "You've hit your session limit · resets 3pm", ""},
		{"You've hit your session limit · /upgrade to increase your usage limit · resets 3pm", "You've hit your session limit · resets 3pm", ""},
		{"Upgrade to Max to go on", payLimitText, ""},
		{"Please upgrade Claude Code to the latest version. Run: npm i", "Please upgrade Claude Code to the latest version. Run: npm i", ""},
		{"The shop didn't answer.", "The shop didn't answer.", ""},
	} {
		if text, at := payless(x[0]); text != x[1] || at != x[2] {
			t.Errorf("%q: %q, %q", x[0], text, at)
		}
	}
	const at = "https://chatgpt.com/explore/pro"
	const over = "You've hit your usage limit. Upgrade to Pro (" + at + ")."
	w := (&Item{Kind: "turn", Error: over}).wire("")
	if w.Error != "You've hit your usage limit." || w.PayAt != at {
		t.Error(w.Error, w.PayAt)
	}
	if w := (Todo{Skipped: over, Failed: true}).wire(); w.PayAt != at {
		t.Error(w.Skipped, w.PayAt)
	}
	if w := (Todo{Skipped: "Buy the brass one?"}).wire(); w.Skipped != "Buy the brass one?" || w.PayAt != "" { // the agent asks: its own words
		t.Error(w.Skipped, w.PayAt)
	}
}

// None of the server's texts calls to pay or names a place for it, in either language.
func TestNoCallToPay(t *testing.T) {
	b, _ := os.ReadFile("russian.json")
	var all map[string]string
	if err := json.Unmarshal(b, &all); err != nil {
		t.Fatal(err)
	}
	for en, ru := range all {
		if payRe.MatchString(en) && !strings.HasPrefix(en, "There's no money left on OpenRouter: add") && !strings.HasPrefix(en, "The money on OpenRouter ran out, and this task's model is paid from there. Nothing is lost: add") {
			t.Error(en) // those two are in chats saved before Dec 31
		}
		for _, w := range []string{"пополни", "купи", "оплатите", "openrouter.ai"} {
			if strings.Contains(strings.ToLower(ru), w) {
				t.Error(ru)
			}
		}
	}
}
