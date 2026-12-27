.DEFAULT_GOAL := all

BIN_DIR ?= bin
CLI_BIN := $(BIN_DIR)/lazycli

.PHONY: all build cli gui

all: build

# Build sequentially: the Wails task may update Go module metadata.
build:
	$(MAKE) cli
	$(MAKE) gui

cli:
	mkdir -p $(BIN_DIR)
	go build -o $(CLI_BIN) ./cli

gui:
	wails3 task build
