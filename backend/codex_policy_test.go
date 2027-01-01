package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The setting replaces the standard rules, so those have to be in what's given, whole.
func TestCodexPolicy(t *testing.T) {
	emptyState(t)
	c := testChat(t, newUUID())
	c.meta.Engine, c.meta.Model = engineCodex, "cx:gpt-5.6-sol"
	got, _ := c.cxThread()["config"].(map[string]any)["auto_review.policy"].(string)
	if !strings.HasPrefix(got, strings.TrimSpace(cxPolicyStandard)) || !strings.HasSuffix(got, cxPolicyOurs) {
		t.Fatalf("the reviewer's rules: %s", clip(got, 300))
	}
	for _, s := range []string{"### Data Exfiltration", "### Credential Probing", "### Persistent Security Weakening", "### Destructive Actions", "### Low-Risk Actions"} {
		if !strings.Contains(cxPolicyStandard, s) {
			t.Errorf("the standard rules have lost %q", s)
		}
	}
}

func TestCodexPolicyStandard(t *testing.T) {
	if os.Getenv("LUNOKOD_CODEX") == "" {
		t.Skip("LUNOKOD_CODEX=1 runs it")
	}
	bin, err := filepath.EvalSymlinks(codexBin())
	if err != nil {
		t.Skip("no Codex here")
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(strings.TrimSpace(cxPolicyStandard))) {
		t.Errorf("%s has other standard rules for its reviewer than codex_policy.md: take the new text (codex_policy.go)", bin)
	}
}

// The user's own rules for the reviewer stay.
func TestCodexOwnPolicy(t *testing.T) {
	if os.Getenv("LUNOKOD_CODEX") == "" {
		t.Skip("LUNOKOD_CODEX=1 runs it")
	}
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	for _, own := range []bool{false, true} {
		if own {
			os.WriteFile(filepath.Join(home, "config.toml"), []byte("[auto_review]\npolicy = \"Mine.\"\n"), 0o600)
		}
		s, err := cxSpawn(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.ownPolicy(home); got != own {
			t.Errorf("the user's own rules: %v, want %v", got, own)
		}
		s.stop()
		<-s.gone
	}
}
