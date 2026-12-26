# Installs the `hegemon` command, as hangar does, and `tower`, its name from before the rename, as
# a link to it. Built next to the old binary and renamed over it, so a running `hegemon serve`
# keeps its old copy until it restarts: by itself, in ten minutes at most (backend/update.go). Signed, so macOS remembers what
# was allowed to it (tools/sign.sh).
BIN ?= $(HOME)/.local/bin/hegemon

install:
	cd backend && ../tools/go.sh build -o $(BIN).new .
	tools/sign.sh $(BIN).new
	mv -f $(BIN).new $(BIN)
	ln -sf hegemon $(dir $(BIN))tower
	@tools/keep-mine.sh
	@echo "installed $(BIN)"

# The server for Linux, one file with nothing else needed, for both kinds of processor: dist/hegemon-linux-amd64 and -arm64.
# With HOST=me@server it's also put there, as ~/.local/bin/hegemon (docs/linux.md); a server at work goes over to it by itself.
linux:
	cd backend && for a in amd64 arm64; do CGO_ENABLED=0 GOOS=linux GOARCH=$$a ../tools/go.sh build -trimpath -ldflags="-s -w" -o ../dist/hegemon-linux-$$a . || exit 1; done
	@ls -lh dist
ifdef HOST
	tools/to-linux.sh $(HOST)
endif

.PHONY: install linux
