# Installs the `lunokod` command, and the names it had before, `hegemon` and `tower`, as links to it (docs/renaming.md). Built next to the old binary and renamed over it, so a running `lunokod serve`
# keeps its old copy until it restarts: by itself, in ten minutes at most (backend/update.go). Signed, so macOS remembers what
# was allowed to it (tools/sign.sh).
BIN ?= $(HOME)/.local/bin/lunokod

install:
	cd backend && ../tools/go.sh build -o $(BIN).new .
	tools/sign.sh $(BIN).new
	mv -f $(BIN).new $(BIN)
	@for n in hegemon tower; do ln -sfn $(notdir $(BIN)) $(dir $(BIN)).$$n.link && mv -f $(dir $(BIN)).$$n.link $(dir $(BIN))$$n || exit 1; done
	@tools/keep-mine.sh
	@echo "installed $(BIN)"

# The server for Linux, one file with nothing else needed, for both kinds of processor: dist/lunokod-linux-amd64 and -arm64.
# With HOST=me@server it's also put there, as ~/.local/bin/lunokod (docs/linux.md); a server at work goes over to it by itself.
linux:
	cd backend && for a in amd64 arm64; do CGO_ENABLED=0 GOOS=linux GOARCH=$$a ../tools/go.sh build -trimpath -ldflags="-s -w" -o ../dist/lunokod-linux-$$a . || exit 1; done
	@ls -lh dist
ifdef HOST
	tools/to-linux.sh $(HOST)
endif

.PHONY: install linux
