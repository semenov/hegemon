package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactor(t *testing.T) {
	const key = "123456:AAE-x/y+z&q"
	in := "a " + key + " b " + base64.StdEncoding.EncodeToString([]byte(key)) + " 123456:AAE-x/ 123456:AAE%2Dx 123456%3AAAE-x%2Fy%2Bz%26q end 1234"
	want := "a ••• b ••• 123456:AAE-x/ 123456:AAE%2Dx ••• end 1234"
	for size := 1; size <= len(in); size++ {
		var b bytes.Buffer
		r := newRedactor(&b, []string{key})
		for i := 0; i < len(in); i += size {
			r.Write([]byte(in[i:min(i+size, len(in))]))
		}
		r.flush()
		if b.String() != want {
			t.Fatalf("in pieces of %d: %q", size, b.String())
		}
	}
	pem := "-----BEGIN KEY-----\nMIIEvQIBADANBgkqhkiG\nabcdefghijklmnopqrst\n-----END KEY-----"
	var b bytes.Buffer
	r := newRedactor(&b, []string{pem})
	r.Write([]byte("line: MIIEvQIBADANBgkqhkiG\n"))
	r.flush()
	if b.String() != "line: •••\n" {
		t.Fatalf("a line of a key: %q", b.String())
	}
}

func TestSecrets(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	defer func() { stateDir = old }()
	proj, other := t.TempDir(), t.TempDir()
	ids, err := addSecrets(proj, []string{" tok-one-1234\n", "tok two 'q' $x"})
	if err != nil || len(ids) != 2 {
		t.Fatal(ids, err)
	}
	if st, _ := os.Stat(secretPath(ids[0])); st.Mode().Perm() != 0o600 {
		t.Fatal("mode", st.Mode())
	}
	if _, err := addSecrets(proj, []string{"ok-value", " "}); err == nil || len(allSecrets()) != 2 {
		t.Fatal("an empty secret must take the whole message's back")
	}
	a, _ := findSecret(other, ids[0]) // by ID from anywhere
	b, _ := findSecret(proj, ids[1])
	if err := nameSecret(a, "TOKEN", false); err != nil {
		t.Fatal(err)
	}
	if err := nameSecret(b, "TOKEN", false); err == nil {
		t.Fatal("a taken name")
	}
	if err := nameSecret(b, "bad-name", false); err == nil {
		t.Fatal("a bad name")
	}
	if err := nameSecret(b, "SECOND", false); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(proj, "sub")
	os.Mkdir(sub, 0o755)
	if s, err := findSecret(sub, "TOKEN"); err != nil || s.Value != "tok-one-1234" {
		t.Fatal(s, err)
	}
	if _, err := findSecret(other, "TOKEN"); err == nil {
		t.Fatal("another project's secret by name")
	}

	// An env file: refused where git would take it, else one line, replaced the second time.
	env := filepath.Join(proj, ".env")
	exec.Command("git", "init", "-q", proj).Run()
	if err := writeSecret(env, "TOKEN", "x", false); err == nil {
		t.Fatal("git doesn't ignore .env")
	}
	os.WriteFile(filepath.Join(proj, ".gitignore"), []byte(".env\n"), 0o644)
	os.WriteFile(env, []byte("A=1\nTOKEN=old\n"), 0o644)
	for _, s := range []*secret{a, b} {
		if err := writeSecret(env, s.Name, s.Value, false); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := os.ReadFile(env); string(got) != "A=1\nTOKEN=tok-one-1234\nSECOND=\"tok two 'q' \\$x\"\n" {
		t.Fatalf("%q", got)
	}
	if out, err := exec.Command("sh", "-c", ". "+env+"; printf %s \"$SECOND\"").Output(); err != nil || string(out) != b.Value {
		t.Fatalf("read back %q %v", out, err)
	}

	// The folder renamed: the secrets go with it.
	to := proj + "-renamed"
	from := realPath(proj)
	os.Rename(proj, to)
	defer os.RemoveAll(to)
	moveSecrets(from, realPath(to))
	if _, err := findSecret(to, "TOKEN"); err != nil {
		t.Fatal(err)
	}
	if n := secretsNote(ids); strings.Contains(n, "tok-one") || !strings.Contains(n, ids[1]) {
		t.Fatal(n)
	}
}
