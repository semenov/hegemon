#!/usr/bin/env python3
"""A release of the app for Android, a file that people install themselves (docs/android.md, Giving it out).
  tools/android-release.py            builds it, signs it with our key, checks it: dist/android-<version>
  tools/android-release.py --publish  also puts it on GitHub: only with the user's yes, from main, pushed
The version is versionName in android/app/build.gradle.kts, raised by hand. The key is on this Mac only (docs/mine.md); Gradle never sees it."""
import datetime, glob, hashlib, os, re, shutil, subprocess, sys, zipfile
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__))); home = os.path.expanduser('~')
key = f'{home}/.config/hegemon/android/release.p12'; password = f'{home}/.config/hegemon/android/release.password'
sdk = f'{home}/Library/Android/sdk'; tools = sorted(glob.glob(sdk + '/build-tools/*'))[-1]; repo = 'semenov/hegemon'
java = {**os.environ, 'JAVA_HOME': '/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home'}

def stop(why): sys.exit('android-release: ' + why)
def sh(*a, show=False):
    r = subprocess.run(a, cwd=root, text=True, env=java, stdout=None if show else subprocess.PIPE, stderr=None if show else subprocess.STDOUT)
    if r.returncode: stop(f"{' '.join(a)[:120]}: {'failed' if show else r.stdout[-1500:]}")
    return r.stdout or ''
def number(v): return [int(x) for x in v.split('.')]

if sys.argv[1:] not in ([], ['--publish']): sys.exit(__doc__)
publish = '--publish' in sys.argv
if not (os.path.exists(key) and os.path.exists(password)): stop(f'no key {key}. Not to be made anew: Android puts nothing signed with another key over an installed app')
if publish:
    if sh('git', 'status', '--porcelain', '--', 'android', 'ios/Hegemon/Fonts', 'backend/russian.json', 'backend/words', 'tools', 'relay/android.go'): stop("something isn't committed")
    sh('git', 'fetch', '-q', 'origin', 'main')
    if sh('git', 'rev-parse', 'HEAD') != sh('git', 'rev-parse', 'origin/main'): stop("HEAD isn't origin/main: publish what's in main and pushed")
    sh('tools/android.sh', 'test', show=True)

print('building', flush=True)
sh('tools/android.sh', 'gradle', ':app:assembleRelease', '-Preleased=true', show=True)
built = f'{root}/android/app/build/outputs/apk/release/app-release.apk'
said = sh(tools + '/aapt2', 'dump', 'badging', built)
version, code = re.search(r"versionName='([^']+)'", said)[1], int(re.search(r"versionCode='(\d+)'", said)[1])
if "name='ai.semenov.hegemon'" not in said or 'application-debuggable' in said: stop("that isn't the app people get")
out = f'{root}/dist/android-{version}'; shutil.rmtree(out, ignore_errors=True); os.makedirs(out); apk = out + '/hegemon-android.apk'
sh(tools + '/apksigner', 'sign', '--ks', key, '--ks-pass', 'file:' + password, '--v3-signing-enabled', 'true', '--v4-signing-enabled', 'false', '--out', apk, built)
sh(tools + '/zipalign', '-c', '-P', '16', '4', apk)
signed = sh(tools + '/apksigner', 'verify', '--print-certs', '--verbose', apk)
ours = re.search(r'androidPrint = "([0-9A-F:]+)"', open(root + '/relay/android.go').read())[1].replace(':', '').lower()
prints = re.findall(r'certificate SHA-256 digest: (\w+)', signed)
if set(prints) != {ours}: stop(f'signed with {prints}, and relay/android.go has {ours}')

data = open(apk, 'rb').read(); commit = sh('git', 'rev-parse', '--short=12', 'HEAD').strip()
open(out + '/android.txt', 'w').write(f'hegemon-android {version} {hashlib.sha256(data).hexdigest()} {len(data)} {datetime.date.today()} {commit}\n')

# What's inside of others', by the lists they were published with; Apache's own text comes with Gradle
cache = home + '/Library/Caches/hegemon-gradle'
tree = sh('tools/android.sh', 'gradle', '-q', ':app:dependencies', '--configuration', 'releaseRuntimeClasspath')
parts = sorted({(g, a, (to or v)) for g, a, v, to in re.findall(r'--- ([\w.-]+):([\w.-]+)(?::([\w.-]+))?(?: -> ([\w.-]+))?', tree)})
lines, unknown = [], []
for g, a, v in parts:
    pom = glob.glob(f'{cache}/caches/modules-2/files-2.1/{g}/{a}/{v}/*/*.pom')
    names = re.findall(r'<license>.*?<name>(.*?)</name>', open(pom[0], errors='replace').read(), re.S) if pom else []
    if not names: unknown.append(f'{g}:{a}:{v}')
    lines.append(f"{g}:{a}:{v}\t{', '.join(names) or '?'}")
texts = [('Apache License 2.0', sorted(glob.glob(f'{cache}/wrapper/dists/gradle-*/*/gradle-*/LICENSE'))[-1]), ('ONNX Runtime', root + '/android/app/src/main/assets/licenses/onnxruntime.txt'), ('Icons', root + '/android/app/src/main/assets/licenses/icons.txt')]
with open(out + '/THIRD-PARTY.txt', 'w') as f:
    f.write('\n'.join(lines) + '\n\nThe fonts Exo 2 and JetBrains Mono: SIL Open Font License 1.1, https://openfontlicense.org\n')
    for name, path in texts: f.write(f'\n==== {name}\n\n{open(path).read()}\n')
if unknown: print('no licence found for', ', '.join(unknown))
print(f"{version} ({code}), {len(data) / 1e6:.1f} MB, signed with our key, commit {commit}{' and what is not committed' if sh('git', 'status', '--porcelain') else ''}: {out}")

if not publish: print('built, not published'); sys.exit()
last = [t[len('android-v'):] for t in sh('gh', 'release', 'list', '-R', repo, '--limit', '200', '--json', 'tagName', '-q', '.[].tagName').split() if t.startswith('android-v')]
if any(number(v) >= number(version) for v in last): stop(f'{max(last, key=number)} is out already: raise versionName')
# Never "latest" at GitHub: that's the server's, by which computers update themselves (relay/releases.go)
sh('gh', 'release', 'create', f'android-v{version}', '-R', repo, '--latest=false', '--target', sh('git', 'rev-parse', 'HEAD').strip(), '--title', f'Lunokod for Android {version}',
   '--notes', 'How to install it: https://lunokod.semenov.ai/android', apk, out + '/android.txt', out + '/THIRD-PARTY.txt', show=True)
print(f'''published. Nobody sees it until the relay says so: "android": "{version}" into appsOut (relay/about.go), commit, deploy the relay''')
