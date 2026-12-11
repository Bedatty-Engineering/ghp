GO ?= go
BUILD_DIR ?= dist
INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: build install help

help:
	@printf '%s\n' 'Targets:' '  make build    Build ghp in $(BUILD_DIR)/ghp' '  make install  Build and install ghp in $(INSTALL_DIR)' '  make help     Show this help'

build:
	@mkdir -p "$(BUILD_DIR)"
	$(GO) build -trimpath -o "$(BUILD_DIR)/ghp" ./cmd/ghp

install: build
	@mkdir -p "$(INSTALL_DIR)"
	install -m 755 "$(BUILD_DIR)/ghp" "$(INSTALL_DIR)/ghp"
	@printf 'Installed ghp to %s/ghp\n' "$(INSTALL_DIR)"
