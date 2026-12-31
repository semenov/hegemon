# A probe, not the app (hgm-erc4x9, Dec 31)

What `docs/android.md` measured with: `Crypto.kt` (our encryption against `vectors.json`, written by the server's own code from made-up keys), `Main.kt` (a long chat with a growing answer, `whole` or `blocks`), `Asr.kt` (a step of GigaAM v4, time and memory only).

```sh
export JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home GRADLE_USER_HOME=$HEGEMON_TMP/gradle
cp -R tools/android-probe $HEGEMON_TMP/probe && cd $HEGEMON_TMP/probe && echo "sdk.dir=$HOME/Library/Android/sdk" > local.properties
hegemon heavy --memory 3.4G -- gradle --no-daemon :app:assembleRelease
./run.sh emulator-5580 40 --es what crypto      # or whole, blocks; asr --es file <name>.onnx --ei threads 4
```

The emulator: `avdmanager create avd` with `ANDROID_AVD_HOME` in `$HEGEMON_TMP`, then `hegemon make --memory 4G -- .../emulator -avd <name> -port 5580 -no-window -no-audio -no-snapshot -memory 2048 -gpu swiftshader_indirect`.
The model (huggingface.co/ai-babai/gigaam-v4-onnx, `rnnt-streaming-640ms`) goes by `adb push` to `/sdcard/Android/data/probe.androidplan/files/`. To go when `android/` has its own tests.
