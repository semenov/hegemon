# Dictation and voice

In a browser, on the computer or another device: `docs/web-dictation.md`. On Android: `docs/android-dictation.md`. In the window for Linux: `docs/linux-app.md`, Dictation.

## On the device itself: iPhone, iPad (Dec 27, hgm-ckr3xx) and the Mac app (Dec 28, hgm-jzru56)

GigaAM v4 (`v4_rnnt`, 640 ms ahead) in Core ML, FP16, 483 MB. The Mac app went through the server to steno until Dec 28; the user: "make the desktop Lunokod use a model too, as the phone does for recognizing the voice, so that it doesn't go over the network but
is downloaded there by itself and so on". The same code on all three; what's the Mac's own is below, The Mac app. **No sound leaves the device unless its user chose their computer for it** (Dec 31; until then: never; On the computer, below): not after "No", not while it loads, not when the model fails. Never to a cloud or to us. The user, of the time before:
"we now pretend that there's no recognition over the network on the Mac; the code isn't deleted, but the app has to work as if it weren't there". That was about the old way, steno's.
The way through the computer (steno, Whisper; most of the rest of this file) is nobody's now, `Dictation.onDevice`: kept in the code, not to be deleted without the user's word. So dictations aren't in `dictations/` any more, from the Mac app neither.

- **What the user sees** (their words, Dec 27): the microphone is violet with a small arrow until the model is here (`MicWithoutModel`); a tap asks whether to download; "No" closes the question, the next tap asks again;
  "Download" opens a screen of its own, `VoiceModelScreen`, with the ring, the bar, the checking and preparing. It can be closed: the loading goes on, its progress is round the microphone, a tap brings the screen back. Settings › App › Dictation removes it.
  The microphone is there whatever the computer has (before, only if the computer could recognize).
- **Where the model comes from**: `<data>/models/<version>/` on the relay (`relay/models.go`), put there by hand: `homebase volume push ~/.lunokod/speech-model/<version> /data/models/<version>` from `~/Dev/lunokod/relay`. The phone gets a token
  from its computer (`GET /api/speech`), so only a device tied to a computer the relay knows loads it. MIT, both the code and the weights' page (huggingface.co/ai-sage/GigaAM-v4): LICENSE goes with the files. Not in git: the repository is public.
  The Mac's own copy is `~/.lunokod/speech-model/`; the simulator reads that one, so tests don't load it (`-speechLoad YES`: it does). Made by steno's `iphone-demo/convert_gigaam_coreml.py`.
- **A new model**: another `version`, sizes and SHA-256 in `VoiceModel.files`, its files on the relay under that name before the app is given out; never change files under an old name. The old one is deleted once the new one is whole.
- **Loading** (`VoiceModel`): pieces of 16 MB, each a task of a background URLSession, all queued at once, so iOS goes on with the app closed or away; what's here stays. A launch or a new connection asks for the missing ones. Then the SHA-256, and only
  a whole model gets its final folder.
- **Where it lies**: Application Support/speech, outside the backup. A new version put over the old one leaves it; deleting the app deletes it, and there's no simple way round that: iOS deletes a shared (App Group) folder too with the last app of the group, and the keychain is no place for 483 MB.
- **Memory**: taken in at a dictation (0.5 s; about 1.5 s the first time after an install, iOS makes its cache anew), stays for the next ones, goes when the app leaves the screen, at a memory warning, and after 10 idle minutes. The microphone doesn't wait for it: the first words are in `all`.
- `.cpuAndGPU`, not `.all`: 120 MB counted by iOS instead of 500, ready 1.5 s after an install instead of 7.5 (steno's `iphone-demo/README.md`, iPhone 16 Pro Max). The weights, 510 MB, are mapped from the file.
- **Another app in the middle**: iOS allows no graphics chip to an app in the background. steno's stop of 65 s in a measurement was that: the app went inactive 3 s before, iOS froze it. Here the dictation is stopped, as before, and what's left is heard on the
  processor (`Recognizer.Chip`; the model's state goes over, tried on the user's recordings); a step that was on the graphics chip at that moment isn't trusted and all is heard again. If iOS freezes the app first, it goes on when it's back. If it ends the app
  then, what was on the screen is in the draft, and the last second may be lost.
- **The model fails**: once more by itself, with the model loaded anew; twice: the user is asked, and all of the sound is still there (`stuck`).
- **The text is the model's own: no word is put right after it** (the user, Dec 27, hgm-jytkne, having compared with Steno Lab, steno's trial app, with its "Замена IT-терминов" off: "let's turn off all these
  autocorrections and just use the raw model, and see how it works"). steno's 14 replacements ("клод" → Claude, "мд" → MD...) were here for a day, `Voice/VoiceTerms.swift` before that commit. **Tried and kept** (the user,
  the same day): without hints this model "works just awesome", it writes any word, even ones that don't exist, by their letters, and knows technical names. So no replacements, no lists of terms, not for one word either; don't bring them back
  without their word. It can still write "стена" for "стено": that's the model's own hearing. steno has none either since the same day (its hgm-xhubhc), so the Mac app gets the raw text too. Only the edges' spaces are cut, and in the middle of a text that's there already `Splice` tidies the seam.
- The gate is steno's `gate.go` in Swift (`VoiceGate`), at -50 dB as there. Android's goes by the speaker's voice instead: `docs/android-dictation.md`, What isn't the speaker's voice.
- **Against Steno Lab's own engine and gate, fed as it feeds them** (FP16, graphics chip, terms off), on this Mac, on the user's recordings: 200 of 200 to the letter (6314 words), nothing shown was rewritten; in pieces of 10 s (a model that was late) 60 of 60.
  The way of the sound, 60 recordings, 2165 words: through a microphone of 48 kHz and our converter 29 other words, the same in one go at the best quality; a mere shift by 2.5 ms gives 63, so that's the model's own wavering, not the converter. Through 8 kHz,
  as an old Bluetooth headset has it, 109. The processor instead of the graphics chip may give another word too. A Debug build is no slower to matter (31 times faster than speech on the Mac, 35 optimized). Not compared: two phones' microphones on the same speech.
- The microphone is opened as in Steno Lab: `.record`, `.measurement`, **no Bluetooth**: with AirPods in, the device's own microphone hears. Before, theirs did, by the telephone profile (HFP), with less of the voice in it and a switch at the beginning.
  "Speak…" shows only once the microphone hears. Each opening is in the app's log: which microphone, its rate, how long it took.
- `probe.log` has "speech: ..." for each dictation: how long the model took to load, the time of a step, memory, how many frames were late.
- UI tests: `SpeechModel` (docs/testing.md).

### The Mac app

- The model lies in `~/Library/Application Support/app.lunokod/speech`, beside the app's keys (Application Support itself is every app's there). Deleting the app leaves it, as macOS does with everything; Settings › App › Dictation › Remove deletes it.
- macOS leaves the graphics chip to an app out of sight, so there's no going over to the processor there (`VoiceModel.noGraphics`). The model goes out of memory after 10 idle minutes. A window hidden or minimized ends the dictation, as leaving the app does on the phone (its scene goes to the background), but the app itself stays "active" for UIKit and hears of nothing, so the model stays its 10 minutes. Another app in front changes nothing.
- steno isn't installed from the app any more. "This Mac" shows it only where the app itself had put it and no other app uses it, to be removed (`VoiceHere.leftover`, `OldVoiceRow`): 1.2 GB for nothing. The user's own, set up by hand, isn't shown. Removing the server still takes away what the app had put.
- An Intel Mac has no `Float16` in Swift: there `GigaEngine` turns the model's numbers by Accelerate (Jan 1, when the app began to be built for both processors). Only the conversion was compared, on Apple's chip (no Rosetta here); the app was never started on an Intel Mac.
- **Memory** (this Mac, a trial copy; `phys_footprint`): the app 65 MB without the model, some 520 while it hears, 150 to 250 between dictations. Loaded in 0.5 to 1.8 s, a step takes about 20 ms. The first preparing after the download took 3.8 s.
- **Compared** on 157 of the user's recordings (58 min): the graphics chip against the processor, 141 to the letter, 27 other words of 4438; with steno, raw since Dec 27, 8 of 9 to the letter, 2 other words of 290. The phone's build in the simulator hears on the processor only: against the Mac app on the processor, 143 of 157 to the letter, 29 other words of 4435, the same wavering as between the two chips. Not compared: the iPhone itself, on its graphics chip.
- **The first loading** tried from nothing in a copy with another bundle id, through a slow proxy: the app ended in the middle (macOS goes on loading meanwhile), the network gone for 12 s, then the first dictation; also a model that fails once and twice, the window hidden in the middle, Remove. Nothing about dictation reached the server.
- **To compare texts**: `open -g -n -W <Lunokod.app> --args -demoHear <folder of wavs> -demoHearOut <file> [-demoHearModel ~/.lunokod/speech-model/<version>] [-demoHearOn processor]` (Debug; `Recognizer.trial`): hears each file as a dictation does, before any window or
  connection, writes a line for each and the memory, and quits. `xcrun simctl launch` takes the same arguments. The user's recordings stay on this Mac.

## From outside the app: the Action button, the Control Center, the lock screen, Siri (hgm-gzkgjd, Dec 31)

One press and the microphone is on, without looking for a chat. iPhone and iPad.

- **It opens the app**, on a page of its own (`Views/QuickDictation.swift`) over whatever is there; from a locked phone iOS asks for the face first. Not in the background without the app (`AudioRecordingIntent`): the graphics chip isn't given to an app there, one wouldn't see what was heard nor where it goes.
- **Where it goes**: the chat last on the screen, or the place the last such dictation went to (`LastPlace`), chosen and first in the list; a tap on another one changes it while one speaks. No question before or after. The list is what the app last knew (`ShareBook`), so a cold start doesn't wait for the computer.
- **The page is the chat's own box** (`Composer` with `draftID: "quick"`, `voice`, no plus): the model chosen in the settings, its questions, calls in the middle, the draft. Gone to another app: the dictation ends, the text stays; Cancel drops it.
- **Pressed again while it listens: what was said goes.** Not listening: the microphone goes on and adds to the text. With a dictation going in a chat's own box nothing happens.
- **Sending** goes the way of "Share" (`ShareInbox.send`, `docs/share.md`), not of a chat's Outbox: the user walks away, so it goes by itself later if the computer is away. Sent, the chat is under the page. Refused, the words are in the box again with the reason. Before the first words to an agent its consent card comes, as in a chat (`docs/first-launch.md`).
- **The system's side**: `LunokodWidget/DictateIntent.swift`, in the app and in the widget's extension both (iOS runs it in the app, `DictateAsk` tells RootView), `DictateControl` (the control), `Model/DictateShortcut.swift` (Siri's phrases, Shortcuts). Their texts are read at the build, so not `tr` but `Localizable.strings` and `AppShortcuts.strings` in `en.lproj`, `ru.lproj`.
- A page shown by UIKit isn't told `scenePhase`: `followingApp()` gives it, `TaskOver.show` too, so that leaving the app ends a dictation there.
- Trying it: `-demoQuick YES` is the press; UI test `QuickDictate` (`docs/testing.md`), `ShareTests/testLeftBehind`, `testLastPlace`.

## On the computer, for a device that doesn't manage (Dec 31, hgm-xdr5m9)

The user: "not every phone will run this model properly… my 16 Pro Max does, some older iPhone won't. Then we'll have Androids too". They agreed: the app chooses by measuring; the settings can change it; the sound goes sealed and isn't kept;
the model runs inside Lunokod for everybody, with nothing to install by hand. So the rule is now: **the sound leaves the device only for the person's own computer, only when they chose it or said yes; never to a cloud, a paid service or us.**

**On the computer**: `backend/hearing.go` (dictations), `backend/hearing_files.go` (what's downloaded), `voice/` (the program), `tools/hear.sh` (makes the files for the relay). The paths: `docs/protocol.md`, Dictation on the computer.

- The model: `ai-babai/gigaam-v4-onnx`, `rnnt-streaming-640ms`, INT8, the same GigaAM v4 as on the device, 252 MB, MIT. It runs on the processor in Microsoft's ONNX Runtime 1.23.2 (the last with a build for Intel Macs).
- **`hear`, a small program of its own** beside the library, not the server: the server stays one static file (with the library linked in it wouldn't start on some Linuxes at all), a fault in there can't end it, and its 0.5 GB go when it ends. Go without cgo (`purego` opens the library), so all four systems are built on this Mac.
  It gets sound on its input and gives text; opens no file but the model, no connection, keeps nothing. Started at a dictation (1 to 2 s), ended after 10 idle minutes; one that dies is started anew and hears that dictation again.
- **The files**: `<data>/models/hear-2/<system>/` and a folder for each model on the relay, like the device's model. Sizes and SHA-256 are in `hearing_files.go`, so in the server's signed release: the relay can't slip in a program. Never change what lies under a name: a new `hear` is `hear-3`, there, in `tools/hear.sh` and in the code, and
  its files go to the relay before that server is installed: `homebase volume push ~/.lunokod/speech-model/<name> /data/models/<name>`. They lie in `hearing/` in the state folder. A load that broke off goes on; it comes only after a yes in the app.
- **It says no by itself**: less than 2 GB of memory in all; less than 700 MB free now; a processor for which there's no build; a step of 640 ms of sound that takes over 400 ms (measured at each start).
- **Nothing is kept**: the sound is in memory until the final text, a dropped one goes at once, one whose device vanished after 5 minutes. The log has the length only. `keep_dictations` doesn't touch this way. `TestHearing` looks that nothing is written.
- **A long one goes in parts** (hgm-b4g82g): the computer holds an hour of sound at most (`hearMost`, then 413 with words for the person). The iPhone ends a part at the first pause after 50 minutes, at 55 in any case, takes its text
  and begins the next (`Net/DictationParts.swift`), so the person never meets the limit. `-demoPart <s>` makes parts that short; `SpeechThere.test7Parts`, `SeamsTests`.
- The gate, its level and the raw text are as on the device. No terms, no replacements.
- **The quality is the device's**: compared on Dec 31 on 183 of the user's recordings (6,151 words) with what the app's Core ML model gave for them: 0.9% of the words differ, 145 recordings have the same words, 115 are the same to the letter. The differences go both ways ("по токе нам" / "по токенам", "Клод" / "клот") and are mostly one word written together or apart. Neither is better; it isn't a comparison with what was really said.
  Again: `TestHearingArchive` (`LUNOKOD_HEAR_WAVS`, `_OUT`, `_FILES`), only on this Mac.

**In the app**: `Voice/SpeechPlace.swift` (where, and what was measured), `ComputerVoice` there (the computer's model), `Net/Dictation.swift` (`hearThere`), the questions in `Views/VoiceModelScreen.swift`, the list in the settings in `Views/SpeechModels.swift`.

- Nobody has chosen: this device. Without a model the question offers the download and, if the server can (`hearing`), "On the computer". The settings: Dictation, at GigaAM v4, "On this iPhone" / "On the computer". The Mac app has no such choice for it, every Mac it runs on manages.
- **The measure** (`Voice/SpeechFit.swift`, `SpeechFitTests`), never the phone's name. Too slow: a step over 400 ms, right after the download and in every dictation; faster again, and it's taken back.
  Too little memory: under 350 MB left for the app before the download (looked at again at each tap and in the settings), or two dictations in a row in which iOS ended the app while memory was short: it had warned, or under 150 MB were left. A dictation that got to its end takes it back.
  Then, and only if the user hasn't chosen, the next tap on the microphone offers the computer; "On this iPhone" there is a choice too, and it isn't asked again.
- **A warning alone or an app that just ended says nothing** (hgm-fn6j99, Dec 31): the user's 16 Pro Max said "too little memory" with 3 GB left. Twice the app had been ended in the middle of a dictation, with no crash and no JetsamEvent on the phone: from outside, most likely `--terminate-existing` after an install. It counted for good then; what was found that way is dropped at the first start (`speechStrain`).
- The dictation keeps all its sound until the final text and sends what isn't there yet, one request at a time, over the app's usual connection (so also straight over the local network). No connection: "No connection" beside the voice, the microphone goes on, all of it goes there later. The server started anew: it hears all from the start.
  The computer can't, or doesn't answer for 12 s after Stop: this device goes on, if its model is here; else "Try again" with the sound still there. The computer away before the start and no model here: it's said, and nothing is recorded.
- Debug arguments: `-speechStep <ms>` slows every step, `-speechMemory <MB>`, `-speechPlace none|device|computer`. UI test: `SpeechThere` (`docs/testing.md`).
- **No old iPhone was at hand**: the limits (400 ms, 350 MB) are ours by reckoning, the slow phone was only played with `-speechStep`.

## Models to choose from (Dec 31, hgm-b2f4zt)

The user: "there has to be a choice of the model, in the settings or somewhere… let only GigaAM work on the iPhone for now, the others run on the computer. But I'll see how the others do… we'll take both, and write there that this model is good for this, that one for that, knows these languages".
So this is a setting for taste on purpose, against the rule of CLAUDE.md, "One way of working": it's the user's own decision. Settings › App › Dictation opens the list (`Views/SpeechModels.swift`).

| | good for | where | size | licence |
|---|---|---|---|---|
| `gigaam-v4` | Russian with English words and terms | the device or the computer | 483 MB / 292 | MIT |
| `gigaam-multilingual-v2` | 21 languages of Europe, Central Asia, the Caucasus, several at once | the computer | 847 MB | MIT |
| `nemotron-3.5` | 28 languages, among them those the others don't know: zh ja ko ar hi uk tr vi… | the computer | 720 MB | OpenMDW 1.1 |

- **The list is the server's**: `hearModels` in `backend/hearing_files.go`, one entry a model (its texts in two languages, languages, memory, files), sent in `GET /api/hearing`. The apps show what they get, so a new model needs its files on the relay and an entry, no new app. The first in the list that knows a language is the one suggested for it: the order is by quality.
- **What's chosen is the device's own** (`SpeechPlace.model`, `languages`), sent with every dictation. Nobody has chosen: GigaAM v4, as before. A tap on a model that's there takes it; on one that isn't asks to download it, and takes it. Only what was asked for is downloaded; one computer can hold several, each is removed by itself.
- **The language**: by default the model finds out itself. Multilingual can be told one or several (`ru-en`), Nemotron one.
- **The first download** suggests by the phone's language: Russian and English GigaAM v4 as before; another one the first model that knows it, with "Other models" beside. `-speechSpoken de` plays such a phone.
- **When the computer is away**, this device's GigaAM v4 steps in only if what's spoken is Russian or English (`SpeechPlace.spare`): in another language it would write nonsense.
- The Mac app has the list too; there GigaAM v4 is always its own, the others are run by the server.
- **What this computer can't**: 4 GB of memory at least for the two large ones (said in the list, the model can't be chosen), 1.5 GB free at the start; a step that takes over 0.625 of its sound. One program a model; one that's been quiet for 30 s ends when another begins.

**Where the files come from**, all by `tools/hear.sh`:
- Multilingual: the ONNX others give out (`ai-babai/gigaam-multilingual-v2-onnx`) hears whole recordings only. `tools/speech/gigaam_multi.py` exports the streaming one (640 ms) with the authors' own code from their weights (the sum is checked), and makes INT8.
- Nemotron: `sherpa-onnx`'s files, 560 ms, INT8, the same byte for byte as in the k2-fsa project's own release. `tools/speech/nemotron.py` adds what `hear` has to know. Eight languages which its card calls ready only after more training (Greek, Hebrew, Thai…) aren't in our list.
- `hear` (`voice/`) finds out from the folder's `model.json` what kind it is; without one it's GigaAM v4. `giga.go` both GigaAMs, `nemo.go` Nemotron with its own reading of the sound (compared with sherpa-onnx's program). Nemotron loses the first word without 0.3 s of silence before it, and the last full stop without 0.8 s after.

**Measured here** (Dec 31, this Mac, three threads of the processor):

| | a step | starts in | memory | words later than GigaAM v4 |
|---|---|---|---|---|
| GigaAM v4, INT8 | 19 ms of 640 | 0.8 s | 0.45 GB | |
| Multilingual, INT8 | 53 ms of 640 | 1.8 s | 1.2 GB | by 0.1 s on average |
| Nemotron, INT8 | 55 ms of 560 | 0.9 s | 1.3 GB | the same |

- **The user's recordings**, 61 of them (30 min, 2157 words) through the server's own way with the gate; how many words are others than GigaAM v4's, which isn't the truth either:
  - Multilingual 5% (`ru-en` 6%), and many of the differences are for the better: "чинивсе" / "чини все", "Озадачу про то" / "А задачу про то". Told `ru-en`, it writes twice as much in Latin letters as v4 (66 words against 28): Claude, workflow, text to speech; but also "Nomaki" for "на маке".
  - Nemotron 14%, and there it's the worse one: quiet speech loses its beginning or whole phrases, words come out that don't exist.
- **Read speech in 23 languages**, 15 sentences each of FLEURS (open, CC BY), errors in words, in characters for zh and ja; the model finding out the language itself / told it. Few sentences, numbers written otherwise count as errors: only for telling the two apart, never to be shown to people.
  - Multilingual: ru 3.5/3.5, en 6.4/5.8, de 4.2/4.5, fr 8.7/7.8, es 3.1/2.8, it 1.1/1.1, pt 6.6/6.3, nl 6.5/5.9, pl 9.0/8.6, ro 9.0/5.7, be 6.8/5.9, kk 4.0/3.6, uz 7.9/9.8, tg 11.0/9.3, hy 6.6/5.2, ka 9.1/9.4.
  - Nemotron: ru 17/15, en 12/10, de 8.7/7.7, fr 16/17, es 5.1/5.1, it 6.1/6.1, pt 7.3/7.3, nl 19/19, pl 21/20, ro 30/28, uk 18/16, tr 14/15, ar 15/15, hi 14/13, ja 11/10, zh 27/28, ko 41/40 (numbers in words, spaces elsewhere).
  - GigaAM v4, the same sentences: ru 5.9, en 8.0.
  - So Multilingual is ahead of Nemotron in every language both know: it's first in the list. Ukrainian found out by itself sometimes comes in Latin letters; told, it doesn't.
- **Not tried**: `hear-2` on Linux and on an Intel Mac (`hear-1` was); the languages by somebody who speaks them; Bashkir, Tatar, Kyrgyz, Turkmen, Azerbaijani and Nemotron's smaller ones by nothing at all.
- Again: `TestHearingArchive` with `LUNOKOD_HEAR_MODEL`, `LUNOKOD_HEAR_LANG`.

## The old way through the computer: kept in the code, used by no app since Dec 28

- Recognition is in steno since Dec 23 (`backend/dictation_steno.go`; the user asked): `~/Dev/steno`, a
  service on this Mac with one GigaAM v4 for all the user's apps, so that Lunokod doesn't hold a second
  one (~2 GB). The backend calls it at `ws://127.0.0.1:8190/v1/stream`, not through steno's relay; the
  app didn't change. The microphone, the panel, the typing and the archive stay here. Its protocol is
  `~/Dev/steno/docs/protocol.md`; it's another project, with its own chat: change nothing there from here.
  - The key: `steno app add lunokod` printed it into `~/.config/lunokod/steno.key` (0600; a scratch
    server takes that one). A new one: `steno app revoke lunokod`, then the same again.
  - steno has the gate and the English words, so it gets all of the sound;
    `"dictation_gate"` in the config goes to it as `gate_db`. **steno puts no words right any more** (Dec 27, its hgm-xhubhc, the user asked): what's said below of terms, `baseTerms` and `chatTerms` is history.
  - A lost connection: the same session goes on. steno restarted: a new session hears everything
    again, and the shown text stays until it has caught up. No steno for 3 s, a refused key or a
    failure: Whisper goes on, and the reason is in the recording's .json (`error`).
  - steno loads the model at the first recording (2-4 s; the words come after) and ends it after 3
    idle hours; the server no longer loads anything at its start.
  - Checked as the phone does it, through the relay to a scratch server (`TestDictationArchive`): all 61
    GigaAM recordings kept by then, word for word as before; the delay against Lunokod's own GigaAM on
    326 words of 6 recordings at the pace of speech: the same (0.01 s apart on average); the final text 0.2 s after
    Stop, in both; shown text never rewritten.
  - `chatTerms` isn't sent as steno's terms, until the user says so. Tried on the 61 recordings with the
    words of all of each project's chats: without file names 6 replacements, all right (DeepSeek twice,
    OpenRouter, ElevenLabs, GigaAM, "камить" → commit); with them also one wrong, "Homebase" →
    homebase.toml. So, if turned on, leave out words with a dot.
  - The real server has it since Dec 23, 15:30; the first dictation through it was fine, steno's cold start
    included. The user is trying it for a few days; then ask about the terms above and the removal below.
  - `"dictation": "gigaam"` in the config is the way back to Lunokod's own GigaAM, described below. Once
    the user has used steno and said it works well, ask, then remove: `dictation_giga.go`, `.py` and its test,
    `dictation_gate.go` and its test, `sendLive`, `useGiga` in `main.go`, `tools/giga-setup.sh` and the state
    folder's `gigaam/` (1.2 GB). Keep `gigaModel`, `installed` and Whisper's model.
- Dictation (`backend/dictation.go`, `Net/Dictation.swift`, the mic in `Composer`): the phone
  streams 16 kHz PCM in 0.15 s pieces (`POST /api/dictation/:id` {offset, audio}), each
  answered with the text so far. The Mac gives them to GigaAM v4 (the user asked, Dec 22; until steno in
  `backend/dictation_giga.go`): Sber's model, free, on this Mac's graphics chip, in a Python process
  (`dictation_giga.py`, ~2 GB, 4 s to start, loaded with the server, ended after 3 idle hours),
  installed by `tools/giga-setup.sh` into `gigaam/` in the state folder. It was compared on the
  user's own 21 recordings of that day (10 min): words ~0.5 s after they're said and never
  rewritten (OpenAI ~1.0 s), the text about as good as OpenAI's; its weak spot is English, written
  in Russian letters ("Лайф Транскрайб от Опен Аай"), which steno's `baseTerms` puts right: add
  what turns up. When it fails, Whisper goes on. ElevenLabs' Scribe v3 Live ($0.22 an hour) lost: it
  rewrites all the time and writes every "э-э-э"; with `no_verbatim` it drops real words. Soniox
  ($0.12 an hour) wasn't tried: its least top-up is $10. `"dictation"` in the config: `"whisper"`
  for Whisper alone, else steno. Tests and scratch servers use the real steno too (the user
  asked, Dec 22; it was Whisper), and with no `models` in their `LUNOKOD_STATE` the installed Whisper (`installed`).
  `LUNOKOD_STENO_URL=ws://127.0.0.1:1/` on a scratch server is steno not running. `TestDictation` fails if Whisper had to step in, and keeps nothing
  in the real archive. `TestSteno*` run against a stand-in server, `TestGiga*` a stand-in process.
  OpenAI's `gpt-live-transcribe` did it for a few hours on Dec 22 ($0.017 a minute, ~1.0 s to a
  word) and was taken out that day (the user: not needed now); the code is in git before that,
  `backend/dictation_live.go`. The rule from then stands: nothing from a chat (`chatTerms`) goes to
  an outside service, and tests don't spend money. `LUNOKOD_DICT_ENGINE=whisper` with `TestDictation`
  tries Whisper alone; `TestGigaDies` checks it takes over.
  Quiet isn't given to the live model (steno's `gate.go`, from `backend/dictation_gate.go`; the user asked, Dec 22): a TV in the room was
  written down as their words when they stopped to think. Their voice is at -30...-45 dB, the TV at
  -57...-68, the line at -50 (`"dictation_gate"` in the config); 0.3 s before a voice and 0.8 s
  after it go too, then 1 s of pure silence (the model writes a word ~1 s after it's said, and only
  while sound comes: the last word before a pause stayed out until the next one, and the user said
  it twice), the first 0.2 s doesn't open it (the tap clicks, as loud as a voice), and with no
  voice at all everything goes at Stop. A word missing? Look at its loudness in the kept recording
  first: "Это было интересно" turned out to be the TV's. `TestVoiceGate`.
  A dictation that broke off is forgotten after `hearTTL` whether a program of speech runs or not (`sweepWhileHeard`): eight left behind meant "too many at once" till a restart. `TestSeamHeardForgotten`.
  **Recordings are kept only with `"keep_dictations": true` in `config.json`** (Dec 31, hgm-k6ehrr): the user's own Mac has it, for comparing models, and nobody else ever will by
  themselves: no setting in the app, not said anywhere to people. Without it the sound is recognized and forgotten. What was kept before stays, `lunokod dictations` shows it.
  There every dictation of this old way is kept (`backend/dictation_log.go`; the user asked, Dec 22): the original audio
  and a .json (text, engine, seconds; some of Dec 22's have OpenAI's bill) in `dictations/<day>/` in the state
  folder, dropped ones too; `lunokod dictations [days]` sums up the days. ~2 MB a minute, never
  deleted. Real recordings to try settings on; ask before sending them to any outside service.
  From a word said to a word shown, besides the model (measured Dec 22): the pieces' step half of
  itself each way (it was 0.5 s, now 0.15), the relay ~33 ms there and back from the Mac; typing
  lasts as long as the usual gap between bunches.
  The phone logs its round trips after each dictation (`probe.log`: "dictation: N pieces").
  Whisper: the Mac runs whisper.cpp's `whisper-server` (started on demand
  on port 8188, stopped after 15 idle minutes; the model, large-v3-turbo q5 as in
  another project of the user's, in `~/Library/Application Support/lunokod/models`), forced to Russian.
  Past 20 s it commits a part at the quietest moment, so a pass re-reads only the tail. The hint
  (`chatTerms`) is the chat's code words, written as a sentence: as a bare list, Whisper copied
  it and wrote everything in lowercase without full stops. The microphone starts before the Mac
  answers (nothing lost to the round trip). The composer's box itself becomes
  the dictation (`DictationText`, `DictationStatus` in `Views/DictationPanel.swift`): large text in
  place of the field, a row with the cross, the voice's
  bars and time, Stop and Send. In the field as it was, it was hard to see; a panel over the empty
  field looked silly (the user, Dec 22). The words go where the cursor was when the mic was tapped,
  or replace the selection (`Splice`, the user asked, Dec 22; `FieldCursor` reads UITextView's own
  range, SwiftUI's TextSelection keeps stale indices), the text around shown dimmer; there, in the
  middle of a sentence, a Russian word loses its capital (unless only the capitalized form is in
  iOS's dictionary: a name) and the words their last full stop. At the end of the text they go in as
  heard. `DictationPanel/testCursor` and `testSelected`. Stop puts the text into the field, the cross drops it; what's heard is kept in `Drafts`
  meanwhile. A bunch of words is typed out letter
  by letter, evenly (`Typing`; the user asked: whole bunches came in jerks), starting at once; a
  correction takes the old text's place with no effect. Whisper re-reads up to 20 s
  at every pass and rewrote finished sentences (stop to comma, Russian to English and back), so
  each reading is laid over the shown text (`SteadyText`, in the app): the last 3 words and new
  ones at once, further back case and punctuation never change and another word needs 3-5 readings
  in a row; Stop gives Whisper's own final text. It types in an overlay on a box of
  a set height: in the layout, each frame measured the composer's field again (6 fps with a long
  text in it). Tried the same day and taken back (the
  user: it jumps, then: it's slower too): words as views that glide and flash mint, and showing
  only what two readings agree on (~0.7 s later).
  The panel's text isn't a
  ScrollView: following growing text, it left the last line cut in half; the layout holds the
  bottom and a drag pulls older lines back. After a part is committed the Mac answers with the
  text from before it (`settling`) until the tail is read again, or the last lines vanished for a
  moment. `DictationPanel` drives it (`TEST_RUNNER_LUNOKOD_WAV=<16 kHz mono wav, 25 s or more, a
  plain 44-byte header>`; `say -v Milena -o` makes one silently). Recording stays in
  `.measurement`, iOS's least processed: Apple's voice processing with Voice Isolation was tried
  (a371fe1, 7a2ff2e; the user asked, Dec 22) and taken out, it picked up a YouTube video the plain
  microphone left alone (likely its automatic gain raising quiet sounds between words). The Mac app needs the audio-input entitlement
  (hardened runtime, `LunokodMac.entitlements`). `-demoDictate <s> -demoDictateFile <wav>` (Debug)
  dictates a file in the simulator; don't play test audio through the speakers (the user hears
  it). `LUNOKOD_DICT_WAV=<wav> [LUNOKOD_DICT_CHAT=<id>] go test -run TestDictation -v` streams one
  through the server at real pace.

## Voxtral Realtime, compared and not taken (Dec 22)

Mistral's streaming model, on the user's 49 recordings of that day (29 min), all on this Mac, the same
0.15 s pieces through the same quiet gate. GigaAM stays. The only open weights are
`Voxtral-Mini-4B-Realtime-2602` (Apache 2.0, 13 languages with Russian), deprecated by Mistral on
Oct 31; "Realtime 3" is listed with an API price only, no weights found. Run with `mlx-audio` 0.6.13.

- Beginnings: Russian speech is sometimes taken for English or lost. "Ну короче, не знаю, вот такая
  модель..." became "Oh, good Russian, you know, I'll tell you about that...", "Погас экран" became
  "Ага, сакрам". It's the model: full precision and no gate didn't cure it, and a second
  implementation (`voxmlx`) has it too. No setting for the language was found in either library.
- Lag from a word's end to its text, on the same 3 recordings: GigaAM 0.6 s (90% within 0.9), Voxtral
  0.9 s (1.5-1.7) at its 480 ms delay. Neither rewrites shown text.
- Computing: GigaAM ~30 times faster than speech, Voxtral ~2, with stalls of 1-2 s (the Mac was short
  of memory then, so an idle one may do better). Loading 2.5 s and 2-6 s; memory ~2 GB and ~4 (4-bit) to
  ~6 GB (8-bit).
- English: Voxtral writes more of it itself (workflow, API, VPN, OpenAI, Eleven Labs), but "Claude" as
  "клод", "колода", "код", so it would need `fixTerms` too. Full stops: it puts more, often in the
  middle of a sentence.
- The 4-bit conversion on Hugging Face keeps the word table uncompressed; quantizing it halves the time.

## Not done yet

Dictation and voice, talked over on Dec 22 (prices of that day):

- A pause button.
- More words for steno's `baseTerms`, seen in the Dec 22 recordings: "апи" (API), "ВПН" (VPN), "левен лапс" (Eleven Labs).
- The phone straight to the Mac over Wi-Fi, past the relay: a round trip is 0.10 s now, so nothing
  for dictation; it would help with large files, and at home when the relay is down.
- **Models by an API**, with the person's own key (the user, Dec 31: "maybe later, if it's convenient for somebody"). Then the rule that no sound leaves the person's own computers gets an exception, to be said beside such a model and before the first dictation. An entry in `hearModels` of another kind.
- **The two models for many languages on the phone itself**: nobody tried. Both have some three times the parameters of GigaAM v4, so first a Core ML version that streams, its memory and speed.

**Turned down: talking to Claude hands-free** (the user, Dec 31, asked whether to make it: "Нет, хватит чтения вслух", no, reading aloud is enough). Don't offer it again. It was thought of with `gpt-live-1.2` as the voice
($0.05 a minute, and what Claude says would go to OpenAI), then for free with GigaAM and the system's voice. Answers read aloud stay, below.

## Answers read aloud (Dec 31, hgm-uqu8pf)

A speaker beside the copy button under an answer (`AloudButton`), then pause there, and pause with stop in a capsule at the chat's top, in the list and in a task's session (`AloudPill`): reading goes on wherever
the user is. All of it is `Voice/Aloud.swift`; the system's own voices (`AVSpeechSynthesizer`), on the device, free. OpenAI's read-aloud models (`gpt-4o-mini-tts`, `tts-1`) shut down on Jan 6, 2027, and nothing paid is to be used.

- **What's read**: the words after the answer's last step (`ChatModel.lastWords`), not what was said between the steps; copying takes all. No code blocks, tables, pictures, ready answers. In a line: a path is its last part, an address its site,
  numbers of commits and tasks and emoji are left out (`AloudText.clean`).
- **Russian and English**: the Russian voice reads one or two English words in a Russian sentence itself, three in a row and more go to the English voice, an answer without a Russian letter wholly. Measured with Milena and Samantha on the Mac, written
  down by Whisper: "background session", "pull request", "deploy", "settings" were understood from Milena; a change of voice at each word made each a sentence of its own ("Файл. Chat Rose Swift. Кнопка. Copy.") and took 35 to 45% longer.
  Rarer words Milena gets wrong ("worktree", "discuss"). SSML's `<lang>` isn't a way: the speech ended at the first one.
- **The other six languages** of the interface (hgm-ss3yz7): one language for the whole answer, told on the device (`AloudText.tongue`): Japanese and Korean by their letters, the rest by `NLLanguageRecognizer`, held to our languages.
  Below 0.8 it's the interface's language (with the Russian one English, as before). Measured: whole sentences 0.99 and more, "Pronto." 0.79. English words inside stay with that voice, Russian letters go to the Russian one.
  Other languages (Italian, Chinese) aren't told apart: they get one of these voices.
- **The voice** is the best the device has: the system's plain one until the person downloads an enhanced one (Settings, Accessibility). No setting for it. Siri's voices aren't given to apps.
- **Locked screen**: `UIBackgroundModes: audio`, the session `.playback`, play and pause there and on headphones. The connection to the computer is closed in the background as ever, so notifications come.
- **Interrupted** by a call: paused, on by itself if the system says so, from the start of the sentence (after a cut the synthesizer isn't trusted to go on). Headphones taken out: paused. Dictation stops the reading, and nothing is read while the microphone is open.
- To try it: UI test `ReadAloud`, no server; `-demoAloudMute YES` keeps it silent, the simulator plays on the Mac. `AloudTests` has the texts.

## No recognition, no microphone (Dec 25, hgm-h4yjjq)

The user: many won't need dictation at all. The server says in the list whether there's anything to recognize with (`dictation`, `canDictate` in `dictation_steno.go`): steno's key together with
`~/.local/bin/steno` (a key alone may be left from a removed steno), or Whisper's model with `whisper-server`. It looks for files only, so a steno that's restarting doesn't blink the microphone away.
Since Dec 28 no app asks it: every device recognizes by itself and always has the microphone.
The app keeps the answer between launches (`AppStore.canDictate`); a server that doesn't say has the microphone. It's told with the next change of the list or a new connection: whatever installs steno
from the app has to send the list afterwards. Checked by `TestCanDictate`.

## Cut off: a call, Siri, an alarm, a headset (Dec 31, hgm-7aj4x5)

On the iPhone and iPad these stop the engine without an error; the app went on showing that it listens, and what was said was lost. Now (`Net/Microphone.swift`, `check` and `listen`; the rule alone, by a clock from outside, `Net/MicrophoneCut.swift`, `CutTests`):

- **The sound is watched**, four times a second, as on the Mac: 0.7 s without it, or 1.5 s after opening, and the microphone is opened anew. That covers a headset, a changed setup, the audio service started anew. It isn't opened at the notices of a changed setup:
  opening changes the setup itself, and it went round in a loop once (7a2ff2e). Only one place opens it, `check`, never a notice; a try that failed is followed by the next after a second.
- **From the system's notices** only who has the microphone: taken away (`interruptionNotification`, began) closes it and nothing is tried while it's held, so as not to cut off an alarm; given back (ended) opens it, whatever the notice says of resuming.
  The iPhone doesn't always say "ended": so there's one try each time the app is in front again. "Taken" because a headset went away (`routeDisconnected`) has no end and is opened at once.
- **What the user sees**: "Not recording" in pink in place of the time, a warning tap of the phone, and with no words yet "Goes on by itself once the microphone is free". It counts as back only when sound comes, not when it opens. A headset changed quickly shows nothing.
- **Given up** after two minutes of being held (nobody expects to be recorded after a long call), or ten seconds of trying with nobody holding it. Then all that was heard is recognized to the end, goes into the field, and a message says why; it isn't sent by itself.
  Stop and Send work meanwhile as always. A call answered on the full screen puts the app in the background, which ends the dictation as before, with its text in the field.
- Half a second of silence goes in where it was cut, so that a broken word and the next one don't become one.
- To try it: `-demoDictateFile <wav> -demoDictateCut <s> [-demoDictateBack <s>]` (Debug): the file stands in for the microphone, and the app sends itself the notices. UI test `DictationCut` (`LUNOKOD_CHAT`, `LUNOKOD_WAVS` with long.wav), server and tie by `tools/speech-there.sh`.
  A simulator has no calls, no Siri with the microphone, no headsets: which notices a real iPhone sends, and in what order, wasn't seen. The app's log says it: `microphone: taken away, reason ...`, `given back`, `goes on`, `given up`.

## The microphone on the Mac (Dec 27, hgm-k2xjxy)

Dictation in the Mac app said "No microphone" with the microphone there and allowed. The cause: the audio session's category was
left out on Mac Catalyst (since the Mac app began), and without one the session is for playing only: AVAudioEngine's input is
0 channels at 0 Hz ("AUIOBase Initialize error=-50" in the system's log, macOS 27.2.1). No recording by the Mac app before that night was found (the
app's log begins that evening, the system's keeps no more), so it isn't known whether an older macOS forgave it. `.record` is set there now.

`Net/Microphone.swift` has the microphone, one object for each dictation; `Dictation` only takes the sound from it.

- Ways, one after another until one opens: the engine, the engine again after 0.25 s, and on the Mac each microphone straight from CoreAudio (`MacMicrophone`, an IOProc, past the
  audio session): the default one, other real ones, an iPhone's last. Virtual ones only if one is the default: they'd record silence.
- AVCaptureDevice and `availableInputs` know nothing on Catalyst but one "Microphone"; CoreAudio's `AudioObject...` calls do work there and list the real ones.
- On the Mac, while recording (the iPhone: above): no sound at all for 1.5 s takes the next way, sound that stopped for 0.7 s opens it again from the first. It watches the sound,
  not the notices of a changed setup: reopening at each of those went round in a loop on the iPhone once (7a2ff2e).
- "No microphone" only if there is none; else "The microphone is there, but it didn't turn on (code)". Each failed way goes to the app's log with its code (`microphone: way 0, ...`).
- **To check it on the Mac** without the user's window: `open -g -n <the built Lunokod.app> --args -demoMic /tmp/mic.txt` (Debug). Before any window or connection it opens the
  microphone in every way, also after a cut-off engine, after failed ways and after playing (silence), writes how much sound came and its peak (never the sound), and quits, in 25 s. The build signed as the
  app has the app's own permission, so macOS asks nothing. The iPhone's microphone isn't opened. Not in the simulator without need: it takes the Mac's microphone, and macOS may ask for it.
