# The film about Lunokod

A film in Russian and in English that makes one want it, told in the first person, made anew by one command as often as wanted (the user, Dec 31). The screens are
the real app's; the computer, the projects and the agent behind them are made up, no model is called and no limit is used.

## What it tells, and why so

The first film taught: install, pair, a garden on the palm. The user: "it has to sell… you can quickly make the projects you never got round to…
what bakery, that isn't testosterone… wow, I'll install this now and make a mega startup". And: "interesting too", "stylish". So:

- **Upside down**: what came of it first (`wow`), then how it's without the app (`before`), then the story, and installing in ten seconds at the end (`you`).
- **One project from a wish to a thing**: "Захвати город", a game for the iPhone and the watch where one captures a city by running round its blocks.
  What the app can do is shown when the story needs it: tasks from one message, three at once, a step, a question with an answer in one touch, the feed, usage, another project.
- **The contrast that carries it**: before, one sits by the chat and waits; now one throws tasks in and goes out, and has it all on the phone.
- Promised is only what the app does. No numbers, no "thousands of users", no other product by name. That one's own apps need a Mac with Xcode stands on the screen (`note`).

```sh
tools/film.py                     # whatever is out of date: voice, shots, picture -> ~/.lunokod/film/film.mp4
tools/film.py --scene away        # that scene alone -> ~/.lunokod/film/scene-away.mp4
tools/film.py voice away-icon     # the voice alone (a piece, a scene or all); then the files are in ~/.lunokod/film/voice
tools/film.py read away           # how the voice read each piece, with the stresses it chose
tools/film.py hear                # the speech recognizer listens: which words it heard otherwise
tools/film.py shoot city          # that take anew (none named: all), after a change of the app; `shoot new`: only those out of date
tools/film.py list                # pieces, their lengths, what's to be shot
tools/film.py web                 # the finished film for the site, 29 MB of 59: film-web.mp4, and film-web.jpg from film.jpg (that one is picked by hand)
tools/film.py --in en ...         # any of these in English -> ~/.lunokod/film/en/film.mp4; the Russian one isn't touched
```

A new text or stress takes from a quarter of a minute to a minute and a half (its piece and its scene); everything from nothing, about a quarter of an hour. Longer than ten
minutes in a task: `lunokod task run`. Voice, takes and films lie in `~/.lunokod/film`, never in git.

## On the site

It stands on https://lunokod.app/ru/, right under the first screen (hgm-cbatrs, Dec 31; the user: "yes, but without the caption" that the game was made for the film),
and the English one on the seven other pages (hgm-tp497w): `tools/film.py --in en web` makes `~/.lunokod/film/en/film-web.mp4` and its `.jpg`, on the server it's `/media/film-en.mp4`.
No note about the game in it or beside it. The files aren't in git but in the volume `/media` of our server. A new film goes there so, publishing with the user's yes:

1. `tools/film.py web` here, after choosing `film.jpg` (looks for the user's words in the pictures again).
2. `python3 build.py film ru` or `film en` (both without a name) in `~/Dev/lunokod-site`, commit, onto its main. By a task: `lunokod task need lunokod-site`.
3. There, `cd site && homebase volume push ~/.lunokod/film/film-web.mp4 /media/film-ru.mp4 && homebase deploy`. The deploy fails, and the old site stays, if either file is missing or another one.
   The English one: `~/.lunokod/film/en/film-web.mp4 /media/film-en.mp4`. The length on the button is taken from the file; the headings say it in words ("in under three minutes"): change them if it's another.

## What to change where

- **A phrase**: `tools/film/scenes/<n>-<scene>.toml`, `text` of its `[[piece]]`: said, and shown under the picture.
- **A stress, or a word said wrong**: a `say` beside the `text`, the whole piece as it's to be said, `+` before the stressed vowel
  (`цвет+ы`). For a word that's wrong everywhere: `tools/film/words.toml`. Latin letters that aren't there stop the command: the voice skips them.
- **The app's name**: `name` and `name_said` in `tools/film/film.toml`, `${app}` everywhere else. On the screens it's the app's own.
- **The voice**: `[voice]` in film.toml. Another program: one more function in `tools/film/voices.py`. To try a free one:
  `FILM_VOICE=giga/voice_2 tools/film.py hear`.
- **How a piece is said**: `how` = "casual, ironic", in English; ElevenLabs alone understands it. A new `how` is a new recording, for credits.
- **The big words** beside a picture: `big`, `*so*` in the piece's color, `tone` = mint, pink, violet, amber; a title card: `card`; small print: `note`.
- **Several shots in a piece**: two `view`s stand beside each other (the phone and the watch). One after another, of the same take: `parts = [[from, to], [from, to]]` in place of `from` and `to`. A third in a part is its own `look`: the camera cuts to it.
- **Where the picture stands**: `at` = right, left, mac, watch, full, card. A close-up of the Mac: `look` = left, top, right, bottom in shares of the screen; the camera nearer to the phone: `zoom` = [where, in shares of its height; times].
- **A drawn picture** instead of a shot: `draw` = wait, mess, life (`remotion/src/Drawn.tsx`). The look of it all, colors, ground, wipes: `Look.tsx`, from the app's icon (`docs/look.md`).
- **Music**: reckoned by `tools/film/music.mjs`, nobody's and free. `music` = full, calm, none, for a scene or a piece; how loud: `[look]` in film.toml, 0 for none. After a quiet the beat begins at that moment.
- **What's pressed**: `tools/film/takes/<take>.toml`. A `mark` names a moment; a piece's `view` says from which mark to which (`"sent+1.5"`).
- **What the agent says and does**: `tools/film/agent.toml`, played by `tools/claude-mock.py`; its commands are really run, so the task, the
  question, the commits and the game's page are the app's own. A task that asks has to commit first, or the app sends it back.
- **The projects there at the beginning**: `tools/film/stage.py`. A take's `world`: new (no game yet), busy (its tasks go on and on), done (all finished).
- **The game**: `tools/film/city`: `index.html` (streets, capturing), `skyline.js` and `rivals.js` come with the second task. `build.sh` makes of it an app for
  the simulator, one for the watch, and three icons. The last task really installs it there, so the film launches it from the home screen.

## In English

One film, two languages: the scenes, the shots and the look are the same files, and only the words are apart, in `tools/film/en`:

- `scenes.toml`: what's said and written large, by scene and piece. Not a translation word for word. A piece that's new in Russian stops the English command until it has words here.
- `screens.toml`: every Russian text of the stage, the stand-in agent, the takes, the game and the drawings = the same in English. Before anything else the command copies
  `tools/film` to `~/.lunokod/film/en/src` with these put in, and works from there. Russian without a row stops it, and it says which.
- `film.toml`: the voice, the language and locale of the app and the virtual Mac. The name is written `Loonocode` for the voice: said as spelled, it's heard as "Lunacod".
- All that's made (voice, takes, game, montage) is in `~/.lunokod/film/en`, so both can be made again at any time, but not at once: one simulator, one virtual Mac.
- After a change of the Russian film: the words here too, then `tools/film.py --in en`. `hear` listens with Whisper, on this computer; the check at the end looks for Cyrillic as well.
- That check only shows an ordinary English word that is also the name of a project of the user's ("something"): look at the picture it names.
- English is shorter: a question the server takes has a least length (`backend/brief.go`), and with "Pick one." the take `city` hung, the question sent back.
- Another language: a folder like `en`, and a recognizer for it in `hear.py`.

## How the picture keeps up with the voice

A piece is as long as its words and the `pause` after them. Its shot, from mark to mark, goes up to `fastest` times faster than life to fit, or its last
picture is held; if it still doesn't fit, the piece gets longer. So nothing is moved by hand after a new text.

- `tools/film/shoot.py`: phone takes. The simulator of this copy, recorded by `simctl`, pressed by `ios/LunokodUITests/FilmHand.swift`, which notes when and where.
- Such a recording's clock may begin 4 s later than simctl says: each begins with a flash of light at a known moment, and is measured by it (`flash`).
- It also loses 14 or 15 s between the flash and the app's start, nearly each time: seen by the touches (`astray`) and reckoned with. Only if the first of what's shown is missing is the take done again.
- Don't shoot beside a build: the stage's server holds back tasks on an overloaded computer, as it does for the user, and in `desk` all of them stood "not begun".
- `tools/film/mac.py`: takes on the virtual Mac (`docs/vm.md`), by VNC: this Mac's own screen is never recorded. Its pointer isn't in the recording: the montage draws one.
- `on = "page"`: the game alone, wide, drawn picture by picture without a window (`page.mjs`), so it never jerks. `on = "watch"`: a watch simulator made for the take and deleted after it.
- `whole = true` in a take on the Mac: the window over the whole screen, so the tasks stand beside the chat, and the list scrolled to its projects.
- Two stages at once, ports 18471 and 18472 + 100 × the copy's number. `pair` needs the phone and the Mac together and goes last.
- `tools/film/remotion`: the montage, installed by itself into `~/.lunokod/film/node`. A scene that hasn't changed isn't drawn again.
- `tools/film/check.py`: at the end reads what's written in a picture of each second and looks for this computer's user, mail, name and `~/Dev` projects. Found: the command fails.
- `tools/film/sheet.sh <video> <out.png> <sec>...`: pictures side by side, to look at.

Not real in the film, beside the projects: the install command on the phone (`-installShown`) and its name (`-phoneName`), both in debug builds alone; the
subscriptions' usage; the times of the agent's work; on the virtual Mac a `git` by name only, and an agent that is `tools/vm/claude.pl`.

## The voice

ElevenLabs, model `eleven_v4`, the voice Evgeniy: the user chose him from six samples of one phrase (Dec 31; the others: Mikhail, Egor, Kup, Marusya, Alina).

- It takes the credits of the user's plan (Starter). They agreed to samples and to this film's voice, within the credits already paid for; anything beyond that, ask anew.
- The voice of the English film is Haven Sands, American, with some sarcasm in it: the user's choice of six again (the others: Asher, Murph, Mark, Callie, Lucy). 2810 characters.
- The whole Russian film is 24 pieces, 2460 characters with `how`. The command counts at most a credit a character, and refuses if fewer are left. Only pieces that changed are recorded.
- The key lies in `~/.elevenlabs`: never printed, never in git. The text of the film leaves the computer, so nothing of the user's own goes into it.
- `+` before a vowel becomes a stress sign over it. Speed and style don't work in v4; `stability` does: lower is livelier. The cloned voices in the account are real people's: not to be used.
- The recognizer heard every word right; what it marks is numbers and names written another way (5, iphone, mac).

For drafts, free and on this computer: GigaEdge's male `voice_2`, which the user had liked for an assistant. Tried on all 32 pieces of the first film beside Silero v5 `eugene` (Dec 31): both take the stresses, a
recognizer heard 14 and 15 of 444 words otherwise. GigaEdge's were names and numbers written another way, Silero's were real slips (мала for
мало). GigaEdge is MIT; Silero's Russian voices aren't for commercial use. 1.5 s a piece on the processor, nothing leaves the computer.

## Before the first time

1. The app for the simulator: `cd ios && xcodegen generate`, then `xcodebuild build-for-testing -scheme Lunokod -destination "generic/platform=iOS Simulator" -derivedDataPath build/sim -jobs 6 ARCHS=arm64`.
2. For the Mac: `xcodebuild build -scheme Lunokod -destination "platform=macOS,variant=Mac Catalyst" -derivedDataPath build/mac -jobs 6 -allowProvisioningUpdates`.
   Both again after a change of the app, then `tools/film.py shoot`: takes don't notice a new build by themselves.
3. The voice, in `~/.lunokod/film/voices/giga`: `gigaedge-tts-f32.gguf` and `gigaedge-text-ru-f32.gguf` from huggingface.co/amx-community/GigaEdge-TTS-GGUF,
   `yo.dict` and `morph.dict` (Sber's `text/ru`, ai-sage/GigaEdge-Models) in `text`, and in `bin` the release v0.9.9 of github.com/0xShug0/audio.cpp. Silero, if wanted: `voices/silero/v5_6_ru.pt` from models.silero.ai.
4. `ffmpeg`, Node, and the virtual Mac's image (`docs/vm.md`); `hear` takes the recognizer that dictation has installed.
