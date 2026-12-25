package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// What is left on the OpenRouter account: OpenCode chats show it where Claude's show the
// 5-hour limit (the user asked). From /api/v1/credits (bought and spent in all) and /api/v1/key
// (this key's spending today, this week, this month); asked at startup, every 10 minutes, and a
// few seconds after an OpenCode turn ends (its usage lags a little).
type balanceInfo struct {
	Total float64 `json:"total"` // credits bought
	Used  float64 `json:"used"`
	Today float64 `json:"today"`
	Week  float64 `json:"week"`
	Month float64 `json:"month"`
	At    int64   `json:"at"`
}

var (
	balanceMu  sync.Mutex
	balance    *balanceInfo
	balanceDue *time.Timer
)

func currentBalance() *balanceInfo {
	balanceMu.Lock()
	defer balanceMu.Unlock()
	return balance
}

func watchBalance() {
	for {
		if openrouterKey() != "" { // it may come later
			refreshBalance()
		}
		time.Sleep(10 * time.Minute)
	}
}

var balanceAfter = 5 * time.Second // never in the tests (TestMain)

// balanceSoon asks again shortly, once however many turns end meanwhile.
func balanceSoon() {
	balanceMu.Lock()
	defer balanceMu.Unlock()
	if balanceDue != nil {
		balanceDue.Stop()
	}
	balanceDue = time.AfterFunc(balanceAfter, refreshBalance)
}

func refreshBalance() {
	var credits struct {
		Data struct {
			TotalCredits float64 `json:"total_credits"`
			TotalUsage   float64 `json:"total_usage"`
		} `json:"data"`
	}
	var key struct {
		Data struct {
			UsageDaily   float64 `json:"usage_daily"`
			UsageWeekly  float64 `json:"usage_weekly"`
			UsageMonthly float64 `json:"usage_monthly"`
		} `json:"data"`
	}
	if err := openrouterGet("credits", &credits); err != nil {
		log.Printf("openrouter balance: %v", err)
		return
	}
	openrouterGet("key", &key) // only the breakdown; the balance stands without it
	b := &balanceInfo{
		Total: credits.Data.TotalCredits, Used: credits.Data.TotalUsage,
		Today: key.Data.UsageDaily, Week: key.Data.UsageWeekly, Month: key.Data.UsageMonthly,
		At: time.Now().Unix(),
	}
	balanceMu.Lock()
	changed := balance == nil || balance.Total != b.Total || balance.Used != b.Used || balance.Today != b.Today
	balance = b
	balanceMu.Unlock()
	if changed {
		listChanged()
	}
}

func openrouterGet(path string, out any) error {
	req, _ := http.NewRequest("GET", openrouterURL()+path, nil)
	req.Header.Set("Authorization", "Bearer "+openrouterKey())
	client := http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return &httpError{resp.StatusCode}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type httpError struct{ code int }

func (e *httpError) Error() string { return "HTTP " + http.StatusText(e.code) }
