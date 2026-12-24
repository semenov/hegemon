#!/bin/sh
# Installs Hegemon on this computer, a Mac or Linux, or updates it:
#   curl -fsSL https://hegemon.semenov.ai/install | sh
# Without questions, a line of JSON for each step (what the app runs): ... | sh -s -- --json
# No root needed: the program goes to ~/.local/bin, the service is the user's own. To remove: hegemon uninstall
# It only downloads and checks; the rest is in the program itself, `hegemon setup`. docs/release.md in github.com/semenov/hegemon

main() {
  set -u
  from=${HEGEMON_FROM:-https://hegemon.semenov.ai}
  json= replace=
  for a in "$@"; do
    case $a in
      --json) json=1 ;;
      --replace) replace=--replace ;;
      *) echo "hegemon: unknown option $a (there are --json and --replace)" >&2; exit 2 ;;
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
      [ "${v%%.*}" -ge 13 ] || fail system "Hegemon needs macOS 13 or later, this is $v"
      # A shell under Rosetta calls the Mac an Intel one.
      if [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then arch=arm64; else arch=amd64; fi ;;
    Linux)
      os=linux
      case $(uname -m) in
        x86_64 | amd64) arch=amd64 ;;
        aarch64 | arm64) arch=arm64 ;;
        *) fail system "there's no Hegemon for this processor: $(uname -m)" ;;
      esac ;;
    *) fail system "Hegemon runs on macOS and Linux, not on $(uname -s)" ;;
  esac

  bin=$HOME/.local/bin
  mkdir -p "$bin" && tmp=$(mktemp -d "$bin/.hegemon.XXXXXX") || fail write "can't write to $bin"
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM HUP

  step download "Downloading Hegemon..."
  get latest/release.txt "$tmp/release.txt" || fail network "can't download from $from: $(cat "$tmp/why")"
  version=$(sed -n '1s/^hegemon \([0-9][0-9.]*\) .*/\1/p' "$tmp/release.txt")
  file=hegemon-$os-$arch.gz
  want=$(awk -v f="$file" '$2 == f {print $1}' "$tmp/release.txt")
  [ -n "$version" ] && [ -n "$want" ] || fail damaged "$from gave something else than the list of files"
  get "$version/$file" "$tmp/$file" || fail network "can't download from $from: $(cat "$tmp/why")"
  step check ""
  if command -v sha256sum >/dev/null 2>&1; then sum=$(sha256sum < "$tmp/$file"); else sum=$(shasum -a 256 < "$tmp/$file"); fi
  [ "${sum%% *}" = "$want" ] || fail damaged "the downloaded file is damaged, try again"
  gzip -dc "$tmp/$file" > "$tmp/hegemon" 2>"$tmp/why" && chmod 755 "$tmp/hegemon" || fail write "$(cat "$tmp/why")"
  "$tmp/hegemon" version >/dev/null 2>"$tmp/why" || fail system "the program doesn't run here: $(cat "$tmp/why")"

  if [ -n "$json" ]; then
    "$tmp/hegemon" setup --json $replace </dev/null
  elif (: </dev/tty) 2>/dev/null; then # its own input is this script
    "$tmp/hegemon" setup $replace </dev/tty
  else
    "$tmp/hegemon" setup $replace </dev/null
  fi
}

get() { # <path> <file>
  only=
  case $from in https:*) only="--proto =https --proto-redir =https" ;; esac
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL $only --retry 2 --connect-timeout 15 --speed-limit 1000 --speed-time 60 -o "$2" "$from/dl/$1" 2>"$tmp/why"
  else
    wget -q -T 60 -O "$2" "$from/dl/$1" 2>"$tmp/why"
  fi
}

step() {
  if [ -n "$json" ]; then printf '{"step":"%s"}\n' "$1"; elif [ -n "$2" ]; then echo "$2"; fi
}

fail() { # <a word for a program> <text>
  if [ -n "$json" ]; then
    printf '{"error":"%s","text":"%s"}\n' "$1" "$(printf %s "$2" | tr '\n\t\r' '   ' | tr -d '\000-\037' | sed 's/[\\"]/\\&/g')"
  else
    echo "hegemon: $2" >&2
  fi
  exit 1
}

main "$@" # last, so a script cut off on the way does nothing
