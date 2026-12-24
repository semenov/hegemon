# Installs the `hegemon` command, as hangar does, and `tower`, its name from before the rename, as
# a link to it. Built next to the old binary and renamed over it, so a running `hegemon serve`
# keeps its old copy until it restarts: by itself, once nothing is at work (backend/update.go). Signed, so macOS remembers what
# was allowed to it (tools/sign.sh).
BIN ?= $(HOME)/.local/bin/hegemon

install:
	cd backend && go build -o $(BIN).new .
	tools/sign.sh $(BIN).new
	mv -f $(BIN).new $(BIN)
	ln -sf hegemon $(dir $(BIN))tower
	@echo "installed $(BIN)"

.PHONY: install
