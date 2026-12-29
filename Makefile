.DEFAULT_GOAL := all

BIN_DIR ?= bin
CLI_BIN := $(BIN_DIR)/lzc
VERSION ?= $(if $(GITHUB_REF_NAME),$(GITHUB_REF_NAME),$(shell git describe --tags --always --dirty 2>/dev/null || echo dev))
LDFLAGS := -X github.com/JacobEscoto/lazycanvas/internal/updater.Version=$(VERSION)

.PHONY: all build cli gui

all: build

# Build sequentially: the Wails task may update Go module metadata.
build:
	$(MAKE) cli
	$(MAKE) gui

cli:
	mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(CLI_BIN) ./cli

gui:
	wails3 task build APP_VERSION="$(VERSION)"
