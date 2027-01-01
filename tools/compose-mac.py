#!/usr/bin/env python3
"""Lunokod's window on Compose (docs/linux-app.md) as an app for this Mac, "Lunokod Compose": only so that the user can compare it with the one on Electron
(docs/electron-app.md). tools/compose-mac.py [folder], android/desktop/build/mac by default; prints where it is. Goes away with the choice.
It keeps its things in ~/.lunokod/linux-look, where the user has tied it, and doesn't know of the server here (LUNOKOD_STATE), or it would tie itself."""
import glob, hashlib, os, plistlib, re, shutil, subprocess, sys, tarfile, tempfile, urllib.request
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__))); home = os.path.expanduser('~'); NAME = 'Lunokod Compose'
release = open(root + '/tools/linux-release.py').read(); of = lambda n: re.search(rf"^{n} = '([^']+)'", release, re.M)[1]
JAVA, SUM = of('JAVA'), '48067f2b7c958ed104a9d8a5749be7d25220b0a356b4d2d1bcfaab3e16ad0b14'
def sh(*a): return subprocess.run(a, cwd=root, check=True, stdout=subprocess.PIPE, text=True).stdout
def step(s): print(s, file=sys.stderr, flush=True)

out = os.path.abspath(sys.argv[1] if sys.argv[1:] else root + '/android/desktop/build/mac'); os.makedirs(out, exist_ok=True)
step('1/3 the window'); sh('tools/android.sh', 'gradle', ':desktop:window'); window = root + '/android/desktop/build/window/macos-arm64'
with tempfile.TemporaryDirectory(dir=out) as d:
    step('2/3 a Java of its own'); name = f'OpenJDK21U-jdk_aarch64_mac_hotspot_{JAVA}.tar.gz'; at = f'{home}/Library/Caches/lunokod-jdk/{name}'
    if not os.path.exists(at): os.makedirs(os.path.dirname(at), exist_ok=True); urllib.request.urlretrieve(f"https://github.com/adoptium/temurin21-binaries/releases/download/jdk-{JAVA.replace('_', '%2B')}/{name}", at + '.part'); os.rename(at + '.part', at)
    with open(at, 'rb') as f:
        if hashlib.file_digest(f, 'sha256').hexdigest() != SUM: sys.exit(f"{at} isn't the Java expected here")
    with tarfile.open(at) as t: t.extractall(d, filter='tar')
    java = glob.glob(d + '/jdk-*/Contents/Home')[0]
    sh(java + '/bin/jlink', '--module-path', java + '/jmods', '--add-modules', of('MODULES'), '--include-locales', of('LOCALES'), '--strip-debug', '--no-header-files', '--no-man-pages', '--compress', 'zip-6', '--output', d + '/java')
    step('3/3 the app'); files = d + '/in'; shutil.copytree(window + '/lib', files); shutil.copytree(window + '/speech', files + '/speech'); shutil.copy(window + '/version', files)
    sh('swift', 'tools/marked-icon.swift', 'android/desktop/package/icon.png', 'C', d + '/icon.icns')
    main = os.path.basename(glob.glob(files + '/desktop-[0-9]*.jar')[0]); options = ['-Xmx768m', '-XX:+UseSerialGC', '-Dfile.encoding=UTF-8', '-Dlunokod.home=$APPDIR', '-Donnxruntime.native.path=$APPDIR/speech', '--enable-native-access=ALL-UNNAMED']
    sh(java + '/bin/jpackage', '--type', 'app-image', '--name', NAME, '--app-version', '1.0', '--input', files, '--main-jar', main, '--main-class', 'app.lunokod.MainKt', '--runtime-image', d + '/java', '--icon', d + '/icon.icns', '--mac-package-identifier', 'app.lunokod.compose', '--dest', d, *[x for o in options for x in ('--java-options', o)])
    app = f'{d}/{NAME}.app'; plist = app + '/Contents/Info.plist'; info = plistlib.load(open(plist, 'rb'))
    info['LSEnvironment'] = {'LUNOKOD_WINDOW': home + '/.lunokod/linux-look', 'LUNOKOD_STATE': '/nowhere'}; plistlib.dump(info, open(plist, 'wb'))
    who = re.search(r'([0-9A-F]{40}) "Apple Development', sh('security', 'find-identity', '-v', '-p', 'codesigning'))
    sh('codesign', '--force', '--deep', '--timestamp=none', '--sign', who[1] if who else '-', app); sh('codesign', '--verify', '--deep', '--strict', app)
    end = f'{out}/{NAME}.app'; shutil.rmtree(end, ignore_errors=True); os.rename(app, end)
print(end)
