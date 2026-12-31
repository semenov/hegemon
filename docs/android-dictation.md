# Dictation in the app for Android

First version: **on the computer**, there since Dec 31 (`docs/protocol.md`, Dictation on the computer; how the iPhone does it: `docs/dictation.md`); the app sends 16 kHz sound over its ordinary connection. The models to choose from come from the computer as a ready list, with
their texts and languages (`GET /api/hearing`): show it as it is. Android's own recognition isn't used: it may send the voice to Google.

**How it is** (step 7, hgm-3wp42z, Dec 31). What the iPhone does with the computer's recognition holds here too (`docs/dictation.md`, On the computer; Cut off). `model/Dictation.kt` (one field's dictation), `Microphone.kt`, `Speech.kt` (which model, its loading, what's asked
before), `Splice.kt`; `views/Dictating.kt` (the composer's box), `SpeechViews.kt` (the models, the loading's screen).

- **It belongs to the `Field`**, not to the screen: a turned phone goes on listening. Every place with a `Composer` has it by itself. Leaving the page or the app ends the recording (out of sight Android gives no app the microphone), and what was said is still heard to the end and
  goes into the field. What's heard so far is in the draft at every change.
- **Before the first one**: a word that the sound goes to the person's own computer, with a yes; the download there if it has no model; then Android's question about the microphone. After a second no Android asks nothing more, and the app leads to its settings.
- **A call, the assistant, the microphone switched off for all apps**: Android doesn't close our recording, it makes it mute without a word. `isClientSilenced` tells, asked five times a second; it goes on by itself. A recording that breaks (`read` gives an error, or nothing for
  1.5 s) is opened anew, for ten seconds.
- **The source is `VOICE_RECOGNITION`** at 16 kHz, which Android converts to by itself, and the phone's own microphone also with a Bluetooth headset on. Music is paused meanwhile (audio focus).
- **The sound is in memory only**, a third of what the app may have at most: about half an hour with 192 MB. Then the dictation ends with its text and says so.
- **No dictionary**: Android gives none that says whether a word is a name, so a Russian word dictated into the middle of a sentence always gets a small letter ("в москве"), where the iPhone looks it up.
- **The model on the phone, later**: `talk()` is the only place that speaks with the computer; `Speech.before` is where the phone's own model comes in. The server's text about GigaAM v4 says it "runs on the phone too": on Android not yet.
- **To try it**: `DictationTest` (a pretend microphone and computer), on the emulator `tools/android-dictation.py <dir>`, two to three minutes. `--es dictateFile <wav>` plays a file in place of the microphone in a debug build, `--ez dictateHeld true` a call. The emulator runs
  without sound, so its real microphone hears silence.

On the phone itself, later. What the probe says, for a step that hears 640 ms, on this Mac's cores through the emulator:

| | file | a step, 4 threads | 2 threads | memory of the app |
|---|---|---|---|---|
| INT8 | 241 MB, with the rest 259 | 22 ms (86 ms of processor) | 33 ms | 390 MB |
| INT4 | 151 MB | 23 ms | | 330 MB |

- A step has to take well under 640 ms. By the same guess of 8 to 15 times slower: some 200 to 500 ms on a weak phone, 100 on a middling one. So **new and middling phones very likely manage it, weak ones hardly**, and there the 400 MB are as bad as the time: Android ends other
  apps, then ours. INT4 saves the download, hardly time or memory.
- On a slowed emulator, with the Mac busy, 24 steps weren't done in 15 s after loading, which itself took 14 s.
- So: offered from 6 GB of memory up, and only after the phone has heard a test recording fast enough, the same measuring as `hgm-xdr5m9` makes for iPhones. All others stay with the computer.
- [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/pull/4329), the usual library for this, can't do this streaming model yet (the change is open): ONNX Runtime directly, as in the probe, and the search over it written in Kotlin after `GigaEngine.swift`. Its library is 36 MB in
  the installed app, so it should be loaded with the model, not come with the first version.
- The quality of these compressed files is compared by `hgm-xdr5m9`, on the computer; the numbers are the same everywhere.
