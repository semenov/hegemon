# Dictation and voice

- Dictation (`backend/dictation.go`, `Net/Dictation.swift`, the mic in `Composer`): the phone
  streams 16 kHz PCM in 0.15 s pieces (`POST /api/dictation/:id` {offset, audio}), each
  answered with the text so far. The Mac gives them to GigaAM v4 (`backend/dictation_giga.go`, the
  user asked, Dec 22): Sber's model, free, on this Mac's graphics chip, in a Python process
  (`dictation_giga.py`, ~2 GB, 4 s to start, loaded with the server, ended after 3 idle hours),
  installed by `tools/giga-setup.sh` into `gigaam/` in the state folder. It was compared on the
  user's own 21 recordings of that day (10 min): words ~0.5 s after they're said and never
  rewritten (OpenAI ~1.0 s), the text about as good as OpenAI's; its weak spot is English, written
  in Russian letters ("Лайф Транскрайб от Опен Аай"), which `gigaTerms` / `fixTerms` puts right: add
  what turns up. When it fails, Whisper goes on. ElevenLabs' Scribe v3 Live ($0.22 an hour) lost: it
  rewrites all the time and writes every "э-э-э"; with `no_verbatim` it drops real words. Soniox
  ($0.12 an hour) wasn't tried: its least top-up is $10. `"dictation"` in the config: empty is
  GigaAM, `"openai"`, `"whisper"`. Tests and scratch servers use the real GigaAM too (the user
  asked, Dec 22; it was Whisper): with no `gigaam` or `models` in their `TOWER_STATE` they take the
  installed ones (`installed`), nothing to link, and a scratch server loads the model at the first
  dictation, not at its start. `TestDictation` fails if Whisper had to step in, and keeps nothing
  in the real archive. `TestGiga*` run against a stand-in process.
  With `"dictation": "openai"` (the default for a few hours on Dec 22) they go to OpenAI's
  `gpt-live-transcribe` (`backend/dictation_live.go`; the key in `~/.openai_token`, $0.017 a
  minute): words come as they're said and shown ones are never rewritten, "commit" and "Claude"
  come out in English. Only the audio, a fixed word list (`liveTerms`) and a fixed prompt (`livePrompt`: finish sentences with a full stop) go there: the user said
  not to send the chat's hints (`chatTerms`), so never add anything from a chat. On any failure
  (no network, no money, a dropped connection, no final text in 8 s) the same dictation goes on
  with Whisper, below, from its start; the log says which one did it. **Tests don't spend money on OpenAI** (the user asked, Dec 22): under `go test` and on
  a scratch server (`TOWER_STATE` set) OpenAI is off (`mayPay`). Only when OpenAI's
  dictation itself is being worked on, set `TOWER_DICT_OPENAI=1`, on short clips, and say what it
  cost. `TestLive*` run against a fake server, for free; `TOWER_DICT_OPENAI=1
  TOWER_DICT_URL=ws://127.0.0.1:1` with `TestDictation` checks the fallback to Whisper, for free.
  Quiet isn't sent to either live model (`backend/dictation_gate.go`; the user asked, Dec 22): their TV was
  written down as their words when they stopped to think. Their voice is at -30...-45 dB, the TV at
  -57...-68, the line at -50 (`"dictation_gate"` in the config); 0.3 s before a voice and 0.8 s
  after it go too, then 1 s of pure silence (the model writes a word ~1 s after it's said, and only
  while sound comes: the last word before a pause stayed out until the next one, and the user said
  it twice), the first 0.2 s doesn't open it (the tap clicks, as loud as a voice), and with no
  voice at all everything goes at Stop. A word missing? Look at its loudness in the kept recording
  first: "Это было интересно" turned out to be the TV's. `TestVoiceGate`.
  Every dictation is kept (`backend/dictation_log.go`; the user asked, Dec 22): the original audio
  and a .json (text, engine, seconds, what OpenAI billed, our cost count) in `dictations/<day>/` in the state
  folder, dropped ones too; `hegemon dictations [days]` sums up the days. ~2 MB a minute, never
  deleted. Real recordings to try settings on: that costs the user money, ask first.
  From a word said to a word shown (measured Dec 22): the model ~1.0-1.3 s after the word's end
  (the user's own four dictations: 1.04 s), the pieces' step half of itself each way (it was 0.5 s, now 0.15),
  the relay ~33 ms there and back from the Mac; typing lasts as long as the usual gap between bunches.
  Tried and not taken: `delay: low` (0.3 s sooner, the first word 0.4 s, but new mistakes on the
  user's recordings: "So есть получается" for "То есть получается"), and a connection to OpenAI
  opened ahead (it takes 0.75 s, but the model catches up with the backlog: 0.15 s gained).
  The phone logs its round trips after each dictation (`probe.log`: "dictation: N pieces").
  Whisper: the Mac runs whisper.cpp's `whisper-server` (started on demand
  on port 8188, stopped after 15 idle minutes; the model, large-v3-turbo q5 as in
  `~/Dev/voice-assistant`, in `~/Library/Application Support/hegemon/models`), forced to Russian.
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
  moment. `DictationPanel` drives it (`TEST_RUNNER_TOWER_WAV=<16 kHz mono wav, 25 s or more, a
  plain 44-byte header>`; `say -v Milena -o` makes one silently). Recording stays in
  `.measurement`, iOS's least processed: Apple's voice processing with Voice Isolation was tried
  (a371fe1, 7a2ff2e; the user asked, Dec 22) and taken out, it picked up a YouTube video the plain
  microphone left alone (likely its automatic gain raising quiet sounds between words). The Mac app needs the audio-input entitlement
  (hardened runtime, `HegemonMac.entitlements`). `-demoDictate <s> -demoDictateFile <wav>` (Debug)
  dictates a file in the simulator; don't play test audio through the speakers (the user hears
  it). `TOWER_DICT_WAV=<wav> [TOWER_DICT_CHAT=<id>] go test -run TestDictation -v` streams one
  through the server at real pace.

## Not done yet

(Since then dictation went to GigaAM, which is free: the price below is OpenAI's.)

Dictation and voice, talked over on Dec 22 (prices of that day; the user is happy with how it
works, not with the price: about $4 a month at 8 minutes a day, before quiet was left out):

- A second pass after Stop with OpenAI's `gpt-transcribe` over the whole recording ($0.0045 a
  minute more): better full stops, 1-2 s of waiting, the text may change once. The user: not for
  now. It's on OpenRouter too (`/api/v1/audio/transcriptions`, finished recordings only), with
  others (Voxtral, Scribe); the live model isn't. The cheaper kind, Whisper live and
  `gpt-transcribe` at the end, brings the jumping text back.
- `gpt-live-transcribe` settings not tried: `noise_reduction` (near_field, strength 0-1). It bills
  the seconds sent, returns no price, and never corrects what it wrote. A full stop after a pause in
  mid-thought is sometimes missing; the prompt helped a little at most, and the user let it be.
- A pause button.
- The phone straight to the Mac over Wi-Fi, past the relay: a round trip is 0.10 s now, so nothing
  for dictation; it would help with large files, and at home when the relay is down.
- Claude's answers read aloud: a play button under an answer, without code and tables; iOS's own
  voices first (free). OpenAI's read-aloud models (`gpt-4o-mini-tts`, `tts-1`) shut down on
  Jan 6, 2027; `gpt-realtime-2.1-mini`, their replacement, converses and may reword.
- Talking to Claude hands-free, `gpt-live-1.2` as the voice ($0.05 a minute): a large project, and
  what Claude says would go to OpenAI.
