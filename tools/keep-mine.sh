#!/bin/sh
# Keeps docs/mine.md, which isn't in git (docs/instructions.md): each version of the one in the project's own folder,
# also when run from a copy of the project, goes to ~/.config/lunokod/mine/<when>.md. Nothing there is ever deleted.
main=$(dirname "$(git -C "$(dirname "$0")" rev-parse --path-format=absolute --git-common-dir)") || exit 0
from=$main/docs/mine.md to=$HOME/.config/lunokod/mine
[ -d "$HOME/.config/hegemon" ] && [ ! -L "$HOME/.config/hegemon" ] && to=$HOME/.config/hegemon/mine # until the server has moved it (docs/renaming.md)
[ -s "$from" ] || exit 0
last=$(ls "$to" 2>/dev/null | tail -1)
[ -n "$last" ] && cmp -s "$from" "$to/$last" && exit 0
mkdir -p "$to" && chmod 700 "$to" && cp "$from" "$to/$(date +%Y-%m-%d-%H%M%S).md" && echo "kept docs/mine.md in $to"
