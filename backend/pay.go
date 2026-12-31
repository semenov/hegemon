package main

import (
	"regexp"
	"strings"
)

// Apple lets no app call to pay past the App Store (rules 3.1.1 and 3.1.3), and the server's texts are the same for all: so none of them
// says to buy or names a place for it. The place goes apart, `pay`, which only the app for the Mac shows, since it isn't from the store.

var (
	// The agents' own words: "Upgrade to Pro (https://chatgpt.com/explore/pro), visit … to purchase more credits", "/usage-credits to buy more".
	payRe     = regexp.MustCompile(`(?i)/upgrade\b|\bupgrade to (chatgpt |claude )?(go|plus|pro|max|team|business)\b|\bupgrade your\b|\bpurchase\b|\bbuy\b|\btop up\b|\badd (more )?(credits|funds)\b|/(usage-credits|extra-usage)\b|/(pricing|billing)\b`)
	payPartRe = regexp.MustCompile(`[.!] +|\s*\n+\s*| +· +`)
	payURLRe  = regexp.MustCompile(`https://[^\s)>\]]+`)
)

// payless is why an answer or a task broke off without the call to pay, and where to pay, if that's known.
func payless(why string) (text, at string) {
	if !payRe.MatchString(why) {
		return why, ""
	}
	keep := func(part string) {
		if !payRe.MatchString(part) {
			text += part
		} else if at == "" {
			at = strings.TrimRight(payURLRe.FindString(part), ".,;")
		}
	}
	from := 0
	for _, m := range payPartRe.FindAllStringIndex(why, -1) {
		keep(why[from:m[1]]) // with what parts it from the next one
		from = m[1]
	}
	keep(why[from:])
	if text = strings.TrimRight(text, " ·\n"); text == "" {
		text = payLimitText
	}
	return text, at
}

const payLimitText = "The agent's limit is used up"
