#!/usr/bin/env python3
"""The Mac app as other people get it: signed with our Developer ID, checked by Apple, in a zip that opens by a double click (docs/release.md, The Mac app).
  tools/mac-release.py            builds it, signs it, has Apple check it (notarization: nothing is published by that): dist/mac-<version>
  tools/mac-release.py --publish  also puts it on GitHub: only with the user's yes, from main, pushed
The version is MARKETING_VERSION in ios/project.yml, raised by hand. The certificate and the login for Apple's check are in the keychain (docs/mine.md)."""
import datetime, hashlib, json, os, plistlib, re, shutil, subprocess, sys
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__))); repo = 'semenov/lunokod'
ios = root + '/ios'; entitlements = ios + '/Lunokod/LunokodMac.entitlements'

def stop(why): sys.exit('mac-release: ' + why)
def sh(*a, cwd=root, may_fail=False):
    r = subprocess.run(a, cwd=cwd, text=True, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if r.returncode and not may_fail: stop(f"{' '.join(a)[:160]}: {r.stdout[-1500:]}")
    return r.stdout
def number(v): return [int(x) for x in v.split('.')]
def step(s): print(s, flush=True)

if sys.argv[1:] not in ([], ['--publish']): sys.exit(__doc__)
publish = '--publish' in sys.argv
version = re.search(r'MARKETING_VERSION: "(\d+\.\d+\.\d+)"', open(ios + '/project.yml').read())[1]
if publish:
    if sh('git', 'status', '--porcelain', '--', 'ios', 'backend', 'tools'): stop("something isn't committed")
    sh('git', 'fetch', '-q', 'origin', 'main')
    if sh('git', 'rev-parse', 'HEAD') != sh('git', 'rev-parse', 'origin/main'): stop("HEAD isn't origin/main: publish what's in main and pushed")
    last = [t[len('mac-v'):] for t in sh('gh', 'release', 'list', '-R', repo, '--limit', '200', '--json', 'tagName', '-q', '.[].tagName').split() if t.startswith('mac-v')]
    if any(number(v) >= number(version) for v in last): stop(f'{max(last, key=number)} is out already: raise MARKETING_VERSION')
cert = next((l.split()[1] for l in sh('security', 'find-identity', '-v', '-p', 'codesigning').splitlines() if '"Developer ID Application' in l), None)
if not cert: stop('no Developer ID Application certificate in the keychain (docs/release.md)')

out = f'{root}/dist/mac-{version}'; shutil.rmtree(out, ignore_errors=True); os.makedirs(out)
log = out + '/build.log'; step(f'building {version}, some minutes; what it says: {log}')
sh('xcodegen', 'generate', '--quiet', cwd=ios)
now = datetime.datetime.now(datetime.timezone.utc) # the build's number as in tools/archive.py: of the time, so it grows
cmd = ['xcodebuild', '-jobs', '6', '-scheme', 'Lunokod', '-configuration', 'Release', '-destination', 'generic/platform=macOS,variant=Mac Catalyst',
       '-derivedDataPath', 'build/mac-release', f'CURRENT_PROJECT_VERSION={now:%Y%m%d}.{now.hour * 100 + now.minute}', 'CODE_SIGNING_ALLOWED=NO', 'build']
if os.environ.get('LUNOKOD_CHAT') and not os.environ.get('LUNOKOD_HEAVY'): cmd = ['lunokod', 'heavy', '--memory', '3G', '--disk', '5G', '--'] + cmd
with open(log, 'w') as f: failed = subprocess.run(cmd, cwd=ios, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT).returncode
if failed: lines = open(log, errors='replace').read().splitlines(); stop("it doesn't build:\n" + '\n'.join(([l for l in lines if 'error:' in l] or lines)[-10:]))

app = out + '/Lunokod.app'; sh('ditto', ios + '/build/mac-release/Build/Products/Release-maccatalyst/Lunokod.app', app)
info = plistlib.load(open(app + '/Contents/Info.plist', 'rb')); program = f"{app}/Contents/MacOS/{info['CFBundleExecutable']}"
if info['CFBundleShortVersionString'] != version: stop(f"built with another version, {info['CFBundleShortVersionString']}")
# Each part with code would have to be signed by itself, from the inside out: today there's the app's own program alone
inside = [f for d in ('Frameworks', 'PlugIns', 'XPCServices') if os.path.isdir(f'{app}/Contents/{d}') for f in os.listdir(f'{app}/Contents/{d}')]
if inside: stop(f'sign these first, this script only signs the app: {inside}')
if sh('lipo', '-archs', program).split() != ['x86_64', 'arm64']: step('for ' + sh('lipo', '-archs', program).strip() + ' only')
# No provisioning profile: the microphone is the only right it asks for, and that one needs none
step('signing'); sh('codesign', '--force', '--timestamp', '--options', 'runtime', '--entitlements', entitlements, '--sign', cert, app)
sh('codesign', '--verify', '--deep', '--strict', app)

zipped = out + '/lunokod-mac.zip'; sh('ditto', '-c', '-k', '--keepParent', app, zipped)
step('Apple is checking it (minutes)')
said = sh('xcrun', 'notarytool', 'submit', zipped, '--keychain-profile', 'hegemon', '--wait', '--output-format', 'json', may_fail=True)
try: answer = json.loads(said[said.index('{'):])
except ValueError: stop('no answer from Apple: ' + said[-800:])
if answer.get('status') != 'Accepted': stop(f"Apple didn't accept it: xcrun notarytool log {answer.get('id')} --keychain-profile hegemon")
# The ticket goes into the app, so it opens with no network too; then it's packed anew
sh('xcrun', 'stapler', 'staple', app); sh('xcrun', 'stapler', 'validate', app)
os.remove(zipped); sh('ditto', '-c', '-k', '--keepParent', app, zipped)
gate = sh('spctl', '--assess', '--type', 'execute', '-vv', app)
if 'accepted' not in gate or 'Notarized Developer ID' not in gate: stop('macOS would refuse it: ' + gate)
shutil.rmtree(app); os.remove(log)

data = open(zipped, 'rb').read(); commit = sh('git', 'rev-parse', '--short=12', 'HEAD').strip()
open(out + '/mac.txt', 'w').write(f'lunokod-mac {version} {hashlib.sha256(data).hexdigest()} {len(data)} {datetime.date.today()} {commit}\n')
dirty = ' and what is not committed' if sh('git', 'status', '--porcelain') else ''
step(f"{version} ({info['CFBundleVersion']}), {len(data) / 1e6:.1f} MB, macOS {info['LSMinimumSystemVersion']} or later, checked by Apple, commit {commit}{dirty}: {out}")
if not publish: step('built, not published'); sys.exit()
# Never "latest" at GitHub: that's the server's, by which computers update themselves (relay/releases.go)
print(sh('gh', 'release', 'create', f'mac-v{version}', '-R', repo, '--latest=false', '--target', sh('git', 'rev-parse', 'HEAD').strip(), '--title', f'Lunokod for Mac {version}',
   '--notes', 'The app. Unpack it and drag Lunokod to Applications. The program for the computer where the agents work is installed by the app itself.', zipped, out + '/mac.txt'))
step(f'published. Nobody hears of it until the relay says so: "mac": "{version}" into appsOut (relay/about.go), commit, deploy the relay')
