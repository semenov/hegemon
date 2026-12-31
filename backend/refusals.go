package main

// What went wrong, for the app: beside each error's sentence, which is for the person, a word it can go by. A sentence may be put
// better at any time, a code never changes its meaning (docs/protocol.md, Errors). A code of its own is for what an app does something about;
// everything else has the general one of its status. Until Dec 31 there were none, and the app went by the first words of three sentences: those
// (errOldApp, "not paired", "no such call: ") stay as they are for as long as such apps are about.
const (
	// Of a request
	whyUnknownCall = "unknown_call" // this server is from before it
	whyBusy        = "busy"         // the agent is at work on it: stop it, or later
	whyBadRequest  = "bad_request"
	whyForbidden   = "forbidden"
	whyNotFound    = "not_found"
	whyRefused     = "refused"      // not now, or not here
	whyOver        = "over"         // the question was answered or taken back before this answer came (note_answer.go)
	whyNoConsent   = "no_consent"   // words for an agent the phone's user hasn't agreed to (note_answer.go)
	whyRead        = "already_read" // the agent has the message, so it isn't taken back (take_back.go)
	whyTooBig      = "too_big"
	whyFailed      = "failed"   // something broke here, or what it needs doesn't answer
	whyNoModel     = "no_model" // the computer has no speech model: offer to load it (hearing.go)

	// Of a connection
	whyNotPaired = "not_paired"
	whyOldApp    = "app_too_old"
	whyPairing   = "pairing_over"  // the link's secret is used up, or older than ten minutes
	whyDigits    = "wrong_digits"  // or no longer good
	whyHandshake = "bad_handshake" // what this server can't read, keys and messages that don't open too
)

func coded(code string, body map[string]string) map[string]string {
	body["code"] = code
	return body
}

// withCode gives an error that has no code of its own the general one.
func withCode(status int, body any) any {
	m, ok := body.(map[string]string)
	if status < 400 || !ok || m["error"] == "" || m["code"] != "" {
		return body
	}
	code := whyFailed
	switch status {
	case 400:
		code = whyBadRequest
	case 403:
		code = whyForbidden
	case 404:
		code = whyNotFound
	case 409:
		code = whyRefused
	case 413:
		code = whyTooBig
	}
	return map[string]string{"error": m["error"], "code": code}
}

// signedOutAgent: the agent that an answer or a task broke off for, since it's signed out; "" for any other trouble. The app puts the sign-in there.
func signedOutAgent(why string) string {
	switch why {
	case claudeSignedOut, claudeTaskSignedOut:
		return agentClaude
	case cxSignedOut, cxTaskSignedOut:
		return engineCodex
	case goSignedOut, goTaskSignedOut:
		return engineOpenCode
	case agSignedOut, agTaskSignedOut:
		return engineAntigravity
	}
	return ""
}
