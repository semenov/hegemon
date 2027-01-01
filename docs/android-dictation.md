# Dictation in the app for Android

The window for Linux has the same code; what differs there: `docs/linux-app.md`, Dictation.

Two ways, as on the iPhone: **on the phone itself**, for one that manages (below), and **on the computer**, there since Dec 31 (`docs/protocol.md`, Dictation on the computer; how the iPhone does it: `docs/dictation.md`); the app sends 16 kHz sound over its ordinary connection. The models to
choose from come from the computer as a ready list, with
their texts and languages (`GET /api/hearing`): show it as it is. Android's own recognition isn't used: it may send the voice to Google.

**How it is** (step 7, hgm-3wp42z, Dec 31). What the iPhone does with the computer's recognition holds here too (`docs/dictation.md`, On the computer; Cut off). `model/Dictation.kt` (one field's dictation), `Microphone.kt`, `Speech.kt` (which model, its loading, what's asked
before), `Splice.kt`; `views/Dictating.kt` (the composer's box), `SpeechViews.kt` (the models, the loading's screen).

- **It belongs to the `Field`**, not to the screen: a turned phone goes on listening. Every place with a `Composer` has it by itself. Leaving the page or the app ends the recording (out of sight Android gives no app the microphone), and what was said is still heard to the end and
  goes into the field. What's heard so far is in the draft at every change.
- **Before the first one**: a word that the sound goes to the person's own computer, with a yes; the download there if it has no model; then Android's question about the microphone. After a second no Android asks nothing more, and the app leads to its settings.
- **A call, the assistant, the microphone switched off for all apps**: Android doesn't close our recording, it makes it mute without a word. `isClientSilenced` tells, asked five times a second; it goes on by itself. A recording that breaks (`read` gives an error, or nothing for
  1.5 s) is opened anew, for ten seconds.
- **The source is `VOICE_RECOGNITION`** at 16 kHz, which Android converts to by itself, and the phone's own microphone also with a Bluetooth headset on. Music is paused meanwhile (audio focus).
- **A long one goes in parts**, on the phone and by the computer alike (`model/DictationParts.kt`, after the iPhone's): the computer takes an hour at most, the memory may hold less. A part ends at the first pause after 50 minutes
  (after half of what the memory holds, if that's sooner: some 16 minutes with 192 MB), its text stays, its sound goes. So there's no limit to meet while the text keeps up.
- **The sound is in memory only**, a third of what the app may have at most. Only sound that isn't text yet counts: with the computer out of reach for long the recording stops there, says why, and what was said is still heard to the end.
- **No dictionary**: Android gives none that says whether a word is a name, so a Russian word dictated into the middle of a sentence always gets a small letter ("в москве"), where the iPhone looks it up.
- **To try it**: `DictationTest` (a pretend microphone and computer), on the emulator `tools/android-dictation.py <dir>`, two to three minutes. `--es dictateFile <wav>` plays a file in place of the microphone in a debug build, `--ez dictateHeld true` a call. The emulator runs
  without sound, so its real microphone hears silence.

## How it moves

Since Jan 1 (hgm-48b98c; the user, on the Tecno: "it jerks back and forth, as if the last phrases were typed anew"). The recognized text itself only grows; what jerked was our drawing of it. Recorded and counted frame by frame:

![Before and after](android-typing.png)

- **The last letters went and came again** with every bunch of words, each 0.6 s. The new words were on the screen a frame before the typing heard of them, so four new letters flashed up and vanished, and the last four of the old ones were dimmed and came up anew. On a slow phone that frame is longer.
  Now a letter the typing hasn't heard of is unseen, and one that was seen is never dimmed (`model/Typing.kt`, after the iPhone's `Typing`; `TypingTest`).
- **A new line in a full box came in a jerk**: 10, 0, 0, 8, 16, 22 px a frame. Two animations, the content's size and the scrolling, began each other anew on every frame. Now there's one number, the text's height as it's shown, for the box and for the text in it; no `verticalScroll`, no `animateContentSize`.
- **All of the text was laid out anew for every frame**, and the composer with it. Now once for each version (`Words` in `Dictating.kt`), and the typing only draws more of it, by clipping: so no letter moves sideways either. Don't read `now` or a letter's state outside drawing.
- **To see it**: `tools/android-typing.py <dir>` records the screen, `tools/typing-frames.py` counts. A still letter that goes dim is counted; it should be none.

## On the phone itself

Since Dec 31 (hgm-c9wg8p): GigaAM v4, the same files as the computer's `hear` and the relay's folder `gigaam-v4-rnnt-640-int8`, 252 MB. No cloud, nothing paid; the sound doesn't leave the phone.

- **`model/Giga.kt`** (in `android/shared`, for Linux too): `voice/giga.go` step for step in Kotlin (spectrum, encoder, greedy decoder), and `VoiceGate` after `VoiceGate.swift`, with a line of its own (below). A change to the search is made in all three places. What goes from a step into the next stays in the library's memory, not copied.
- **`model/OwnSpeech.kt`**: the loading, the model in memory, whether the phone manages. `Speech.kt`: who does it now (`here`, `ownPlace`, `before`). `Dictation.hear()` is the phone's half, `talk()` the computer's.
- **The library is ONNX Runtime 1.23.2, on purpose not newer**: from 1.29 on its AAR has Microsoft's telemetry (a content provider that starts with the app, and an HTTP client). Checked in the archives of 1.23.2 to 1.32.0. A newer one: look for `Telemetry` in its manifest first.
- It comes in the APK, for arm64 only, compressed: some 7 MB. Not loaded later: Play forbids an app to download programs. `keep.txt` keeps its Java names, or a release build crashes at the first dictation. Its licence: `assets/licenses/onnxruntime.txt`.
- **A phone with another processor** (32-bit, x86) installs the app all the same (so no `abiFilters`) and has the computer only, with no word about it.

**Who does it.** Nobody chose: this phone, if it manages; one who had already agreed to the computer keeps that. Chosen by hand it's always as chosen: in the settings, on the card of GigaAM v4. Before the first one the person is asked: download here, or the computer, or other models.

- **Manages**: 5.2 GB of memory or more by Android's word (one sold with 6 GB says some 5.5); a step of 640 ms takes 400 ms at most. That's measured on silence after the download and again in every dictation of 3 s and more, so it's taken back when the phone is faster.
- **The app ended in the middle of a dictation, twice in a row**: too little memory, whatever it says it has. `trying` in `speech.json` is on the disk before the model is taken into memory.
- **A weak phone** is told why and offered the computer, with where the sound goes; "On this phone" is there too, for one who wants it.
- **The computer can't just now** (no connection for 2 s, no model, its engine failed) and the phone has the model and knows the language: it goes on here, from the start of the sound. The other way round never by itself: the sound leaves the phone only after a yes.
- A failure here: once more from the start with the model loaded anew, then the question "Try again / Leave it so".

**The loading.** The computer gives the address and a leave for a day (`GET /api/speech`), the relay the files. Into `no_backup/speech/<version>.new`, on from the byte where it broke off; the size and SHA-256 of each are in the code, and only when all are right the folder gets its name.

- It goes on by itself: after a break, with a connection to the computer, and by `SpeechJob` when the app is out of sight or was ended. Stop deletes what has come.
- The model stays in memory ten minutes after a dictation, and goes as soon as the app is out of sight.

**The first words** (Jan 1, hgm-2a8wjc; the user: "сильно тормозит… а потом догоняет"). Nearly all of the wait was the encoder's graph, not its 241 MB of weights: 8800 nodes, most of which count sizes that are always the same here. The library worked them out anew at each loading.

- **Our own graph**: `android/shared/resources/speech/<version>.step.onnx`, 1.4 MB (some 340 KB in the APK), 2600 nodes, sizes worked out. It takes the weights from the downloaded file, by their place in it, so nobody downloads anything again.
- **A new version of the model needs a new graph**: `tools/speech/gigaam_graph.py`. The resource is found by the name of the model's folder. Without it, or if it doesn't open, the file's own graph is taken, slowly, and the log says `speech: not by our graph`. Look for that line first if loading is slow.
- **`MatMulScaleFusion` is off in it**: with that one 35 of 100 recordings came out a little different; without it all are the same to the letter. Checked by `GraphOverRecordings` (`android/desktop/src/test`, by hand, its comment says how): 60 of 60, 1963 words.
- **While it catches up the words come after each step** (`MOUTHFUL`, 640 ms of sound), not after 2 s of sound.
- **Not done, on purpose**: loading when a chat is opened, holding the model longer. It's 300 MB for somebody who may not dictate at all, to win less than a second.
- **Tried and worse**: the library's ready file (`.ort`) 7 s, mapped into memory 5.8 s, without repacking the weights 5.5 s and each step 2.5 times slower.
- **The log says what the first words waited for**, once in each dictation: `dictation: after the tap, ms: microphone …, model …, voice …, words …`. Each is the time since the tap.

On the Tecno, the code of both builds run from the shell, a recording at the pace of speech in place of the microphone (which is taken to open in 120 ms), four times each, ms after the tap:

| | model | voice | first words |
|---|---|---|---|
| not in memory, before | 5800 to 7500 | with the model | 6500 to 8000 |
| not in memory, now | 930 to 1520 | with the model | 1120 to 1780 |
| in memory, before and now | 20 to 30 | 420 to 440 | 1020 to 1240 |

- A second is about the least there is: 120 ms of microphone, 640 ms of sound for a step, some 200 ms for the step, the rest is waiting for the next piece of sound. Whoever begins with a short word or a pause gets it with the second step, 640 ms later. `VoiceGate` adds nothing that can be seen.
- Those runs had the phone with its screen off for a part of the time, when its processor is slower: awake in the app it was some 4 s before. Memory is no more than before: 315 to 330 MB of its own against 345 to 360.
- Not measured: the first loading after the phone was restarted (the file not in its cache yet), the real microphone.

## What isn't the speaker's voice

Since Jan 1 (hgm-z27ja4): on the user's Tecno a film playing quietly got into the text, on the iPhone it never did. The model is the same; the line was the same too, -50 dB, and that was the mistake.

- **Android's microphones are as loud as their maker likes.** The Tecno's own settings (`/vendor/etc/audio_param/RecordVol_AudioParam.xml`): 20 dB of gain for `VOICE_RECOGNITION`, 6 for `UNPROCESSED`. The iPhone listens in `measurement`, with none.
  How loud the user's voice comes out there wasn't measured: that would have recorded the room.
- **The line goes by the voice** (`VoiceGate`, for Linux too): 22 dB below the speaker's loudness, which is the 90th percentile of the last 30 s of their frames. For a quiet microphone it goes under -50, to 18 dB below the voice. On the iPhone's recordings the voice is at -32 by that measure, the TV at -57...-68.
- Until 2 s of voice were heard the line goes by the voice of earlier dictations (`voice` in `speech.json`, each new one moves it by a third), 3 dB lower. Nothing known: -50.
- **Nothing said is lost for being quiet**: 3 s of sound that the remembered voice calls too quiet, and it isn't believed any more, all of it goes to the model. Stop before that: all of it goes too. So a film that talks for 3 s before the person begins does get in.
- What is lost: somebody who goes 22 dB down in the middle of a dictation (ten times further from the phone). By loudness that's no different from the film. A film as loud as the speaker gets in.
- **Counted** on 664 of the iPhone's recordings (levels only), made louder or quieter, against what the iPhone's gate lets through as they are: one line loses 7% at -10 dB and 24% at -15, and lets 6% too much in at +10 and 11% at +20; ours loses 0.4% at most and lets in 2.4% at most.
- **Counted in words** with the real model: 30 recordings, 921 words, 12 dB louder, with a film of `say` 28 dB below the voice. One line: 157 of the film's words in the text; ours: 12, and 50 when the voice isn't known from before.
  Without a film 11 words come out otherwise than through the iPhone's gate (one line: 22), 920 in all: the model's own wavering, none left out.
- **The computer's own gate** still has one line, so a dictation from Android that the computer recognizes lets a film in as before.
- In the log, after each part: `dictation: -21 dB, line -43, voice 80 of 210, left out 35 up to -46`. Numbers only, no words.
- **To count words**: `GateOverRecordings` in `android/desktop/src/test`, skipped without `GATE_WAVS`; its comment names the rest. The film is made by `say -o`, never recorded in the room.

**To try it**: `DictationTest` (a pretend model and relay), and on the emulator with the real one `tools/android-speech.py <dir>`. A debug build takes `--ei speechMemory <MB>` and `--ei speechStep <ms>`: the emulator has 2 GB, so without the first it's a weak phone. `tools/android-dictation.py`
counts on that.

**Measured** on the emulator (this Mac's cores, 4 threads), also in a build shrunk as a release is: a step takes 31 to 34 ms, the app with the model in memory 372 MB, the text is word for word the computer's. The release APK is 14.5 MB, 7 of them the library.
**On the Tecno** (Helio G99, 8 GB, Dec 31, a debug build): a step takes 160 to 170 ms of the 640 it may; the app has 560 to 580 MB with the model, some 200 without, and gives it back out of sight. What's said while the model loads isn't lost (how long that takes: The first words, above).
The loading went on with the app out of sight, and some 45 s after its process was ended Android started it for that by itself, to the end. Not tried: a real microphone with a voice, a long dictation on a warm phone.

**After Stop** the text stands across the whole field: a draft that doesn't fit into the one row beside the buttons keeps the box open (`fitting`, `wide` in `Composer.kt`). Before, any dictation left a column one word wide.

## What the probe showed

For a step that hears 640 ms, on this Mac's cores through the emulator:

| | file | a step, 4 threads | 2 threads | memory of the app |
|---|---|---|---|---|
| INT8 | 241 MB, with the rest 259 | 22 ms (86 ms of processor) | 33 ms | 390 MB |
| INT4 | 151 MB | 23 ms | | 330 MB |

- A step has to take well under 640 ms. By the same guess of 8 to 15 times slower: some 200 to 500 ms on a weak phone, 100 on a middling one. So **new and middling phones very likely manage it, weak ones hardly**, and there the 400 MB are as bad as the time: Android ends other
  apps, then ours. INT4 saves the download, hardly time or memory.
- On a slowed emulator, with the Mac busy, 24 steps weren't done in 15 s after loading, which itself took 14 s.
- [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx/pull/4329), the usual library for this, couldn't do this streaming model (the change was open): so ONNX Runtime directly.
- The quality of these compressed files is compared by `hgm-xdr5m9`, on the computer; the numbers are the same everywhere.
