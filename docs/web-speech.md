# Recognizing speech in the browser itself: a trial, not built

hgm-gvzrg8, Dec 31. The user asked whether the page can do without the computer for this; "yes, through the Mac and a trial in the browser". What the page has: `docs/web-dictation.md`.

**Advice: don't build it.** It works, but the page is of no use without the computer anyway, and that recognizes the same words faster, with nothing to download. For a phone there are the apps with a model of their own.
What would change this: a page that has to dictate with the computer away, or a wish that the voice never leave the device. Then for computers only, by choice, never by itself.

## Measured

The same files as `hear`'s and Android's (`gigaam-v4-rnnt-640-int8`), `Giga.kt` step for step in JavaScript, in a worker, ONNX Runtime Web 1.31.1.
  An M3 Max **busy with other tasks' builds** (load 70 to 280), so an idle one is faster; `hear` in the same minutes took 36 to 73 ms a step, on a quiet Mac 19.
A step is 640 ms of sound, the median of 62. Memory is that of the page's process (the largest one).

| | 1 thread | 4 threads | the model taken in | memory, the file as it is | weights apart |
|---|---|---|---|---|---|
| Chromium 161 | 219 ms | 89 to 104 ms | 2.2 to 4.9 s | 1.1 to 1.4 GB | 0.9 to 1.2 GB |
| Firefox 162 | 227 ms | 91 to 101 ms | 3.3 to 3.5 s | 1.4 to 1.8 GB | 1.0 to 1.2 GB |
| WebKit 27.2 (Playwright's) | 244 ms | 83 to 103 ms | 1.8 to 3.3 s | 1.5 GB | 0.7 to 0.9 GB |
| Safari 27.3, iPhone's simulator | 235 ms | 92 ms | 2.0 to 4.7 s | 0.95 GB (one short run) | 0.7 GB |

- Chromium: 2 threads 149 ms, 8 threads 88: more than 4 give nothing.
- **WebGPU is slower**: 339 ms, right text. Its table of operators has no `MatMulInteger` or `DynamicQuantizeLinear`, which INT8 is made of, so most likely the data goes to and fro. It would take another file (FP16, 4 bits): not tried.
- **The text isn't quite the computer's**, though the same in all browsers: 1 word of 406 in ten of the user's recordings (250 s, Chromium), and 5 more differ in a capital or a sign. The arithmetic differs a little; nobody said which is the better one.
- "Weights apart": the same model saved with `external_data` (onnx) and given as `externalData`. Turning off prepacking or the arena saves nothing more. `use_ort_model_bytes_directly` gives empty text: the library frees the bytes it goes on reading.

**On which devices**, by reckoning: computers of the last five years or so manage with 4 threads. A weak laptop has cores some three times slower: about 700 ms with one thread, so it doesn't keep up; 250 to 350 with four, on the edge, and 1 GB of memory there hurts more than the time.
**iPhone: not to be counted on.** The simulator has the Mac's processor and doesn't end a page for its memory.
  Safari's limit for a page isn't published; a WebAssembly page was [ended for its memory on an iPhone 16 Pro](https://bugs.webkit.org/show_bug.cgi?id=304810) with iOS 26.6.2, that bug is open, and
[ONNX Runtime has trouble with it too](https://github.com/microsoft/onnxruntime/issues/26827), mostly with the WebGPU builds. Not tried: a real iPhone, an Android phone, a weak laptop, a quiet Mac.

## The library

- **ONNX Runtime Web**, MIT: `ort-wasm-simd-threaded.wasm` 14.8 MB, 3.8 with gzip, and 54 KB of script. 1.23.2, Android's version, is as fast, 11.9 MB and 3.1.
- No telemetry found in the plain build (text searched, not the traffic). **The `jspi` build has words of a "telemetry flush" in it**: not that one without a closer look.
- **Nothing ready**: sherpa-onnx has a WebAssembly build, but not this model ([its change](https://github.com/k2-fsa/sherpa-onnx/pull/4329) still open on Dec 31). So a port of ours, some 100 lines, to be changed together with `giga.go` and `Giga.kt`.

## What the page would have to loosen

Tried in all three browsers with the headers of `nginx.conf`:

- **WebAssembly only in the worker.** A worker loaded from an address has the policy of its own file: `'wasm-unsafe-eval'` stands there alone, with `connect-src` to where the model is. In the page itself WebAssembly and `eval` stay refused. Without the word the library doesn't start.
- **Trusted Types**: `trusted-types 'none'` lets no worker be started. It takes one named policy that passes that one address and throws at all else. That's the only thing the page's own policy loses.
- **Several threads**: `Cross-Origin-Embedder-Policy: require-corp` on the page and on the worker's files; the two other headers are there already. Without it one thread, and all else works. ONNX Runtime's `proxy` isn't needed: it makes a `blob:` worker.
- **What isolation breaks here: nothing found.** `data:`, `blob:` and SVG pictures, a WebSocket to another origin, GET and PUT there with CORS as the relay answers, a PDF in a new tab (Chromium and WebKit; in Firefox the check itself failed).
  It would break pictures and frames from strangers' addresses, which we have none of.
- **The danger**: a hole in the library stays in a worker that sees sound and no chats; but it runs at our origin, so it can reach what's stored there, the keys in IndexedDB too (they can be used, not taken out).
  And 15 MB of a program that nobody reads through come to a page whose worth is that it's small.
- The page for other devices has the microphone since hgm-bmyzds, through the computer too (`docs/web-dictation.md`).

## The model's 252 MB

- **Where**: the origin private file system (OPFS), written from the worker in 0.4 to 0.9 s and read in under 0.1 s in Firefox, WebKit and the simulator. Not in a private window of Safari.
- **Room** is no question: [60% of the disk in Chrome and Safari, 10% or 10 GB in Firefox](https://developer.mozilla.org/en-US/docs/Web/API/Storage_API/Storage_quotas_and_eviction_criteria).
- **When it's gone**: any browser short of disk drops the least used sites, unless `navigator.storage.persist()` was granted (Firefox asks the person, the others decide themselves).
  Safari deletes all a site has stored [after 7 days of use without a touch of that site](https://webkit.org/blog/10218/full-third-party-cookie-blocking-and-more/), then 252 MB again; a page on the Home Screen counts its days apart.
  That post is older than OPFS and doesn't name it: taken to be included.
- **From where**: the page on the computer, from its own server. The page for other devices, from the relay's `/v1/model/`, by the day's leave the computer signs, as Android; the relay would have to allow that page there (CORS), and every loading is 252 MB of its traffic.
  The SHA-256 checked before use, as in the apps.
