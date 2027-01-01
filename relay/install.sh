#!/bin/sh
# Installs Lunokod on this computer, a Mac or Linux, or updates it:
#   curl -fsSL https://lunokod.semenov.ai/install | sh
# Without questions, a line of JSON for each step (what the app runs): ... | sh -s -- --json
# No root needed: the program goes to ~/.local/bin, the service is the user's own. To remove: ~/.local/bin/lunokod uninstall
# On Linux with a desktop the window comes along; the window alone, without the server: ... | sh -s -- --window
# It only downloads and checks; the rest is in the program itself, `lunokod setup`. docs/release.md in github.com/semenov/lunokod

main() {
  set -u
  from=${LUNOKOD_FROM:-${HEGEMON_FROM:-https://lunokod.semenov.ai}}
  json= replace= window=
  for a in "$@"; do
    case $a in
      --json) json=1 ;;
      --replace) replace=--replace ;;
      --window) window=only ;;
      *) echo "Lunokod: unknown option $a (there are --json, --replace and --window)" >&2; exit 2 ;;
    esac
  done

  [ -n "${HOME:-}" ] || fail other "HOME isn't set"
  if [ "$(id -u)" = 0 ] && { [ -n "${SUDO_USER:-}" ] || [ "$(uname -s)" = Darwin ]; }; then
    fail root "run it without sudo, as the user whose projects and agents these are"
  fi
  case $(uname -s) in
    Darwin)
      os=darwin
      v=$(sw_vers -productVersion)
      [ "${v%%.*}" -ge 13 ] || fail system "Lunokod needs macOS 13 or later, this is $v"
      # A shell under Rosetta calls the Mac an Intel one.
      if [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then arch=arm64; else arch=amd64; fi ;;
    Linux)
      os=linux
      case $(uname -m) in
        x86_64 | amd64) arch=amd64 ;;
        aarch64 | arm64) arch=arm64 ;;
        *) fail system "there's no Lunokod for this processor: $(uname -m)" ;;
      esac ;;
    *) fail system "Lunokod runs on macOS and Linux, not on $(uname -s)" ;;
  esac

  [ -z "$window" ] || [ $os = linux ] || fail system "the window alone is for Linux; for a Mac there's an app"
  bin=$HOME/.local/bin
  mkdir -p "$bin" && tmp=$(mktemp -d "$bin/.lunokod.XXXXXX") || fail write "can't write to $bin"
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM HUP

  if [ -n "$window" ]; then
    window || fail "$code" "$why"
    exit 0
  fi
  step download "Downloading Lunokod..."
  get latest/release.txt "$tmp/release.txt" || fail network "can't download from $from: $(cat "$tmp/why")"
  version=$(sed -n '1s/^[a-z]* \([0-9][0-9.]*\) .*/\1/p' "$tmp/release.txt")
  file=lunokod-$os-$arch.gz
  grep -q " $file\$" "$tmp/release.txt" || file=hegemon-$os-$arch.gz # its name until version 0.1.2
  want=$(awk -v f="$file" '$2 == f {print $1}' "$tmp/release.txt")
  [ -n "$version" ] && [ -n "$want" ] || fail damaged "$from gave something else than the list of files"
  get "$version/$file" "$tmp/$file" || fail network "can't download from $from: $(cat "$tmp/why")"
  step check ""
  if command -v sha256sum >/dev/null 2>&1; then sum=$(sha256sum < "$tmp/$file"); else sum=$(shasum -a 256 < "$tmp/$file"); fi
  [ "${sum%% *}" = "$want" ] || fail damaged "the downloaded file is damaged, try again"
  gzip -dc "$tmp/$file" > "$tmp/lunokod" 2>"$tmp/why" && chmod 755 "$tmp/lunokod" || fail write "$(cat "$tmp/why")"
  "$tmp/lunokod" version >/dev/null 2>"$tmp/why" || fail system "the program doesn't run here: $(cat "$tmp/why")"

  # Before the server, as that ends with the code for a phone. Without the window the server is still a whole Lunokod
  if [ $os = linux ] && [ -z "$json" ] && [ "$(id -u)" != 0 ] && desktop; then
    window || [ "$code" = none ] || echo "! The window isn't installed: $why" >&2
  fi

  # Version 0.1.2 and older call themselves hegemon: the name that's told everywhere leads to it, until it updates itself
  case $file in hegemon-*) [ -e "$bin/lunokod" ] || [ -L "$bin/lunokod" ] || ln -s hegemon "$bin/lunokod" ;; esac
  if [ -n "$json" ]; then
    "$tmp/lunokod" setup --json $replace </dev/null
  elif (: </dev/tty) 2>/dev/null; then # its own input is this script
    "$tmp/lunokod" setup $replace </dev/tty
  else
    "$tmp/lunokod" setup $replace </dev/null
  fi
}

# Somebody sits at this computer: a session one can log in to with a screen
desktop() {
  [ -n "${WAYLAND_DISPLAY:-}${XDG_CURRENT_DESKTOP:-}" ] && return
  for f in /usr/share/xsessions/*.desktop /usr/share/wayland-sessions/*.desktop; do [ -e "$f" ] && return; done
  return 1
}

window() { # else code and why, for fail; "none": there's no window to install yet
  code=none why="there's no window for Linux yet"
  get latest/linux.txt "$tmp/linux.txt" || { grep -q 404 "$tmp/why" || { code=network why="can't download from $from: $(cat "$tmp/why")"; }; return 1; }
  file=lunokod-linux-$([ $arch = amd64 ] && echo x64 || echo arm64)
  set -- $(awk -v f="$file" '$1 == f {print $2, $3, $4}' "$tmp/linux.txt")
  code=damaged why="$from gave something else than the window's list"
  [ $# = 3 ] || return 1
  case $1$3 in *[!0-9.]*) return 1 ;; esac
  if [ "$(readlink "${XDG_DATA_HOME:-$HOME/.local/share}/lunokod/current")" = "$1" ]; then echo "✓ The window is installed already, Lunokod $1"; return 0; fi
  echo "Downloading the window ($(($3 / 1000000)) MB)..."
  get "$1/$file.tar.gz" "$tmp/$file.tar.gz" || { code=network why="can't download from $from: $(cat "$tmp/why")"; return 1; }
  sum=$(sha256sum < "$tmp/$file.tar.gz")
  why="the downloaded file is damaged, try again"
  [ "${sum%% *}" = "$2" ] || return 1
  code=write
  tar -xzf "$tmp/$file.tar.gz" -C "$tmp" 2>"$tmp/why" && sh "$tmp/lunokod/install" 2>"$tmp/why" || { why=$(sed 's/^lunokod: //' "$tmp/why"); return 1; }
}

get() { # <path> <file>
  only=
  case $from in https:*) only="--proto =https --proto-redir =https" ;; esac
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL $only --retry 2 --connect-timeout 15 --speed-limit 1000 --speed-time 60 -o "$2" "$from/dl/$1" 2>"$tmp/why"
  else
    wget -nv -T 60 -O "$2" "$from/dl/$1" 2>"$tmp/why"
  fi
}

step() {
  if [ -n "$json" ]; then printf '{"step":"%s"}\n' "$1"; elif [ -n "$2" ]; then echo "$2"; fi
}

fail() { # <a word for a program> <text>
  if [ -n "$json" ]; then
    printf '{"error":"%s","text":"%s"}\n' "$1" "$(printf %s "$2" | tr '\n\t\r' '   ' | tr -d '\000-\037' | sed 's/[\\"]/\\&/g')"
  else
    echo "Lunokod: $2" >&2
  fi
  exit 1
}

main "$@" # last, so a script cut off on the way does nothing
