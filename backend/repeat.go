package main

import (
	"encoding/json"
	"log"
	"sync"
	"time"
)

// An app whose connection broke before the answer came sends the request once more, under the same key: what was asked is done once,
// and the second time gets the first one's answer, waiting for it if it isn't there yet. Since API 3; those that said 2 (0.1.0 too)
// promised it and did everything twice.
//
// Kept in memory only. So the welcome names this very start of the server (serverRun), and an app doesn't repeat to another one, but for
// what can't be done twice anyway: a client_id is looked for in the saved chats (ios: RelayConnection.harmless).

const keepAnswers = 10 * time.Minute // longer than the app waits for any answer

var serverRun = newUUID()

type keptAnswer struct {
	done   chan struct{} // closed once it's there
	status int
	body   json.RawMessage
	at     time.Time // when it was
}

var keptAnswers = struct {
	sync.Mutex
	by    map[string]*keptAnswer // device's key + request's key
	swept time.Time
}{by: map[string]*keptAnswer{}}

// answerOnce is callAPI for a request that may come twice.
func answerOnce(req rpcRequest, call func(rpcRequest) (int, any)) (status int, body any) {
	if req.Key == "" || req.Method == "GET" {
		return call(req)
	}
	key := string(req.from) + req.Key
	keptAnswers.Lock()
	if time.Since(keptAnswers.swept) > time.Minute {
		keptAnswers.swept = time.Now()
		for k, a := range keptAnswers.by {
			if !a.at.IsZero() && time.Since(a.at) > keepAnswers {
				delete(keptAnswers.by, k)
			}
		}
	}
	a := keptAnswers.by[key]
	if a != nil {
		keptAnswers.Unlock()
		log.Printf("api: %s %s came again: the same answer", req.Method, req.Path)
		<-a.done
		return a.status, a.body
	}
	a = &keptAnswer{done: make(chan struct{})}
	keptAnswers.by[key] = a
	keptAnswers.Unlock()

	status, body = call(req)
	raw, _ := json.Marshal(body)
	keptAnswers.Lock()
	a.status, a.body, a.at = status, raw, time.Now()
	keptAnswers.Unlock()
	close(a.done)
	return status, a.body
}
