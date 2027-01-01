# Dictation in a browser

The page itself: `docs/web-app.md`.

hgm-n97uqj, Dec 31; `docs/web-dictation.png`. The rules are `docs/dictation.md`'s; what's here is after Android's `Dictation.kt`, `Splice` and `Speech.kt`: a rule changed there is changed here too.

- **The computer recognizes**, by the same `/api/hearing` as for a phone; nothing for the page in the server but the list `webHere`. Never the browser's own `SpeechRecognition`: Chrome's sends the voice to Google.
- **No model in the browser itself**: tried on Dec 31, it works, and isn't worth it: `docs/web-speech.md` (numbers, what the policy would lose, where 252 MB would lie). No model on the computer: the page offers to download it there.
- The model's text is raw. Only at the seam with what the field had: a space, a small letter, a full stop dropped in the middle of a sentence (`model/splice.ts`).
- `model/dictation.ts` is all of it but the sound: pieces, breaks, a server started anew (404: all again), a microphone taken away, what's stuck. Its clock comes from outside, so `web/test/dictation.test.ts` goes through minutes at once.
- `net/mic.ts`: the microphone without the browser's cleaning for calls, an AudioWorklet out of a file of its own (`public/mic.js`: `script-src 'self'` lets it in, a `blob:` it wouldn't), 16 kHz by our own `Resampler`.
- **On the screen** (`views/dictating.tsx`): the panel stands in the field's place; Stop is where the microphone was, so a second press never sends. Enter sends, Esc stops and the words stay, the cross drops them.
- **It goes on in a hidden tab**, two minutes after the last new word at most. Another page of ours or another field ends it, and the words wait in the draft of the field they were said to. A new version of the page waits till it's over.
- Where the sound goes is asked about first only when the page isn't from this computer (`speech.here`): here it never leaves it. The model and languages are this browser's own choice, `#/settings/dictation`.
- **From other devices too** (hgm-bmyzds, Dec 31; the user's yes, told that a replaced page could listen while it's open). The same, sealed through the relay. Taking the browser off its computer takes the consent back.
  What's shut: `DELETE hearing`, removing a model or stopping its load, is for the page on the computer (`webHere`), as a model is every device's. `Permissions-Policy: microphone=(self)`: no frame gets it.
  A server from before it answers 403, and the page says to update Lunokod there.
- **A slow way**: a piece lost halves the next, one that's quick (8 s) lets it grow again up to 10 s of sound: else on under 10 KB/s the same large piece would run out of its 40 s for ever.
- The screen stays on while the microphone does (`navigator.wakeLock`): a phone gone dark takes the microphone from the page.
- **What stays**: the browser remembers its leave for the microphone by the address, `http://127.0.0.1:47434`. A program that has taken the port while the server is off could then listen without a question. Who minds gives the leave for one time.

## Safari asks again

hgm-qq9knj, Jan 1 (the user: "why does it ask for the microphone each time I dictate?"). Read in WebKit's source (`UserMediaPermissionRequestManagerProxy.cpp`, main), and looked at in Safari of iOS 27.3's simulator:

- **Within one open page it isn't asked at every `getUserMedia`**: the answer holds after the tracks stop and when only `#…` changes, until ten minutes without the microphone (`InactiveMediaCaptureStreamRepromptIntervalInMinutes`), or a day of it on end. A page loaded anew by the person, or by Safari that had dropped it, asks again.
- **We can't make it longer**: only a microphone kept on would hold it, with the sign of recording lit. Not done, on purpose.
- **Only the person can, for good**: the button left of the address → Website Settings… → Microphone → Allow. Seen: it holds over a new load and Safari started anew (chosen and Done pressed; Safari killed a second after the choice had lost it once).
  The names in all languages are Safari's own, from the simulator's `SafariServices.framework/<lang>.lproj`. On iOS 26, by others' word, Website Settings is under More.
- **A page on the Home Screen has a leave of its own**: it asks though Safari allows the site, and has no such menu. WebKit's [bug 215884](https://bugs.webkit.org/show_bug.cgi?id=215884) says it asked there at every change of `#…`; not tried on 27.
- So once for good (`mic-tip` in `localStorage`), after the first dictation Safari asked before, the page says that path: `Voice.tip`, `forgetsLeave`. Not in other browsers, nor on the Home Screen, where it couldn't be followed.
- Our own question of consent is kept (`speech` in `localStorage`, `agreed`) and comes once; only taking the browser off its computer brings it back.
- To look at Safari's leave without the microphone: `navigator.permissions.query` tells it. The simulator's microphone is the Mac's, not a made-up one. The menu has the row only on https (a certificate of one's own: `simctl keychain add-root-cert`).

## How it moves

Since Jan 1 (hgm-mnhygz; the user: "the same jerking of the text as on Android"). Not the recognition: the text that comes only grows. Both pages drew it so, whatever the network; worse than Android (`docs/android-dictation.md`, How it moves). Counted on `say`'s voice, 33 s, before and after:

- **The box jumped a line up, down and up again** (28, -28, 28 px in three frames) with every second line: new words were laid out a frame before the typing heard of them, then taken out again. Now a line comes in some 14 frames, 4 px at most in each; at 800 ms there and back whole lines come at once, still gliding.
- **The last four letters went dim** with each bunch of words. Now none: `model/typing.ts`, after `Typing.kt`. A word heard otherwise is changed in its place, and those after it stay (`kept`); the phones don't have that, their text only grows.
- **All of the text is laid out at once**, and letters on their way are only painted paler by the [CSS Custom Highlight API](https://developer.mozilla.org/en-US/docs/Web/API/CSS_Custom_Highlight_API), `::highlight(coming-0…11)` in `dictation.css`. Never a `<span>` for a letter: the browser then lays the line out otherwise and letters shift. A browser without highlights shows the words at once.
- **One number, `high`, for the box and for the text in it** once it's full; a spring as on Android. What we scrolled to is remembered: anything else is the person reading above.
- **After Stop the feed lost its end**: the field was measured at height 0, so the feed grew for a moment and was cut short. Its row is held open meanwhile (`composer.tsx`). The field shows its last words, not its first.
- **After Stop the text stands across the field too** (hgm-wu2zej), as any draft that doesn't fit into the one row beside the buttons: `fit` in `composer.tsx` gives the row the class `tall`, and the buttons go below, where the panel had them. Before, at 390 px it became a column of two or three words.
  Whether it fits is always asked of the narrow row, also when it's wide now: else it would go there and back at the edge. The same elements, moved by the style only, so the cursor and the focus stay.

To see it: `tools/web-typing.mjs`, either page, any width, with a delay of the network; its frames and its numbers. Three stands at once with `STAND=`, some 50 s. Seen in Chromium at 390 and 1440, in Playwright's WebKit at 390; not in Safari on a real iPhone.

## Trying it

- Dictation, Dec 31, on a scratch server with the real model (`LUNOKOD_HEARING`, a local relay with the models for the download, as `tools/speech-there.sh` has it): Chromium at 1440, 1000 and 390, WebKit (not Safari itself) once. Stop, into the middle, Esc, the cross,
  Enter, a refusal, the download, the server gone in the middle and back: not a word lost. **Not with a real microphone**: Playwright's Chromium hangs in `getUserMedia` on this Mac even with its fake device, so `MediaDevices.prototype.getUserMedia` was replaced by a stream of a recording.
- From other devices (hgm-bmyzds, Dec 31), a scratch relay and server: Chromium at 1440, WebKit at 390, Safari of the iPhone's simulator, a recording for the microphone in all (the simulator's own is the Mac's). The download, the consent, the relay gone in the middle of a phrase, the computer away: no word lost.
  Safari there can't keep the browser's X25519 key (hgm-66z5ym), so a trial build kept it otherwise. It gives the screen's lock only soon after a tap. The real question about the microphone wasn't seen.
- On the real address after it went out (Dec 31), a scratch server on the real relay, the model downloaded from it, Chromium at 1440 and WebKit at 390: the browser cut off and the server stopped in the middle of a phrase, both back in 5 s, no word lost.
