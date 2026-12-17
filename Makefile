# Makefile for Gerrit CLI (gerry)

# Binary name
BINARY_NAME=gerry
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOINSTALL=$(GOCMD) install

# Build variables
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Output directory
OUTPUT_DIR=bin

all: build

build:
	mkdir -p $(OUTPUT_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/$(BINARY_NAME) -v ./cmd/gerry

clean:
	$(GOCLEAN)
	rm -rf $(OUTPUT_DIR)

test:
	$(GOTEST) -v ./...

test-coverage:
	$(GOTEST) -v -cover -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Regenerate docs/commands and man/ from the command tree
docs:
	$(GOCMD) run ./cmd/gendocs

# Install man pages (generated into man/ by `make docs`)
install-man:
	@echo "Installing man pages..."
	@if [ -w /usr/local/share/man/man1 ]; then \
		cp man/*.1 /usr/local/share/man/man1/; \
		echo "Installed man pages to /usr/local/share/man/man1/"; \
	elif [ -w /usr/share/man/man1 ]; then \
		cp man/*.1 /usr/share/man/man1/; \
		echo "Installed man pages to /usr/share/man/man1/"; \
	else \
		mkdir -p $(HOME)/.local/share/man/man1; \
		cp man/*.1 $(HOME)/.local/share/man/man1/; \
		echo "Installed man pages to $(HOME)/.local/share/man/man1/"; \
		echo "⚠️  Add $(HOME)/.local/share/man to MANPATH if needed"; \
		echo "Add this to your shell profile: export MANPATH=\"\$$HOME/.local/share/man:\$$MANPATH\""; \
	fi

install: build
	@echo "Installing gerry..."
# The destination is removed first: overwriting a Mach-O in place invalidates its
# code signature on macOS, and the next `gerry` run dies with SIGKILL (exit 137).
	@if [ -w /usr/local/bin ]; then \
		rm -f /usr/local/bin/$(BINARY_NAME); \
		cp $(OUTPUT_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME); \
		echo "Installed to /usr/local/bin/$(BINARY_NAME)"; \
	else \
		mkdir -p $(HOME)/bin; \
		rm -f $(HOME)/bin/$(BINARY_NAME); \
		cp $(OUTPUT_DIR)/$(BINARY_NAME) $(HOME)/bin/$(BINARY_NAME); \
		echo "Installed to $(HOME)/bin/$(BINARY_NAME)"; \
		echo "⚠️  Make sure $(HOME)/bin is in your PATH"; \
		echo "Add this to your shell profile: export PATH=\"\$$HOME/bin:\$$PATH\""; \
	fi

install-go: build
	$(GOINSTALL) ./cmd/gerry

update: clean build install
	@echo "✅ gerry updated successfully!"
	@gerry version

# Cross compilation
build-linux:
	mkdir -p $(OUTPUT_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/$(BINARY_NAME)-linux-amd64 -v ./cmd/gerry

build-windows:
	mkdir -p $(OUTPUT_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/$(BINARY_NAME)-windows-amd64.exe -v ./cmd/gerry

build-darwin:
	mkdir -p $(OUTPUT_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/$(BINARY_NAME)-darwin-amd64 -v ./cmd/gerry
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/$(BINARY_NAME)-darwin-arm64 -v ./cmd/gerry

build-all: build-linux build-windows build-darwin

# Development helpers
run:
	$(GOCMD) run ./cmd/gerry

fmt:
	$(GOCMD) fmt ./...

vet:
	$(GOCMD) vet ./...

lint:
	golangci-lint run

.PHONY: all build clean test test-coverage deps install install-go install-man update build-linux build-windows build-darwin build-all run fmt vet lint