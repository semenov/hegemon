package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// What recognizes speech on the computer (hearing.go) isn't in our program: 290 MB that most never need. It comes when somebody says yes to it
// in the app, from the same place on the relay as the apps' own model (dictation_phone.go), and is taken only with the sums below, which come
// with the server's signed release. Made and measured by tools/hear.sh; what's under a name never changes, a new version is a new name.

type hearFile struct {
	path string // on the relay, and in hearingDir
	size int64
	sha  string
}

const (
	hearModel = "gigaam-v4-rnnt-640-int8"
	hearProg  = "hear-1"
)

var hearModelFiles = []hearFile{
	{"gigaam-v4-rnnt-640-int8/LICENSE", 1061, "d02ed0afc408cb4ed5eb34b233096ad8c3db8b6751cd9385276a6725dbf92925"},
	{"gigaam-v4-rnnt-640-int8/tokens.e2e.txt", 9982, "4af4f59269ff664ea6a55838b12fa0cb5e07bd5e019202b4d38b3fbc9275e923"},
	{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_e2e_decoder.onnx", 4599971, "9d670e5d65660991c9b4bc634ebbbb1833b7ae2e591bcdf02b64087742fc9012"},
	{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_e2e_joint.onnx", 2712939, "2562c6928dddd340910e8fec75094417d7cbadea7dcea7d4df99892397a19cff"},
	{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_stream_frontend.onnx", 3228803, "ace0f495c4f57cf8c09e1c961e7b811693b26066627bd7e2dddb46548fe2a570"},
	{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_stream_step.int8.onnx", 241144602, "c0eb2185b884ceaef5f0ab79d01f6032591577f1aabbf04b85e7e157436ed69c"},
}

var hearProgFiles = map[string][]hearFile{
	"darwin-amd64": {
		{"hear-1/darwin-amd64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-1/darwin-amd64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-1/darwin-amd64/hear", 2832544, "ce695ccf3c3887934182c03de2cb111c22045909f2bb80eb878e4115dfe3da25"},
		{"hear-1/darwin-amd64/libonnxruntime.dylib", 39742608, "8c9c78de65ea3786f987c0d980e9c1b13a3a5fbc6b3e2965ba05b450e6e4c054"},
	},
	"darwin-arm64": {
		{"hear-1/darwin-arm64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-1/darwin-arm64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-1/darwin-arm64/hear", 2714546, "78e5b3486af847ea83a76fa52d4e32d28a3937beb7f732f679fa1e28bd45c2e0"},
		{"hear-1/darwin-arm64/libonnxruntime.dylib", 35138784, "d306d2bc768540766c7ed8a1e0ff05d2870c77a934ebeee4a7bafa1b732ef299"},
	},
	"linux-amd64": {
		{"hear-1/linux-amd64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-1/linux-amd64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-1/linux-amd64/hear", 2773219, "cb772e831acb7c35c80aa9015447636e9fb7c299c371e1cd64e8375b1069548c"},
		{"hear-1/linux-amd64/libonnxruntime.so", 22326072, "13ab8084954fa4a47c777880180b90810d6020f021441395712b48a75b74c68b"},
	},
	"linux-arm64": {
		{"hear-1/linux-arm64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-1/linux-arm64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-1/linux-arm64/hear", 2687203, "322b98874dcc9e36c1b953352f82c7a086f39199c1dc767ec421cd05ca25336d"},
		{"hear-1/linux-arm64/libonnxruntime.so", 18693384, "648ffa64fbe027ae27139109410900cf776a030dec2dbbac51053318cc44c286"},
	},
}

func hearSystem() string { return runtime.GOOS + "-" + runtime.GOARCH }

func hearFiles() []hearFile {
	return append(append([]hearFile(nil), hearModelFiles...), hearProgFiles[hearSystem()]...)
}

func hearSize(files []hearFile) (n int64) {
	for _, f := range files {
		n += f.size
	}
	return
}

// hearingDir is this server's own; a scratch server takes the real one's files if they are there (installed).
func hearingDir() string { return cmp.Or(hearingAt, filepath.Join(stateDir, "hearing")) }

var hearingAt = os.Getenv("TOWER_HEARING") // another folder and nothing but it, in tests

func hearPath(f string) string {
	if hearingAt != "" {
		return filepath.Join(hearingAt, filepath.FromSlash(f))
	}
	return installed(append([]string{"hearing"}, strings.Split(f, "/")...)...)
}

// hearHere: every file is there. The sums were checked as they came, here only the sizes.
func hearHere() bool {
	for _, f := range hearFiles() {
		if fi, err := os.Stat(hearPath(f.path)); err != nil || fi.Size() != f.size {
			return false
		}
	}
	return len(hearProgFiles[hearSystem()]) > 0
}

// ---- loading ----

var hearLoad struct {
	sync.Mutex
	state  string // "": none goes on; "loading", "preparing", "failed"
	done   int64
	why    string
	cancel context.CancelFunc
	turn   int // which load it is
}

// loadHearing starts loading what's missing, in the background; what came before stays.
func loadHearing() (int, any) {
	if why := hearCannot(); why != "" {
		return 409, errBody(why)
	}
	hearLoad.Lock()
	defer hearLoad.Unlock()
	if hearLoad.state == "loading" || hearLoad.state == "preparing" || hearLoad.state == "" && hearHere() {
		return 200, map[string]bool{"ok": true}
	}
	if free, err := freeRoom(stateDir); err == nil && free < hearSize(hearFiles())+500<<20 {
		return 409, errBody(fmt.Sprintf("Not enough space on the computer's disk: %d MB is needed", hearSize(hearFiles())/1e6+500))
	}
	ctx, cancel := context.WithCancel(context.Background())
	hearLoad.turn++
	turn := hearLoad.turn
	hearLoad.state, hearLoad.done, hearLoad.why, hearLoad.cancel = "loading", 0, "", cancel
	go func() {
		defer cancel()
		start := time.Now()
		err := fetchHearing(ctx, func(n int64) {
			hearLoad.Lock()
			if hearLoad.turn == turn {
				hearLoad.done = n
			}
			hearLoad.Unlock()
		})
		if err == nil {
			hearLoad.Lock()
			if hearLoad.turn == turn {
				hearLoad.state = "preparing"
			}
			hearLoad.Unlock()
			log.Printf("hearing: the model came in %s", time.Since(start).Round(time.Second))
			_, err = ensureHear() // it says here whether this computer manages
		}
		hearLoad.Lock()
		defer hearLoad.Unlock()
		if hearLoad.turn != turn {
			return
		}
		hearLoad.state = ""
		if err != nil {
			log.Printf("hearing: the model: %v", err)
			hearLoad.state, hearLoad.why = "failed", err.Error()
		}
	}()
	return 200, map[string]bool{"ok": true}
}

// fetchHearing brings every file that isn't there, each one going on from where it broke off.
func fetchHearing(ctx context.Context, told func(int64)) error {
	var before int64
	for _, f := range hearFiles() {
		if fi, err := os.Stat(hearPath(f.path)); err == nil && fi.Size() == f.size {
			before += f.size
			told(before)
			continue
		}
		for tries, had := 0, int64(-1); ; {
			n, err := fetchHearFile(ctx, f, func(n int64) { told(before + n) })
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if tries++; n > had {
				tries, had = 1, n
			}
			log.Printf("hearing: %s at %d of %d: %v", f.path, n, f.size, err)
			if tries >= 6 {
				return errors.New("The download broke off. What's here already stays")
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(tries*tries) * time.Second):
			}
		}
		before += f.size
	}
	// Those of another version.
	keep := map[string]bool{hearModel: true, hearProg: true}
	old, _ := os.ReadDir(hearingDir())
	for _, e := range old {
		if !keep[e.Name()] {
			os.RemoveAll(filepath.Join(hearingDir(), e.Name()))
		}
	}
	return nil
}

var hearClient = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 30 * time.Second, TLSHandshakeTimeout: 15 * time.Second}}

// fetchHearFile says how much of it is here, also when it broke off.
func fetchHearFile(ctx context.Context, f hearFile, told func(int64)) (int64, error) {
	to := filepath.Join(hearingDir(), filepath.FromSlash(f.path))
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return 0, err
	}
	out, err := os.OpenFile(to+".part", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	sum := sha256.New()
	have, err := io.Copy(sum, out)
	if err != nil {
		return 0, err
	}
	if have < f.size {
		status, m := phoneModel()
		addr, _ := m.(map[string]string)
		if status != 200 {
			return have, fmt.Errorf("no token: %s", addr["error"])
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, "GET", addr["url"]+f.path, nil)
		if err != nil {
			return have, err
		}
		req.Header.Set("Authorization", "Bearer "+addr["token"])
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		resp, err := hearClient.Do(req)
		if err != nil {
			return have, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 && resp.StatusCode != 206 || resp.StatusCode == 200 && have > 0 {
			return have, fmt.Errorf("the relay says %s", resp.Status)
		}
		quiet := time.AfterFunc(time.Minute, cancel) // a connection that died without a word
		defer quiet.Stop()
		buf := make([]byte, 256<<10)
		for have < f.size {
			n, err := resp.Body.Read(buf)
			if n = int(min(int64(n), f.size-have)); n > 0 {
				quiet.Reset(time.Minute)
				if _, err := out.Write(buf[:n]); err != nil {
					return have, err
				}
				sum.Write(buf[:n])
				have += int64(n)
				told(have)
			}
			if err != nil && have < f.size {
				return have, err
			}
		}
	}
	if have != f.size || hex.EncodeToString(sum.Sum(nil)) != f.sha {
		os.Remove(to + ".part")
		return 0, errors.New("the downloaded file is damaged")
	}
	if strings.HasSuffix(f.path, "/hear") {
		out.Chmod(0o700)
	}
	if err := errors.Join(out.Sync(), out.Close()); err != nil {
		return have, err
	}
	return have, os.Rename(to+".part", to)
}

// dropHearing stops a load, or removes the model.
func dropHearing() (int, any) {
	hearLoad.Lock()
	hearLoad.turn++
	if hearLoad.cancel != nil {
		hearLoad.cancel()
	}
	loading := hearLoad.state == "loading"
	hearLoad.state, hearLoad.why = "", ""
	hearLoad.Unlock()
	if loading { // what came stays for the next time
		return 200, map[string]bool{"ok": true}
	}
	stopHear("removed")
	if err := os.RemoveAll(hearingDir()); err != nil {
		return 500, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true}
}
