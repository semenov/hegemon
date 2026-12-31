#!/bin/sh
# The page for other devices (docs/web-app.md, From other devices): tools/web-host.sh [folder] puts together what stands at its address, dist/web-host by
# default: the built page, the words, web/host. It publishes nothing: `homebase deploy` from that folder does (docs/web-app.md, A new version of the page).
# VITE_RELAY=ws://127.0.0.1:<port> makes one for a scratch relay (tools/web-remote.py).
set -e
cd "$(dirname "$0")/.."
command -v node >/dev/null || PATH=$HOME/.local/share/fnm/aliases/default/bin:$PATH
command -v node >/dev/null || { echo "Node is needed to build the page: brew install node" >&2; exit 1; }
out=${1:-dist/web-host}
mkdir -p "$out"; out=$(cd "$out" && pwd); rm -rf "$out/site"
(cd web; [ node_modules/.package-lock.json -nt package-lock.json ] || npm ci --no-audit --no-fund; npx tsc --noEmit; npx vite build --mode remote --outDir "$out/site" --emptyOutDir)
mv "$out/site/remote.html" "$out/site/index.html"
cp web/host/Dockerfile web/host/homebase.toml web/host/nginx.conf "$out/"
cp web/host/*.png web/host/manifest.webmanifest "$out/site/"
python3 - "$out/site/words" <<'P'
import json, os, sys
out = sys.argv[1]; os.makedirs(out)
load = lambda f: json.load(open(f'backend/{f}', encoding='utf-8'))
def put(lang, t): json.dump(t, open(f'{out}/{lang}.json', 'w', encoding='utf-8'), ensure_ascii=False, separators=(',', ':'))
put('ru', {'server': load('russian.json')}) # as backend/web_assets.go
for f in sorted(os.listdir('backend/words')):
    if f.startswith('app-'): put(f[4:-5], {'app': load(f'words/{f}'), 'server': load(f'words/server-{f[4:]}')})
P
echo "$out"
