#!/usr/bin/env python3
"""Lunokod's window for Linux as people get it: a package for each processor with a Java of its own, and the signed list (docs/linux-app.md, The package).
  tools/linux-release.py             builds, signs with the release key and checks: dist/linux-<version>
  tools/linux-release.py --publish   also puts it on GitHub: only with the user's yes, from main, pushed
  tools/linux-release.py --trial <folder> [--key <file>] [--version 0.1.1] [x64|arm64]
                                     with the doors for trials (HEGEMON_RELAY, HEGEMON_UPDATES), signed with a throwaway key, made if it isn't there
The version is in android/desktop/build.gradle.kts, raised by hand. The key is the server's releases' (docs/mine.md)."""
import argparse, concurrent.futures, datetime, glob, hashlib, io, os, re, shutil, subprocess, sys, tarfile, tempfile, urllib.request, zipfile
root = os.path.dirname(os.path.dirname(os.path.realpath(__file__))); home = os.path.expanduser('~'); repo = 'semenov/hegemon'
# Eclipse Temurin, OpenJDK's own code; it runs from glibc 2.17 on. For each release: the latest of 21 (api.adoptium.net/v3/assets/latest/21/hotspot), its sums from there
JAVA = '21.0.13.1_2'
SUMS = {'x64': 'bb8a93f9ae6e7a693b2b721e85dbeff26ae1a77447985a8d7afcdd9c7cf6222e', 'arm64': '8c72816a6b308842d5ed1f13e5826b69c567da4784f7238d7e800efa71fe54b1'}
# What the window and its libraries call (jdeps), then what no program names: TLS's curves, dates in our languages
MODULES = 'java.base,java.desktop,java.logging,java.management,java.naming,java.net.http,java.sql,jdk.unsupported,jdk.crypto.ec,jdk.localedata,jdk.security.auth' # the last for the session bus: whose it is
LOCALES = 'en,ru,de,fr,es,pt,ja,ko'
cache = f'{home}/Library/Caches/hegemon-jdk' if sys.platform == 'darwin' else f'{home}/.cache/hegemon-jdk'

def stop(why): sys.exit('linux-release: ' + why)
def sh(*a, cwd=root, show=False):
    r = subprocess.run(a, cwd=cwd, text=True, stdout=None if show else subprocess.PIPE, stderr=None if show else subprocess.STDOUT)
    if r.returncode: stop(f"{' '.join(a)[:160]}: {'failed' if show else r.stdout[-1500:]}")
    return r.stdout or ''
def number(v): return [int(x) for x in v.split('.')]
def step(s): print(s, flush=True)

def jdk(arch):
    """The JDK for that Linux, whose parts a Java for the package is put together of."""
    name = f"OpenJDK21U-jdk_{'aarch64' if arch == 'arm64' else arch}_linux_hotspot_{JAVA}.tar.gz"; at = f'{cache}/{name}'
    if not os.path.exists(at):
        os.makedirs(cache, exist_ok=True); step(f'downloading Java for {arch} (200 MB)')
        tag = 'jdk-' + JAVA.replace('_', '%2B')
        with urllib.request.urlopen(f'https://github.com/adoptium/temurin21-binaries/releases/download/{tag}/{name}') as r, open(at + '.part', 'wb') as f: shutil.copyfileobj(r, f)
        os.rename(at + '.part', at)
    with open(at, 'rb') as f:
        if hashlib.file_digest(f, 'sha256').hexdigest() != SUMS[arch]: stop(f"{at} isn't the Java expected here: delete it")
    return at

def java(arch, to):
    """Only what the window needs of it: some 60 MB instead of 330."""
    with tempfile.TemporaryDirectory(dir=os.path.dirname(to)) as d:
        with tarfile.open(jdk(arch)) as t: t.extractall(d, members=[m for m in t if '/jmods/' in m.name], filter='data')
        jlink = os.environ.get('JAVA_HOME', '/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home') + '/bin/jlink'
        sh(jlink, '--module-path', glob.glob(d + '/*/jmods')[0], '--add-modules', MODULES, '--include-locales', LOCALES, '--strip-java-debug-attributes', '--no-header-files', '--no-man-pages', '--compress', 'zip-6', '--output', to)

def package(arch, version, out, work, notices):
    """lunokod-linux-<arch>.tar.gz: one folder, lunokod/."""
    d = f'{work}/{arch}/lunokod'; shutil.copytree(f'{root}/android/desktop/build/window/linux-{arch}', d)
    java(arch, d + '/java')
    # The library that draws comes for six systems in one jar, 43 MB: this one's alone, ready to be loaded
    jar = glob.glob(d + '/lib/*skiko-awt-runtime*.jar'); so = f'libskiko-linux-{arch}.so'
    if len(jar) != 1: stop(f'the drawing library is packed otherwise now: {jar}')
    os.makedirs(d + '/native')
    with zipfile.ZipFile(jar[0]) as z: z.extract(so, d + '/native')
    os.remove(jar[0]); open(d + '/THIRD-PARTY.txt', 'w').write(notices)
    if open(d + '/version').read().strip() != version: stop('built with another version')
    machine = {'x64': 62, 'arm64': 183}[arch]
    for f in (d + '/native/' + so, d + '/speech/libonnxruntime.so', d + '/speech/libonnxruntime4j_jni.so', d + '/java/bin/java', d + '/java/lib/server/libjvm.so'):
        if int.from_bytes(open(f, 'rb').read(20)[18:20], 'little') != machine: stop(f"{f} isn't for {arch}")
    def plain(m): m.uid = m.gid = 0; m.uname = m.gname = ''; m.mode = 0o755 if m.isdir() or m.mode & 0o100 else 0o644; return m
    name = f'{out}/lunokod-linux-{arch}.tar.gz'
    with tarfile.open(name, 'w:gz', compresslevel=9, format=tarfile.GNU_FORMAT) as t: t.add(d, 'lunokod', filter=plain)
    size = sum(os.path.getsize(os.path.join(p, f)) for p, _, fs in os.walk(d) for f in fs)
    step(f'{arch}: {os.path.getsize(name) / 1e6:.0f} MB, unpacked {size / 1e6:.0f} MB'); return name

def licences():
    """What's inside of others', by the lists they were published with. Java's own texts are in java/legal."""
    store = f'{home}/Library/Caches/hegemon-gradle' if sys.platform == 'darwin' else f'{home}/.gradle'
    tree = gradle('-q', ':desktop:dependencies', '--configuration', 'runtimeClasspath', '-Pfor=linux-x64')
    parts = sorted({(g, a, (to or v)) for g, a, v, to in re.findall(r'--- ([\w.-]+):([\w.-]+)(?::([\w.-]+))?(?: -> ([\w.-]+))?', tree)}); lines, unknown = [], []
    for g, a, v in parts:
        pom = glob.glob(f'{store}/caches/modules-2/files-2.1/{g}/{a}/{v}/*/*.pom')
        if pom and '<license>' not in open(pom[0], errors='replace').read(): pom = glob.glob(f'{store}/caches/modules-2/files-2.1/{g}/*-parent/{v}/*/*.pom') # it's said once for all of them
        names = re.findall(r'<license>.*?<name>(.*?)</name>', open(pom[0], errors='replace').read(), re.S) if pom else []
        if not names: unknown.append(f'{g}:{a}:{v}')
        lines.append(f"{g}:{a}:{v}\t{', '.join(names) or '?'}")
    if unknown: step('no licence found for ' + ', '.join(unknown))
    texts = ''.join(f'\n==== {n}\n\n{open(root + p).read()}\n' for n, p in (('Lunokod', '/NOTICE'), ('Skia', '/android/desktop/licenses/skia.txt'), ('Bouncy Castle', '/android/desktop/licenses/bouncycastle.txt'), ('dbus-java', '/android/desktop/licenses/dbus.txt'), ('ONNX Runtime', '/android/app/src/main/assets/licenses/onnxruntime.txt'), ('Icons', '/android/app/src/main/assets/licenses/icons.txt'), ('Apache License 2.0', '/LICENSE')))
    return '\n'.join(lines) + f'\n\nJava: Eclipse Temurin {JAVA}, GPL 2 with the Classpath Exception, the texts are in java/legal; its sources: https://github.com/adoptium/temurin21-binaries/releases\nThe fonts Exo 2 and JetBrains Mono: SIL Open Font License 1.1, https://openfontlicense.org\n' + texts

def gradle(*a, show=False): return sh('tools/android.sh', 'gradle', *a, show=show) if sys.platform == 'darwin' else sh('android/gradlew', '-p', 'android', '--console=plain', *a, show=show)

def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('arch', nargs='*'); p.add_argument('--publish', action='store_true'); p.add_argument('--trial'); p.add_argument('--key'); p.add_argument('--version'); o = p.parse_args()
    if set(o.arch) - {'x64', 'arm64'}: p.error('x64 or arm64')
    if not o.trial and (o.arch or o.key or o.version): p.error('only with --trial')
    if o.trial and o.publish: p.error("a trial isn't published")
    archs = o.arch or ['x64', 'arm64']; version = o.version or re.search(r'getOrElse\("(\d+\.\d+\.\d+)"\) // here', open(root + '/android/desktop/build.gradle.kts').read())[1]
    out = os.path.abspath(o.trial) if o.trial else f'{root}/dist/linux-{version}'
    key = os.path.abspath(o.key) if o.key else f'{out}/../trial.key' if o.trial else f'{home}/.config/hegemon/release.key'; key = os.path.normpath(key)
    if not o.trial and not os.path.exists(key): stop(f"no key {key}. Not to be made anew: installed windows take nothing signed with another one")
    if o.publish:
        if sh('git', 'status', '--porcelain', '--', 'android', 'ios/Hegemon/Fonts', 'backend', 'tools', 'relay'): stop("something isn't committed")
        sh('git', 'fetch', '-q', 'origin', 'main')
        if sh('git', 'rev-parse', 'HEAD') != sh('git', 'rev-parse', 'origin/main'): stop("HEAD isn't origin/main: publish what's in main and pushed")
        last = [t[len('linux-v'):] for t in sh('gh', 'release', 'list', '-R', repo, '--limit', '200', '--json', 'tagName', '-q', '.[].tagName').split() if t.startswith('linux-v')]
        if any(number(v) >= number(version) for v in last): stop(f'{max(last, key=number)} is out already: raise the version')
        sh('tools/android.sh', 'test', show=True)
    if o.trial: os.makedirs(out, exist_ok=True)
    else: shutil.rmtree(out, ignore_errors=True); os.makedirs(out)
    public = sh('../go.sh', 'run', '.', 'key', key, cwd=root + '/tools/release').strip().splitlines()[-1]
    if not o.trial and f'releaseKey = "{public}"' not in open(root + '/backend/release.go').read(): stop(f"{key} isn't the key in backend/release.go")
    for a in archs: step(f'building {a}'); gradle(':desktop:window', f'-Pfor=linux-{a}', f'-PappVersion={version}', *([f'-PreleaseKey={public}'] if o.trial else ['-Preleased']), show=True)
    notices = licences()
    with tempfile.TemporaryDirectory(dir=out) as work, concurrent.futures.ThreadPoolExecutor() as pool: files = list(pool.map(lambda a: package(a, version, out, work, notices), archs))
    commit = sh('git', 'rev-parse', '--short=12', 'HEAD').strip()
    with open(out + '/linux.txt', 'w') as f:
        for n in files: data = open(n, 'rb').read(); f.write(f"{os.path.basename(n)[:-len('.tar.gz')]} {version} {hashlib.sha256(data).hexdigest()} {len(data)} {datetime.date.today()} {commit}\n")
    sh('../go.sh', 'run', '.', 'sign', key, out + '/linux.txt', cwd=root + '/tools/release')
    dirty = ' and what is not committed' if sh('git', 'status', '--porcelain') else ''
    step(f"{version}, commit {commit}{dirty}: {out}")
    if not o.publish: step('built, not published'); return
    # Never "latest" at GitHub: that's the server's, by which computers update themselves (relay/releases.go)
    sh('gh', 'release', 'create', f'linux-v{version}', '-R', repo, '--latest=false', '--target', sh('git', 'rev-parse', 'HEAD').strip(), '--title', f'Lunokod for Linux {version}',
       '--notes', 'The window. It comes with `curl -fsSL https://lunokod.semenov.ai/install | sh` on a computer with a desktop, and updates from its own settings.', *files, out + '/linux.txt', out + '/linux.txt.sig', show=True)
    step(f'published. Nobody gets it until the relay says so: "linux": "{version}" into appsOut (relay/about.go), commit, deploy the relay')

if __name__ == '__main__': main()
