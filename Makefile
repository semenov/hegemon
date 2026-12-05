# Installs the `tower` command, as hangar does. Built next to the old binary and renamed over it,
# so a running `tower serve` keeps its old copy until it restarts (tools/restart-serve.sh).
BIN ?= $(HOME)/.local/bin/tower

install:
	cd backend && go build -o $(BIN).new . && mv -f $(BIN).new $(BIN)
	@echo "installed $(BIN)"

.PHONY: install
