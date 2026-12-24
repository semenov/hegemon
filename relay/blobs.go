package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Files the phone sends the Mac don't fit the relay's 4 MB frames, so they go around them: the
// phone encrypts a file with a key only the Mac gets (inside the end-to-end channel), uploads it
// here, and the Mac fetches it and deletes it. The relay keeps ciphertext for an hour at most.
//
// Every call carries a token the Mac signed: which Mac, its key (whose hash is the Mac's ID, as
// when it signs in), the blob, the operation, the most bytes it may hold and when it expires.
// The phone gets a "put" token from the Mac for each file.

const (
	maxBlob    = 200 << 20
	maxStored  = 2 << 30
	maxOfMac   = 600 << 20 // of it for one computer
	blobTTL    = time.Hour
	tokenSlack = time.Minute
	blobCtx    = "tower-blob-v1"
)

var blobIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

type blobToken struct {
	Mac  string `json:"mac"`
	Key  string `json:"key"`  // the Mac's Ed25519 public key, base64
	Blob string `json:"blob"` // 32 hex digits
	Op   string `json:"op"`   // put | get | del
	Size int64  `json:"size,omitempty"`
	Exp  int64  `json:"exp"` // unix seconds
}

// openToken reads "Authorization: Bearer <payload>.<signature>" (both base64url) into t and checks the
// signature and the time; signer gives who signed it and until when it's good, out of t.
func openToken(r *http.Request, context string, t any, signer func() (mac, key string, exp int64)) error {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return errors.New("no token")
	}
	p64, s64, ok := strings.Cut(raw, ".")
	if !ok {
		return errors.New("bad token")
	}
	payload, err1 := base64.RawURLEncoding.DecodeString(p64)
	sig, err2 := base64.RawURLEncoding.DecodeString(s64)
	if err1 != nil || err2 != nil || json.Unmarshal(payload, t) != nil {
		return errors.New("bad token")
	}
	mac, key64, exp := signer()
	key, _ := base64.StdEncoding.DecodeString(key64)
	if len(key) != ed25519.PublicKeySize || macID(key) != mac ||
		!ed25519.Verify(key, append([]byte(context), payload...), sig) {
		return errors.New("bad signature")
	}
	if time.Unix(exp, 0).Before(time.Now().Add(-tokenSlack)) {
		return errors.New("token expired")
	}
	return nil
}

func checkToken(r *http.Request, blob, op string) (*blobToken, error) {
	var t blobToken
	if err := openToken(r, blobCtx, &t, func() (string, string, int64) { return t.Mac, t.Key, t.Exp }); err != nil {
		return nil, err
	}
	if t.Blob != blob || t.Op != op {
		return nil, errors.New("token is for another call")
	}
	return &t, nil
}

type blobStore struct {
	dir string
	mu  sync.Mutex
	// Room promised to uploads that are on their way, by computer.
	held map[string]int64
}

func openBlobs(dataDir string) (*blobStore, error) {
	dir := filepath.Join(dataDir, "blobs")
	return &blobStore{dir: dir, held: map[string]int64{}}, os.MkdirAll(dir, 0o700)
}

// A blob lives in <dir>/<mac>/<blob>, so a token for one Mac can't reach another's.
func (b *blobStore) path(t *blobToken) string { return filepath.Join(b.dir, t.Mac, t.Blob) }

func (b *blobStore) usage() (n int, size int64) {
	filepath.WalkDir(b.dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n++
				size += info.Size()
			}
		}
		return nil
	})
	return
}

// hold promises room for an upload, unless there's none left for all or for this computer.
func (b *blobStore) hold(mac string, size int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	all, mine := size, size+b.held[mac]
	for _, n := range b.held {
		all += n
	}
	filepath.WalkDir(b.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, ".part") { // those are among the promised
			return nil
		}
		if info, err := d.Info(); err == nil {
			all += info.Size()
			if filepath.Base(filepath.Dir(p)) == mac {
				mine += info.Size()
			}
		}
		return nil
	})
	if all > maxStored || mine > maxOfMac {
		return false
	}
	b.held[mac] += size
	return true
}

func (b *blobStore) letGo(mac string, size int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.held[mac] -= size; b.held[mac] <= 0 {
		delete(b.held, mac)
	}
}

func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (b *blobStore) put(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !blobIDRe.MatchString(id) {
		fail(w, http.StatusBadRequest, errors.New("bad id"))
		return
	}
	t, err := checkToken(r, id, "put")
	if err != nil {
		fail(w, http.StatusForbidden, err)
		return
	}
	if t.Size <= 0 || t.Size > maxBlob {
		fail(w, http.StatusRequestEntityTooLarge, errors.New("too large"))
		return
	}
	if !b.hold(t.Mac, t.Size) {
		fail(w, http.StatusInsufficientStorage, errors.New("the relay is full, try again later"))
		return
	}
	defer b.letGo(t.Mac, t.Size)
	dst := b.path(t)
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	// Once only: neither an upload in progress nor a finished one is replaced.
	f, err := os.OpenFile(dst+".part", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err == nil {
		if _, serr := os.Lstat(dst); serr == nil {
			f.Close()
			os.Remove(dst + ".part")
			err = os.ErrExist
		}
	}
	if err != nil {
		fail(w, http.StatusConflict, errors.New("already uploading or uploaded"))
		return
	}
	n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, t.Size))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dst + ".part")
		fail(w, http.StatusBadRequest, err)
		return
	}
	if err := os.Rename(dst+".part", dst); err != nil {
		os.Remove(dst + ".part")
		fail(w, http.StatusInternalServerError, err)
		return
	}
	log.Printf("blob %s… from mac %s…: %d bytes", id[:8], t.Mac[:8], n)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{"size": n})
}

func (b *blobStore) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := checkToken(r, id, "get")
	if err != nil {
		fail(w, http.StatusForbidden, err)
		return
	}
	f, err := os.Open(b.path(t))
	if err != nil {
		fail(w, http.StatusNotFound, errors.New("no such file (they are kept for an hour)"))
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	if info, err := f.Stat(); err == nil {
		http.ServeContent(w, r, "", info.ModTime(), f)
	}
}

func (b *blobStore) del(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := checkToken(r, id, "del")
	if err != nil {
		fail(w, http.StatusForbidden, err)
		return
	}
	os.Remove(b.path(t))
	w.WriteHeader(http.StatusNoContent)
}

// sweep deletes what nobody fetched within the hour, and uploads that never finished.
func (b *blobStore) sweep() {
	for {
		cutoff := time.Now().Add(-blobTTL)
		filepath.WalkDir(b.dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, err := d.Info(); err == nil && info.ModTime().Before(cutoff) {
				os.Remove(p)
			}
			return nil
		})
		time.Sleep(5 * time.Minute)
	}
}
