#!/usr/bin/env python3
"""The very file people get (dist/android-<version>, tools/android-release.py), on this copy's emulator: whose it is, how soon it opens, tied past the relay (it takes no relay
without TLS, and the real one isn't for trials), a message there and back, the same file put over it with the tie kept, the links it would open (docs/android-release.md).
  tools/android.sh emulator [29] && tools/android-signed.py <dir with relayd and lunokod, as for android-connection.py> [port] <lunokod-android.apk>
The app that's on the emulator is taken off. About a minute; its pictures are in <dir>/shots."""
import statistics, sys
sys.dont_write_bytecode = True
APK = sys.argv.pop()
from android_check import *

def opening():
    shell(f'am force-stop {APP}'); time.sleep(1.5)
    return int(re.search(r'TotalTime: (\d+)', shell(f'am start -W -n {APP}/{NAMES}.MainActivity'))[1])
def times(what):
    opening(); t = [opening() for _ in range(7)]; print(f'    {what}: {statistics.median(t):.0f} ms at the median, {max(t)} at most, of {t}', flush=True)
def installed(): return re.search(r'firstInstallTime=(.*)', shell(f'dumpsys package {APP}'))[1]

def main():
    shell(f'pm uninstall {APP}', quiet=True); adb('install', APK)
    shell('input keyevent WAKEUP; wm dismiss-keyguard; setprop log.tag.lunokod DEBUG', quiet=True)
    if int(shell('getprop ro.build.version.sdk')) >= 33: shell(f'pm grant {APP} android.permission.POST_NOTIFICATIONS')
    assert 'DEBUGGABLE' not in shell(f'dumpsys package {APP} | grep -i flags='), 'not what people get'
    times('opens, nothing tied')
    stage('a'); l = fits('the server listens in the network', lambda: next((x for x in [link('a')] if 'at=' in x), None))
    l = re.sub(r'relay=[^&]+', 'relay=wss://lunokod.semenov.ai', l)
    shell(f'am start -W -n {APP}/{NAMES}.MainActivity'); opens(l); fits('tied, past the relay, and unasked, as our own relay is in the link', lambda: seen('MacBook Pro', 'city-bike'), 40); shot('tied')
    assert 'directly' in log(), log()[-800:]
    times('opens, tied, with the list')
    fits('the list is there and connected', lambda: seen('city-bike') and not seen('Connecting'))
    was = installed(); adb('install', '-r', APK); shell(f'am start -W -n {APP}/{NAMES}.MainActivity')
    fits('put over itself: still tied', lambda: seen('MacBook Pro', 'city-bike') and not seen('Connecting'), 30); assert installed() == was
    print('   ', re.sub(r'\s+', ' ', shell(f'pm get-app-links {APP}', quiet=True)) or 'Android before 12 says nothing of links')
    tap('Settings'); time.sleep(1); shot('settings'); print('   ', [t for t, _ in screen()][:40])

if __name__ == '__main__': run(main)
