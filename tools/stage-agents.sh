#!/bin/sh
# A server whose agents aren't there or aren't signed in, for ConnectAgents (docs/testing.md).
#   tools/stage-agents.sh <empty scratch dir> <agents there: "claude codex", or ""> [<simulator to tie>]
# HOME is a folder in there, so the real agents, their logins and settings are neither seen nor touched; a real installer
# pressed in the app installs into it. Nothing can open a browser on this Mac. An agent is signed in by `touch <dir>/in/<name>.in`.
# A project "hegemon" with a chat of Claude's whose last message broke off for want of a sign-in, and a task as well, when claude is there.
# `touch <dir>/stop` ends it.
set -e
S=$(cd "$1" && pwd -P); root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$S/home" "$S/bin" "$S/in" "$S/state" "$S/projects/hegemon"
(cd "$root/backend" && "$root/tools/go.sh" build -o "$S/bin/hegemon" .)
cp "$root/tools/agent-mock.py" "$root/tools/claude-mock.py" "$S/bin"; chmod +x "$S/bin/agent-mock.py"
for a in $2; do ln -sf agent-mock.py "$S/bin/$a"; done
echo "{\"projects_dir\": \"$S/projects\"}" > "$S/config.json"
git -C "$S/projects/hegemon" init -q -b main
git -C "$S/projects/hegemon" -c user.name=t -c user.email=t@t commit -q --allow-empty -m first
sim=$3
case " $2 " in *" claude "*) python3 - "$S" <<'PY'
import json, os, sys, time
S = sys.argv[1] + '/state/'; now = int(time.time() * 1000); iso = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
for d in ('chats', 'tasks'): os.makedirs(S + d, exist_ok=True)
id = 'aaaaaaaa-1111-4222-8333-444444444444'
out = 'Claude is signed out: run `claude auth login` in a terminal on the Mac, %s'
json.dump(dict(meta=dict(id=id, project='hegemon', title='hegemon', created=iso, updated=iso, started=True, prompt_rev=5), items=[
    dict(id='u1', kind='user', text='Привет', state='sent', ts=iso), dict(id='x1', kind='text', text='Привет! Чем займёмся?', state='done', ts=iso), dict(id='n1', kind='turn', ts=iso, duration_ms=2000),
    dict(id='u2', kind='user', text='Добавь поиск по чатам', state='sent', ts=iso), dict(id='n2', kind='turn', ts=iso, error=out % 'then send the message again')]), open(S + 'chats/' + id + '.json', 'w'), ensure_ascii=False)
json.dump(dict(id='T-c6hd2p', key='hgm-c6hd2p', title='Поиск по чатам', text='Искать и по старым чатам.', auto=True, created=now, updated=now, project='hegemon', status='needs_you', failed=True, order=0,
    skipped=out % 'and the task goes on by itself', events=[dict(at=now, kind='added', text='')]), open(S + 'tasks/hgm-c6hd2p.json', 'w'), ensure_ascii=False)
PY
esac
export HOME="$S/home" PATH="$S/bin:/usr/bin:/bin:/usr/sbin:/sbin" AGENTS_MOCK="$S/in" TOWER_STATE="$S/state" TOWER_CONFIG="$S/config.json"
sandbox-exec -p '(version 1)(allow default)(deny process-exec (literal "/usr/bin/open"))(deny lsopen)' "$S/bin/hegemon" serve > "$S/serve.log" 2>&1 & echo $! > "$S/server.pid"
trap 'kill $(cat "$S/server.pid")' EXIT
sleep 3
[ -n "$sim" ] && env HOME="$(eval echo ~"$(id -un)")" xcrun simctl launch "$sim" ai.semenov.hegemon -pairLink "$("$S/bin/hegemon" pair --no-wait | grep -o 'hegemon://[^ ]*')"
echo ready
while [ ! -e "$S/stop" ]; do sleep 1; done
