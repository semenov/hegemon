package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"math/big"
	"strings"
	"testing"
)

func TestPushPreview(t *testing.T) {
	md := "## Done\n\nI fixed **the bug** in `main.go` ([details](/tmp/x.md)).\n\n```go\nx := 1\n```\n\n- one\n- two\n\n| a | b |\n|---|---|\n"
	want := "Done\nI fixed the bug in main.go (details).\nx := 1\n• one\n• two"
	if got := pushPreview(md); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestAPNsToken(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	s := &apnsSender{key: k, keyID: "ABC123", team: "TEAM"}
	jwt, err := s.token()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatal(jwt)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if len(sig) != 64 || !ecdsa.Verify(&k.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("bad signature")
	}
	if again, _ := s.token(); again != jwt {
		t.Fatal("token not reused")
	}
}
