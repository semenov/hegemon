// The key that releases of Lunokod are signed with, and a release's list of files (docs/release.md). tools/release.sh runs it.
//
//	release key <file>                                  makes the key if there's none, prints its public half
//	release sign <file> <list>                          signs a list made elsewhere (tools/linux-release.py): <list>.sig
//	release list <file> <version> <date> <commit> <dir>  writes release.txt with the sums of the .gz files in dir, and release.txt.sig
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func key(path string, make bool) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && make {
		seed := [ed25519.SeedSize]byte{}
		rand.Read(seed[:])
		data = []byte(base64.StdEncoding.EncodeToString(seed[:]) + "\n")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(data); err == nil {
			err = f.Close()
		}
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s isn't a release key", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func sign(k ed25519.PrivateKey, text []byte, path string) error {
	return os.WriteFile(path+".sig", []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(k, text))+"\n"), 0o644)
}

func run(a []string) error {
	switch {
	case len(a) == 2 && a[0] == "key":
		k, err := key(a[1], true)
		if err == nil {
			fmt.Println(base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey)))
		}
		return err
	case len(a) == 3 && a[0] == "sign":
		k, err := key(a[1], false)
		if err != nil {
			return err
		}
		text, err := os.ReadFile(a[2])
		if err != nil {
			return err
		}
		return sign(k, text, a[2])
	case len(a) == 6 && a[0] == "list":
		k, err := key(a[1], false)
		if err != nil {
			return err
		}
		dir := a[5]
		// The old name, for versions up to 0.1.2: they take no other (parseRelease in backend/release.go, docs/renaming.md)
		text := fmt.Sprintf("hegemon %s %s %s\n", a[2], a[3], a[4])
		files, _ := filepath.Glob(filepath.Join(dir, "*.gz"))
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			text += fmt.Sprintf("%x  %s\n", sha256.Sum256(data), filepath.Base(f))
		}
		if err := os.WriteFile(filepath.Join(dir, "release.txt"), []byte(text), 0o644); err != nil {
			return err
		}
		return sign(k, []byte(text), filepath.Join(dir, "release.txt"))
	}
	return errors.New("release key <file> | release sign <key> <list> | release list <key> <version> <date> <commit> <dir>")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}
