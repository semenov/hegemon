#!/bin/sh
# The browser's page (docs/web-app.md): checks the types, runs its tests, and builds web/ into backend/web, which is in git: the server is
# built without Node. tools/web.sh, a few seconds; tools/web.sh --check only says whether what's in backend/web was built from what's in web/
# (web/built.sum), without Node: tools/test.sh asks it.
set -e
cd "$(dirname "$0")/.."
sum() { git ls-files -co --exclude-standard "$@" | LC_ALL=C sort -u | while IFS= read -r f; do [ -f "$f" ] && printf '%s %s\n' "$(git hash-object "$f")" "$f"; done | git hash-object --stdin; }
both() { echo "source $(sum web ':!web/built.sum' ':!web/test' ':!web/demo')"; echo "built $(sum backend/web)"; }
if [ "$1" = --check ]; then
  [ "$(both)" = "$(cat web/built.sum 2>/dev/null)" ] && exit 0
  echo "the browser's page in backend/web isn't the one web/ makes (a change, or a merge): tools/web.sh builds it, then commit both" >&2; exit 1
fi
command -v node >/dev/null || PATH=$HOME/.local/share/fnm/aliases/default/bin:$PATH
command -v node >/dev/null || { echo "Node is needed to build the page: brew install node" >&2; exit 1; }
cd web
[ node_modules/.package-lock.json -nt package-lock.json ] || npm ci --no-audit --no-fund
npx tsc --noEmit
node --test --test-reporter=dot test/*.test.ts
npx vite build
cd ..
both > web/built.sum
