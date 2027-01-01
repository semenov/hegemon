package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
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
	emptyState(t)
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

// For all projects: seen from everywhere, a project's own wins, an agent doesn't take it from the others by the way.
func TestSharedSecrets(t *testing.T) {
	emptyState(t)
	root := t.TempDir()
	old := cfg
	cfg.ProjectsDir = root
	t.Cleanup(func() { cfg = old })
	shop, blog, outside := filepath.Join(root, "shop"), filepath.Join(root, "blog"), t.TempDir()
	os.Mkdir(shop, 0o755)
	os.Mkdir(blog, 0o755)
	call := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		status, resp := callAPI(rpcRequest{Method: method, Path: path, Body: mustJSON(body)})
		var m map[string]any
		json.Unmarshal(mustJSON(resp), &m)
		return status, m
	}
	status, m := call("POST", "/api/secrets", map[string]any{"value": " all-1234 \n", "name": "TOKEN"})
	if status != 200 || m["shared"] != true {
		t.Fatal(status, m)
	}
	all := m["id"].(string)
	for _, dir := range []string{shop, blog, outside} {
		if s, err := findSecret(dir, "TOKEN"); err != nil || s.Value != "all-1234" {
			t.Fatal(dir, s, err)
		}
	}
	if status, _ := call("POST", "/api/secrets", map[string]any{"value": "x", "name": "TOKEN"}); status != 409 {
		t.Fatal("the name is taken", status)
	}
	for _, bad := range []map[string]any{{"value": " "}, {"value": "x", "name": "a b"}, {"value": "x", "project": "none"}} {
		if status, _ := call("POST", "/api/secrets", bad); status < 400 {
			t.Fatal(bad, status)
		}
	}
	status, m = call("POST", "/api/secrets", map[string]any{"value": "shop-1234", "name": "TOKEN", "project": "shop"})
	if status != 200 || m["project"] != "shop" || m["shared"] != nil {
		t.Fatal(status, m)
	}
	own := m["id"].(string)
	if s, _ := findSecret(shop, "TOKEN"); s.Value != "shop-1234" {
		t.Fatal("the project's own wins", s)
	}
	if s, _ := findSecret(blog, "TOKEN"); s.Value != "all-1234" {
		t.Fatal("another project's", s)
	}
	// Moved and renamed.
	if status, _ := call("PATCH", "/api/secrets/"+own, map[string]any{"project": ""}); status != 409 {
		t.Fatal("moved over one with the name", status)
	}
	if status, m := call("PATCH", "/api/secrets/"+own, map[string]any{"project": "", "name": "SHOP"}); status != 200 || m["shared"] != true {
		t.Fatal(status, m)
	}
	if status, m := call("PATCH", "/api/secrets/"+own, map[string]any{"project": "blog"}); status != 200 || m["project"] != "blog" || m["name"] != "SHOP" {
		t.Fatal(status, m)
	}
	if _, err := findSecret(shop, "SHOP"); err == nil {
		t.Fatal("it's blog's now")
	}
	// The list has no values, one at a time has.
	_, list := callAPI(rpcRequest{Method: "GET", Path: "/api/secrets"})
	if s := string(mustJSON(list)); strings.Contains(s, "1234") || !strings.Contains(s, `"title":"blog"`) {
		t.Fatal(s)
	}
	if status, m := call("GET", "/api/secrets/"+all, nil); status != 200 || m["value"] != "all-1234" {
		t.Fatal(status, m)
	}
	for _, r := range []string{"GET /api/secrets", "POST /api/secrets", "GET /api/secrets/" + all, "PATCH /api/secrets/" + all, "DELETE /api/secrets/" + all} {
		if method, path, _ := strings.Cut(r, " "); webMay(method, path) {
			t.Fatal("a browser gets none of it:", r)
		}
	}
	// With a message: the second of two, and those of the chat over all projects.
	ids, err := addSecrets(shop, []string{"first", "second"}, 1)
	if err != nil || secretByID(ids[0]).shared() || !secretByID(ids[1]).shared() {
		t.Fatal(ids, err)
	}
	if ids, _ := addSecrets(root, []string{"third"}); !secretByID(ids[0]).shared() {
		t.Fatal("the general chat's are for all")
	}
	if n := secretsNote(ids[1:]); !strings.Contains(n, "for all my projects") {
		t.Fatal(n)
	}
	// By an agent, in a project's folder.
	t.Chdir(shop)
	if cmdSecret([]string{"rm", "TOKEN"}) == nil || cmdSecret([]string{"name", "TOKEN", "MINE"}) == nil || secretByID(all).Name != "TOKEN" {
		t.Fatal("an agent took it from all projects")
	}
	if err := cmdSecret([]string{"rm", "--shared", "TOKEN"}); err != nil || secretByID(all) != nil {
		t.Fatal(err)
	}
	if status, _ := call("DELETE", "/api/secrets/"+own, nil); status != 200 || secretByID(own) != nil {
		t.Fatal(status)
	}
	if status, _ := call("GET", "/api/secrets/"+own, nil); status != 404 {
		t.Fatal(status)
	}
}
