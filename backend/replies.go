package main

import "strings"

// Quick replies (the user asked, Dec 18): Claude often ends an answer with a question that
// takes a short answer, which then has to be typed on the phone. Told to (repliesPrompt), it
// lists such answers in a ```replies block at the very end; the apps hide the block and show
// its lines as buttons under the last answer, and a tap sends that line.

const repliesPrompt = `The user reads your answers in Hegemon, a chat app on their phone, where typing is slow. When your message ends with a question the user would answer briefly (yes or no, pick one of a few options, go ahead or wait), or with a request to do something and tell you when it's done or what happened (install it and try, tap the button and let me know), add at the very end of the message a fenced code block with the language "replies", one possible reply per line: 2 to 4 lines, each under 40 characters, written in the user's language and as the user would say it (for example "Yes, restart it", "No, keep it as is"; for a request "Done", "It works", "Still broken"). The app shows these lines as buttons; the user can still type something else. Put that question or request last, as the message's final paragraph right before the block: no remark, suggestion or next step after it (the app sets the last paragraph apart as the question). Leave the block out when you ask nothing, or when the question needs a real explanation. At most one such block per message, and nothing after it.`

// splitReplies takes a trailing ```replies block off an answer: the text without it, and its
// lines. An unclosed block at the end (still streaming) goes too.
func splitReplies(text string) (string, []string) {
	i := strings.LastIndex(text, "```replies")
	if i < 0 || (i > 0 && text[i-1] != '\n') {
		return text, nil
	}
	rest := text[i+len("```replies"):]
	if end := strings.Index(rest, "```"); end >= 0 {
		if strings.TrimSpace(rest[end+3:]) != "" {
			return text, nil // something after it: not ours
		}
		rest = rest[:end]
	}
	var out []string
	for _, l := range strings.Split(rest, "\n") {
		if l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*•")); l != "" {
			out = append(out, l)
		}
	}
	return strings.TrimRight(text[:i], " \n"), out
}
