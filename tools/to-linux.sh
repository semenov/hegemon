#!/bin/sh
# Puts the server built by `make linux` on a Linux machine over ssh: tools/to-linux.sh [<ssh's options>] <me@server>
# Beside the old one and renamed over it, so a running server goes over to it by itself (docs/restart.md).
cd "$(dirname "$0")/.." || exit 1
case $(ssh "$@" uname -sm) in
  "Linux x86_64") arch=amd64 ;;
  "Linux aarch64" | "Linux arm64") arch=arm64 ;;
  *) echo "to-linux: no Linux on x86_64 or arm64 there, or no connection" >&2; exit 1 ;;
esac
ssh "$@" 'umask 022; mkdir -p ~/.local/bin && cat > ~/.local/bin/hegemon.new && chmod 755 ~/.local/bin/hegemon.new && mv -f ~/.local/bin/hegemon.new ~/.local/bin/hegemon' \
  < dist/hegemon-linux-$arch || exit 1
echo "hegemon ($arch) is there as ~/.local/bin/hegemon. The first time run there: ~/.local/bin/hegemon install"
