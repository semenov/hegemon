package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// What recognizes speech on the computer (hearing.go) isn't in our program: 40 MB of a program and 260 to 820 of a model, which most never need.
// It comes when somebody says yes to it in the app, from the same place on the relay as the apps' own model (dictation_phone.go), and is taken
// only with the sums below, which come with the server's signed release. Made and measured by tools/hear.sh; what's under a name never changes,
// a new version is a new name.

type hearFile struct {
	path string // on the relay, and in hearingDir
	size int64
	sha  string
}

// hearModel is one that can be chosen (docs/dictation.md, Models to choose from). A new one is an entry here and its files on the relay: the
// apps show what they get, in this order, and offer somebody the first that knows their phone's language.
type hearModel struct {
	id        string // what the apps say
	name      string
	about     string // what it's good for, a sentence or two
	aboutRU   string
	languages []string // codes, the main ones first
	several   bool     // takes a few languages at once, "ru-en"; else one, or it finds out itself
	least     int64    // the computer's whole memory
	room      int64    // free, before it's started
	files     []hearFile
}

const hearProg = "hear-2"

// The one there was before there was a choice, and what an app that names none means.
const hearFirst = "gigaam-v4"

var hearModels = []*hearModel{
	{
		id: hearFirst, name: "GigaAM v4",
		about:     "For Russian with English words and technical terms in it. The lightest one, runs on the phone too.",
		aboutRU:   "Для русской речи с английскими словами и техническими терминами. Самая лёгкая, работает и на телефоне.",
		languages: []string{"ru", "en"},
		least:     1800 << 20, room: 700 << 20, // a computer of 2 GB says a little less; the model takes 0.5
		files: []hearFile{
			{"gigaam-v4-rnnt-640-int8/LICENSE", 1061, "d02ed0afc408cb4ed5eb34b233096ad8c3db8b6751cd9385276a6725dbf92925"},
			{"gigaam-v4-rnnt-640-int8/tokens.e2e.txt", 9982, "4af4f59269ff664ea6a55838b12fa0cb5e07bd5e019202b4d38b3fbc9275e923"},
			{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_e2e_decoder.onnx", 4599971, "9d670e5d65660991c9b4bc634ebbbb1833b7ae2e591bcdf02b64087742fc9012"},
			{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_e2e_joint.onnx", 2712939, "2562c6928dddd340910e8fec75094417d7cbadea7dcea7d4df99892397a19cff"},
			{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_stream_frontend.onnx", 3228803, "ace0f495c4f57cf8c09e1c961e7b811693b26066627bd7e2dddb46548fe2a570"},
			{"gigaam-v4-rnnt-640-int8/v4_rnnt_640ms_stream_step.int8.onnx", 241144602, "c0eb2185b884ceaef5f0ab79d01f6032591577f1aabbf04b85e7e157436ed69c"},
		},
	},
	{
		id: "gigaam-multilingual-v2", name: "GigaAM Multilingual v2",
		about:     "For European languages and those of Central Asia and the Caucasus, several in one dictation too. More exact than Nemotron in the languages both know.",
		aboutRU:   "Для европейских языков, языков Центральной Азии и Кавказа, можно несколько в одной диктовке. На общих языках точнее, чем Nemotron.",
		languages: []string{"ru", "en", "de", "fr", "es", "it", "pt", "nl", "pl", "ro", "be", "kk", "uz", "ky", "tg", "tk", "tt", "ba", "az", "hy", "ka"},
		several:   true,
		least:     3600 << 20, room: 1500 << 20, // it takes 1.2 GB
		files: []hearFile{
			{"gigaam-multilingual-v2-640-int8/LICENSE", 1061, "d02ed0afc408cb4ed5eb34b233096ad8c3db8b6751cd9385276a6725dbf92925"},
			{"gigaam-multilingual-v2-640-int8/decoder.onnx", 8442533, "a4ebccc2b43273575eb375338d53341b0b3e00beecd566d5c4cb501c784545ab"},
			{"gigaam-multilingual-v2-640-int8/frontend.onnx", 8688959, "2ec28cb58c15375d1bb8afac6928c79039944814b3a1ca4bf4dd055b7816b1d6"},
			{"gigaam-multilingual-v2-640-int8/joint.onnx", 6895189, "331717c91de179be665f6bbd847241d4a9382eb616373773b11801182b9384a9"},
			{"gigaam-multilingual-v2-640-int8/model.json", 35244, "b7f32cf6f3dfa96dd76dfaa892254a092f42291c9406457c7432ce50c56359c5"},
			{"gigaam-multilingual-v2-640-int8/step.int8.onnx", 784835096, "b6684f51c567de52c85462887cb23de1a6e4e6c9dfd4af0392a004fbb376c3f0"},
		},
	},
	{
		id: "nemotron-3.5", name: "Nemotron 3.5",
		about:   "For languages the others don't know: Chinese, Japanese, Korean, Arabic, Hindi, Ukrainian, Turkish and more.",
		aboutRU: "Для языков, которых не знают другие: китайского, японского, корейского, арабского, хинди, украинского, турецкого и не только.",
		languages: []string{"zh", "ja", "ko", "ar", "hi", "uk", "tr", "vi", "en", "es", "de", "fr", "it", "pt", "nl", "ru", "pl", "cs", "sk", "hu", "ro", "bg",
			"hr", "sv", "da", "nb", "fi", "et"},
		least: 3600 << 20, room: 1500 << 20, // it takes 1.3 GB
		files: []hearFile{
			{"nemotron-3.5-560-int8/LICENSE", 2619, "2ab44b68365473c112f5092211a38f231cb23e50de68b75a13369adbd76a74df"},
			{"nemotron-3.5-560-int8/decoder.int8.onnx", 14978075, "19f9c98fc6d0a2c33a65a43b36fdb2e914c26c0aa9764be3aebc502a1e982fb0"},
			{"nemotron-3.5-560-int8/encoder.int8.onnx", 657601403, "012e9321373af99021415e0b0eb3ec827b4be3153be6f30d9b448fe65e896e68"},
			{"nemotron-3.5-560-int8/joiner.int8.onnx", 9504438, "4101c7c679a0bc30483794b27a059e34e79232aa2068d78d51231a22c8b0d7ce"},
			{"nemotron-3.5-560-int8/model.json", 103647, "4aabf0da42cc3f7307f98ca209c09c55a3b7f0ef5eb57da0d588f54077a6b477"},
		},
	},
}

var hearProgFiles = map[string][]hearFile{
	"darwin-amd64": {
		{"hear-2/darwin-amd64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-2/darwin-amd64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-2/darwin-amd64/hear", 2870256, "41452346d8c4a8c6cc5e1d4459f930752b426e2a9f8547206d34f719ff0f6dc1"},
		{"hear-2/darwin-amd64/libonnxruntime.dylib", 39742608, "8c9c78de65ea3786f987c0d980e9c1b13a3a5fbc6b3e2965ba05b450e6e4c054"},
	},
	"darwin-arm64": {
		{"hear-2/darwin-arm64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-2/darwin-arm64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-2/darwin-arm64/hear", 2731906, "b6cea1243d2e834af66688ec98118d7ef48847c43673e13fe9129ba71752e959"},
		{"hear-2/darwin-arm64/libonnxruntime.dylib", 35138784, "d306d2bc768540766c7ed8a1e0ff05d2870c77a934ebeee4a7bafa1b732ef299"},
	},
	"linux-amd64": {
		{"hear-2/linux-amd64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-2/linux-amd64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-2/linux-amd64/hear", 2818275, "c7ab286727f1f7772807f6dc9098d67d9a749b20066ec65f7f43a096a2239263"},
		{"hear-2/linux-amd64/libonnxruntime.so", 22326072, "13ab8084954fa4a47c777880180b90810d6020f021441395712b48a75b74c68b"},
	},
	"linux-arm64": {
		{"hear-2/linux-arm64/LICENSE.onnxruntime", 1073, "2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c"},
		{"hear-2/linux-arm64/NOTICES.onnxruntime", 326866, "e9e90971a8e75a9a8ac0c6412e29c1202d079998389915aa485f46c816c3b4cc"},
		{"hear-2/linux-arm64/hear", 2752739, "2003a1935db92c0d99c3307b668b4a3aa885931548a649e396d85c78c3b7b8f5"},
		{"hear-2/linux-arm64/libonnxruntime.so", 18693384, "648ffa64fbe027ae27139109410900cf776a030dec2dbbac51053318cc44c286"},
	},
}

func hearSystem() string { return runtime.GOOS + "-" + runtime.GOARCH }

// hearModelOf: nil for one this server doesn't know.
func hearModelOf(id string) *hearModel {
	for _, m := range hearModels {
		if m.id == cmp.Or(id, hearFirst) {
			return m
		}
	}
	return nil
}

func (m *hearModel) folder() string { return path.Dir(m.files[0].path) }

// all of it: the program is the same for every model.
func (m *hearModel) all() []hearFile {
	return append(append([]hearFile(nil), hearProgFiles[hearSystem()]...), m.files...)
}

func (m *hearModel) size() (n int64) {
	for _, f := range m.all() {
		n += f.size
	}
	return
}

// language is what the model is told: what the app said, if the model knows it; else nothing, and it finds out itself.
func (m *hearModel) language(said string) string {
	l := strings.Split(said, "-")
	if len(l) > 1 && !m.several {
		return ""
	}
	for _, x := range l {
		if !slices.Contains(m.languages, x) {
			return ""
		}
	}
	return said
}

// hearingDir is this server's own; a scratch server takes the real one's files if they are there (installed).
func hearingDir() string { return cmp.Or(hearingAt, filepath.Join(stateDir, "hearing")) }

var hearingAt = envOr("LUNOKOD_HEARING", "") // another folder and nothing but it, in tests

func hearPath(f string) string {
	if hearingAt != "" {
		return filepath.Join(hearingAt, filepath.FromSlash(f))
	}
	return installed(append([]string{"hearing"}, strings.Split(f, "/")...)...)
}

// here: every file is there. The sums were checked as they came, here only the sizes.
func (m *hearModel) here() bool {
	for _, f := range m.all() {
		if fi, err := os.Stat(hearPath(f.path)); err != nil || fi.Size() != f.size {
			return false
		}
	}
	return len(hearProgFiles[hearSystem()]) > 0
}

// ---- loading ----

type hearLoad struct {
	state  string // "loading", "preparing", "failed"
	done   int64
	why    string
	cancel context.CancelFunc
}

var (
	hearLoadMu sync.Mutex
	hearLoads  = map[string]*hearLoad{} // by the model's id; none: nothing goes on
	hearFetch  = make(chan struct{}, 1) // one after another: they share the program, and the network
)

func (l *hearLoad) going() bool { return l != nil && l.state != "failed" }

func badModel() (int, any) { return 404, errBody("This computer doesn't know this speech model") }

// hearModelIn reads which model a request is about.
func hearModelIn(body json.RawMessage) *hearModel {
	var args struct {
		Model string `json:"model"`
	}
	json.Unmarshal(body, &args)
	return hearModelOf(args.Model)
}

// loadHearing starts loading what's missing, in the background; what came before stays.
func loadHearing(body json.RawMessage) (int, any) {
	m := hearModelIn(body)
	if m == nil {
		return badModel()
	}
	if why := m.cannot(); why != "" {
		return 409, errBody(why)
	}
	hearLoadMu.Lock()
	defer hearLoadMu.Unlock()
	if was := hearLoads[m.id]; was.going() || was == nil && m.here() {
		return 200, map[string]bool{"ok": true}
	}
	if free, err := freeRoom(stateDir); err == nil && free < m.size()+500<<20 {
		return 409, errBody(fmt.Sprintf("Not enough space on the computer's disk: %d MB is needed", m.size()/1e6+500))
	}
	ctx, cancel := context.WithCancel(context.Background())
	l := &hearLoad{state: "loading", cancel: cancel}
	hearLoads[m.id] = l
	set := func(do func()) { // unless it was stopped, or another began
		hearLoadMu.Lock()
		defer hearLoadMu.Unlock()
		if hearLoads[m.id] == l {
			do()
		}
	}
	go func() {
		defer cancel()
		start := time.Now()
		err := fetchHearing(ctx, m, func(n int64) { set(func() { l.done = n }) })
		if err == nil {
			set(func() { l.state = "preparing" })
			log.Printf("hearing: the model came in %s", time.Since(start).Round(time.Second))
			_, err = ensureHear(m) // it says here whether this computer manages
		}
		set(func() {
			if err != nil {
				log.Printf("hearing: the model: %v", err)
				l.state, l.why = "failed", err.Error()
			} else {
				delete(hearLoads, m.id)
			}
		})
	}()
	return 200, map[string]bool{"ok": true}
}

// fetchHearing brings every file that isn't there, each one going on from where it broke off.
func fetchHearing(ctx context.Context, m *hearModel, told func(int64)) error {
	select {
	case hearFetch <- struct{}{}:
		defer func() { <-hearFetch }()
	case <-ctx.Done():
		return ctx.Err()
	}
	var before int64
	for _, f := range m.all() {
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
	keep := map[string]bool{hearProg: true}
	for _, m := range hearModels {
		keep[m.folder()] = true
	}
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

// dropHearing stops a load, or removes the model; the program goes with the last one.
func dropHearing(body json.RawMessage) (int, any) {
	m := hearModelIn(body)
	if m == nil {
		return badModel()
	}
	hearLoadMu.Lock()
	defer hearLoadMu.Unlock()
	l := hearLoads[m.id]
	delete(hearLoads, m.id)
	if l != nil {
		l.cancel()
		if l.state == "loading" { // what came stays for the next time
			return 200, map[string]bool{"ok": true}
		}
	}
	stopHear("removed", m.id)
	gone := filepath.Join(hearingDir(), m.folder())
	if len(hearLoads) == 0 && !slices.ContainsFunc(hearModels, func(o *hearModel) bool {
		_, err := os.Stat(filepath.Join(hearingDir(), o.folder()))
		return o != m && err == nil
	}) {
		gone = hearingDir()
	}
	if err := os.RemoveAll(gone); err != nil {
		return 500, errBody(err.Error())
	}
	return 200, map[string]bool{"ok": true}
}
