#!/usr/bin/env python3
"""The app for Android updates itself (docs/android.md, Updating itself), on this copy's emulator with a relay, a server and a place for releases of its own.
  <dir> has relayd, lunokod, client.test (as for android-connection.py) and two debug builds, old.apk and new.apk:
  tools/android.sh gradle :app:assembleDebug -PappVersion=0.1.1    -> new.apk;  tools/android.sh build -> old.apk
  Better all signed with a key of their own (apksigner, a throwaway one), as a release is; foreign.apk, the new one with another key, is refused then if it's there.
  tools/android.sh emulator [29] && tools/android-update.py <dir> [port]
Some 60 s. Pictures go to <dir>/shots."""
import functools, hashlib, http.server
import sys; sys.dont_write_bytecode = True
from android_check import *

FILES = PORT + 100
os.environ.update(RELEASES_URL=f'http://127.0.0.1:{FILES}', ANDROID_OUT='0.1.1')
def version(): return re.search(r'versionName=(\S+)', shell(f'dumpsys package {APP}'))[1]
def give(apk):
    to = f'{S}/files/download/android-v0.1.1'; os.makedirs(to, exist_ok=True); shutil.copy(f'{S}/{apk}', to + '/lunokod-android.apk'); data = open(f'{S}/{apk}', 'rb').read()
    open(to + '/android.txt', 'w').write(f'lunokod-android 0.1.1 {hashlib.sha256(data).hexdigest()} {len(data)} 2026-12-31 trial\n')
class Files(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass

def russian(name):
    """The same in Russian, on a picture (from Android 13 on, where the system keeps an app's language)."""
    if not shell(f'cmd locale get-app-locales {APP}', quiet=True).startswith('Locales'): return
    shell(f'cmd locale set-app-locales {APP} --locales ru'); time.sleep(2); shot(name + '-ru'); print('   ', [t for t, _ in screen() if re.search('0\\.1\\.1|Lunokod|Обнов|ключ|Установ', t)], flush=True); shell(f'cmd locale set-app-locales {APP} --locales en'); time.sleep(2)

def main():
    threading.Thread(target=http.server.ThreadingHTTPServer(('127.0.0.1', FILES), functools.partial(Files, directory=S + '/files')).serve_forever, daemon=True).start()
    shell('input keyevent WAKEUP; wm dismiss-keyguard; settings put system screen_off_timeout 1800000', quiet=True) # an emulator just made is locked
    shell(f'pm uninstall {APP}', quiet=True); adb('install', S + '/old.apk'); assert version() == '0.1.0', version()
    adb('reverse', f'tcp:{FILES}', f'tcp:{FILES}'); give('old.apk') # the wrong one first
    links = stage('a'); start(*DEBUG, '--ez updates true'); opens(links['a']); tap('Connect')
    fits('tied', lambda: seen('MacBook Pro', 'city-bike'), 30)
    tap('Settings'); fits('it says that a newer one is out', lambda: seen('Version 0.1.1 is out', 'Update'), 40); shot('out'); russian('out')
    tap('Update'); fits("one that can't be put over it is refused", lambda: seen("can't be put over the one here"), 40); shot('refused')
    if os.path.exists(S + '/foreign.apk'): give('foreign.apk'); tap('Try again'); fits('one with a foreign key too', lambda: seen("signed with another key", 'Try again') and log().count("it doesn't fit") > 1, 40); russian('refused')
    give('new.apk'); tap('Try again'); fits('here, and asks for leave', lambda: seen('allow Lunokod to install apps', 'Install 0.1.1'), 60); shot('leave'); russian('leave')
    tap('Install 0.1.1'); fits("the system's settings", lambda: next((t for t, _ in screen() if t.lower().startswith('allow from this source')), None)); shot('system')
    tap(next(t for t, _ in screen() if t.lower().startswith('allow from this source'))); time.sleep(1); shell('input keyevent BACK')
    def there():
        if version() == '0.1.1': return True
        s = [t for t, _ in screen()]
        if any(t in ('Update', 'UPDATE', 'Install', 'INSTALL') for t in s) and any('update this app' in t.lower() or 'install an update' in t.lower() or 'install this app' in t.lower() for t in s):
            print('    the system asks'); shot('question'); tap(next(t for t in ('Update', 'UPDATE', 'Install', 'INSTALL') if t in s))
        elif 'Install 0.1.1' in s: tap('Install 0.1.1')
        elif APP not in shell('dumpsys activity activities | grep -m1 ResumedActivity', quiet=True): print('    the app was ended'); start(*DEBUG, '--ez updates true'); tap('Settings')
    fits('the new one is there', there, 90)
    # Android may have kept the page that was open, or not
    time.sleep(2); start(*DEBUG); fits('it opens', lambda: seen('Lunokod\'s version') or seen('city-bike'), 40)
    if not seen("Lunokod's version"): tap('Settings')
    fits('still tied, nothing more to update', lambda: seen('0.1.1', 'MacBook Pro', 'Connected') and not seen('is out'), 40); shot('after')
    assert not shell(f'run-as {APP} ls no_backup/update', quiet=True).strip(), 'the old file is still there'

if __name__ == '__main__': run(main)
