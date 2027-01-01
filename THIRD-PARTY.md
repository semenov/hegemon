# What isn't ours

Lunokod is under the Apache License 2.0 (`LICENSE`). What's listed here belongs to others and stays under its own license; ours doesn't extend to it. All of it may be used and passed on together with Lunokod.

## In this repository

| What | Where | License |
|---|---|---|
| Exo 2, © The Exo 2 Project Authors | `ios/Lunokod/Fonts`, `web/public/fonts`, `backend/web/fonts` | SIL Open Font License 1.1, `OFL-Exo2.txt` beside it |
| JetBrains Mono, © The JetBrains Mono Project Authors | the same folders | SIL Open Font License 1.1, `OFL-JetBrainsMono.txt` beside it |
| Both fonts, only the characters needed | inside `docs/architecture.html` | SIL Open Font License 1.1 |
| The standard review policy of OpenAI Codex, © OpenAI, unchanged | `backend/codex_policy.md` | Apache 2.0, named in `NOTICE` |
| React, React DOM, Scheduler, © Meta Platforms, Inc. and affiliates | built into `backend/web/app.js` | MIT, `backend/web/licenses.txt` |
| noble-ciphers, © Paul Miller, © Thomas Pornin | built into `backend/web/app.js` | MIT, `backend/web/licenses.txt` |
| Feather, © Cole Bemis, and Lucide, © Lucide Icons and Contributors: some icons are drawn after theirs | `web/src/views/icons.tsx`, `android/shared/kotlin/views/Icons.kt` | MIT and ISC, `web/public/licenses.txt` |
| Gradle Wrapper, © the Gradle authors | `android/gradlew`, `android/gradle/wrapper` | Apache 2.0 |
| ONNX Runtime's license and notices, for the library in the Android app and the window for Linux | `android/app/src/main/assets/licenses/onnxruntime.txt` | the text itself |

Fonts may not be sold by themselves, and a changed font has to stay under the OFL.

## Built into the programs

Not in the repository: they are fetched when building. Released files come with a `THIRD-PARTY.txt` that has the full texts or names for that very build.

- **The server** (`backend/go.mod`): Go and `golang.org/x/{crypto,image,sys,term}`, `rsc.io/qr` (BSD 3-Clause); `coder/websocket` (ISC); `gen2brain/h265`, `mdp/qrterminal` (MIT).
- **The relay** (`relay/go.mod`): Go (BSD 3-Clause), `coder/websocket` (ISC).
- **`hear`**, dictation on the computer (`voice/go.mod`): Go (BSD 3-Clause), `ebitengine/purego` (Apache 2.0); ONNX Runtime lies beside it (MIT).
- **The iPhone, iPad and Mac app**: no libraries but Apple's. Its icons are Apple's SF Symbols, drawn by the system; they may be used only on Apple's platforms, so they aren't here.
- **The Android app** (`android/app/build.gradle.kts`): AndroidX, Kotlin, OkHttp, ZXing, Firebase Messaging (Apache 2.0); Bouncy Castle (its own license, the same as MIT); ONNX Runtime (MIT). With Firebase come Google's Play services, which aren't open source: they're under the
  [Android Software Development Kit License](https://developer.android.com/studio/terms).
- **The window for Linux** (`android/desktop/build.gradle.kts`): Compose Multiplatform, Skiko, Kotlin, OkHttp, ZXing, PDFBox with FontBox and Commons Logging, JBIG2 ImageIO (Apache 2.0; the fonts inside PDFBox: SIL OFL, its `META-INF/LICENSE`), Skia inside Skiko (BSD 3-Clause), Bouncy Castle, dbus-java, SLF4J and ONNX Runtime (MIT; the texts: `android/desktop/licenses`).
  Its package has a Java of its own, Eclipse Temurin 21: GPL 2 with the Classpath Exception, its texts in `java/legal`.

- **The window on Electron** (`electron/package.json`), not given out yet: Electron, © OpenJS Foundation and GitHub Inc. (MIT), with Chromium (BSD 3-Clause and many others, all named in `LICENSES.chromium.html`) and Node.js (MIT).
  Its `libffmpeg.dylib` is FFmpeg under the LGPL 2.1 or later, unchanged and a library of its own that can be replaced; whoever gives the app out also says where its source is. Both license files lie in the app's `Contents/Resources`, and ours.
  `@electron/packager`, `osx-sign`, `fuses`, `asar` (BSD 2-Clause and MIT) only build it.

## Fetched while it works

Speech models, never in this repository, each with its license beside it: GigaAM by Sber (MIT); Nemotron 3.5 ASR Streaming by NVIDIA (OpenMDW 1.1).

## Only for building and for the film

Vite, TypeScript, Gradle and others in `web/package.json` and the Gradle files don't get into what's given out. `tools/film/remotion` uses Remotion, which has [a license of its own](https://remotion.dev/license): free for individuals and small companies, paid for larger ones.

## Names

Claude, Codex, OpenCode, Antigravity and the other names of products belong to their owners. Lunokod isn't affiliated with them.
