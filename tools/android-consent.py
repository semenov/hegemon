#!/usr/bin/env python3
"""The card before the first words to an agent on Android, tried on this copy's emulator against a relay and a server of its own (docs/first-launch.md,
Consent): a no keeps the text in the field, a yes sends it, once; the settings' page takes it back.
  tools/android.sh run && tools/android-consent.py <dir with relayd, lunokod and client.test> [port]
As android-writing.py, about a minute."""
import re, sys, time
sys.dont_write_bytecode = True
from android_check import *
ASKS = (*DEBUG, '--ez asksConsent true') # with every new start, as DEBUG

def write(text):
    out = shell('uiautomator dump /sdcard/ui.xml >/dev/null 2>&1; cat /sdcard/ui.xml', quiet=True)
    x0, y0, x1, y1 = map(int, re.findall(r'class="android.widget.EditText"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"', out)[-1])
    shell(f'input tap {(x0 + x1) // 2} {(y0 + y1) // 2}'); time.sleep(0.6); shell("input text '" + text.replace(' ', '%s') + "'"); time.sleep(0.4)
CARD = 'May Claude get your data?'
def card(why): fits(why, lambda: seen(CARD, 'Anthropic gets:', 'Agree', 'Not now')); time.sleep(0.8)
def gone(why): fits(why, lambda: not seen(CARD) and seen('Paint it'))
def back(): shell('input keyevent BACK'); time.sleep(0.8)

def main():
    shell('wm dismiss-keyguard') # a new emulator begins locked
    links = stage('a')
    start(*ASKS); opens(links['a']); tap('Connect'); fits('tied', lambda: seen('city-bike'))
    tap('city-bike'); fits('the chat is open, nothing is asked', lambda: seen('Claude') and not seen(CARD))
    write('Paint it'); tap('Send'); card('the card'); shot('card')
    tap('Not now'); gone('a no: the text is in the field'); assert not seen('Heard:'); shot('not-now')
    tap('Send'); card('asked again'); back(); gone('closed by "back", a no too')
    tap('Send'); card('and again'); shell('settings put system user_rotation 1'); time.sleep(2); fits('turned: it is still there', lambda: seen(CARD)); shot('turned'); shell('settings put system user_rotation 0'); time.sleep(1.5)
    tap('Agree'); fits('sent, and answered', lambda: seen('Heard: Paint it') and not seen(CARD), 40)
    write('And the bell'); tap('Send'); fits('not asked a second time', lambda: seen('Heard: And the bell'), 40)
    back(); shell(f'am force-stop {APP}'); time.sleep(1); start(*ASKS); fits('begun anew', lambda: seen('city-bike'), 30)
    tap('Settings'); fits('the settings name who may', lambda: seen('Data for agents', 'Claude')); shot('settings')
    tap('Data for agents'); fits('its page', lambda: seen('Anthropic', 'OpenAI')); time.sleep(0.6); shot('page')
    tap('Claude'); time.sleep(0.6); shot('page-off'); back(); back()
    tap('city-bike'); fits('the chat', lambda: seen('Heard: And the bell')); write('Paint it red'); tap('Send'); card('taken back: asked again')
    shell('settings put system font_scale 2.0; wm density 540'); time.sleep(2.5); shot('large'); shell('settings put system font_scale 1.0; wm density reset')
    time.sleep(2); tap('Not now'); time.sleep(1)
    shell(f"am start -W -n {APP}/.ShareActivity -a android.intent.action.SEND -t text/plain --es android.intent.extra.TEXT Look-at-this")
    fits('"Share"', lambda: seen('Where to', 'city-bike')); tap('city-bike'); tap('Send'); card('"Share" asks'); shot('share')
    tap('Not now'); fits('what is shared is still there', lambda: seen('Where to', 'Look-at-this') and not seen(CARD))
    tap('Send'); card('and again'); tap('Agree'); fits('shared', lambda: not seen('Where to'))

shell('settings put secure show_ime_with_hard_keyboard 1')
run(main)
