#!/bin/sh
# Three small tasks in one session of hegemon and one alone in meds, all being done, for TogetherTasks (docs/testing.md).
#   tools/stage-together.sh <empty scratch dir> [<simulator to tie>]
# Builds and starts the server there (its pid in server.pid) with a `claude` that only sleeps. For testEnds it then waits:
# as the test asks (files in <dir>/shots), one task is reported done, another blocked. `touch <dir>/stop` ends it all.
set -e
S=$1; root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$S/bin" "$S/shots" "$S/state/chats" "$S/state/tasks" "$S/projects/hegemon" "$S/projects/meds"
(cd "$root/backend" && "$root/tools/go.sh" build -o "$S/bin/hegemon" .)
printf '#!/bin/sh\nexec sleep 100000\n' > "$S/bin/claude"; chmod +x "$S/bin/claude"
echo "{\"projects_dir\": \"$S/projects\"}" > "$S/config.json"
for p in hegemon meds; do
  git -C "$S/projects/$p" init -q -b main
  git -C "$S/projects/$p" -c user.name=t -c user.email=t@t commit -q --allow-empty -m first
done
python3 "$root/tools/stage-tasks.py" "$S"
python3 - "$S" <<'PY'
import json, sys, time
S = sys.argv[1] + '/state/'; now = int(time.time() * 1000); m = 60000
def edit(p, f):
    d = json.load(open(p)); f(d); json.dump(d, open(p, 'w'), ensure_ascii=False)
edit(S + 'tasks/hgm-uuzmj6.json', lambda t: t.update(go=True))
def new(key, project, order, title, **k):
    json.dump(dict(id='T-' + key, key='hgm-' + key, title=title, text='Коротко о том, что нужно сделать и как проверить.', auto=True, created=now - 57 * m, project=project,
                   status='new', order=order, updated=now, events=[dict(at=now - 57 * m, kind='added', text='')]) | k, open(S + 'tasks/hgm-' + key + '.json', 'w'), ensure_ascii=False)
new('tt22bb', 'hegemon', 3, 'Гонка в тесте TestMoveSketches')
new('tt33cc', 'hegemon', 4, 'Проверки GitHub только перед выпуском', files=[dict(name='notes.txt', size=900)])
new('tt44dd', 'meds', 1, 'Сообщения чату от скриптов', go=True)
for c in 'ab': edit(S + 'chats/' + c * 8 + '-1111-4222-8333-444444444444.json', lambda d: d['meta'].update(auto={}))
PY
export PATH="$S/bin:$PATH" TOWER_STATE="$S/state" TOWER_CONFIG="$S/config.json" TOWER_AGENTS=staged
"$S/bin/hegemon" serve > "$S/serve.log" 2>&1 & echo $! > "$S/server.pid"
trap 'kill $(cat "$S/server.pid")' EXIT
room=
for i in $(seq 60); do
  room=$(python3 -c "import json;print(json.load(open('$S/state/tasks/hgm-uuzmj6.json')).get('room',''))")
  [ -n "$room" ] && break; sleep 1
done
[ -n "$room" ] || { echo "the task didn't start"; exit 1; }
sleep 2
task() { HEGEMON_SOCKET="$S/state/local.sock" HEGEMON_CHAT="$room" "$S/bin/hegemon" task "$@"; }
task take hgm-tt22bb hgm-tt33cc > /dev/null
task step "Причина найдена: тест ставит предел размера файла на весь процесс, и запись журнала рядом обрывается"
[ -n "$2" ] && xcrun simctl launch "$2" ai.semenov.hegemon -pairLink "$("$S/bin/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*')"
echo ready
while [ ! -e "$S/stop" ]; do
  if [ -e "$S/shots/end-done" ]; then rm "$S/shots/end-done"; echo "Гонки больше нет." | task done hgm-tt22bb; fi
  if [ -e "$S/shots/end-blocked" ]; then rm "$S/shots/end-blocked"; printf 'Осталось одно.\n\nУбрать проверки совсем?' | task blocked hgm-tt33cc; fi
  sleep 1
done
