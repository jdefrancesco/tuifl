.DEFAULT_GOAL := help

SHELL ?= /bin/bash

GO ?= go
GOFMT ?= gofmt

PKGS := ./...
CMD_DIR := ./cmd/tuifl
BINARY ?= tuifl

# Show available targets
.PHONY: help
help: 
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*##/ {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: tidy
tidy: 
	$(GO) mod tidy

.PHONY: fmt
fmt: 
	$(GOFMT) -w .

.PHONY: fmt-check
fmt-check: 
	@test -z "$$($(GOFMT) -l .)" || (echo "gofmt needed:"; $(GOFMT) -l .; exit 1)

.PHONY: vet
vet: 
	$(GO) vet $(PKGS)

.PHONY: build
build: #
	$(GO) build -o $(BINARY) $(CMD_DIR)

.PHONY: run
run: 
	$(GO) run $(CMD_DIR)

# Run unit tests
.PHONY: test
test: 
	$(GO) test $(PKGS)

# Race detection. 
.PHONY: test-race
test-race: 
	$(GO) test -race $(PKGS)

# Verbose test output, showing all test names and their results
.PHONY: test-verbose
test-verbose: 
	$(GO) test -v $(PKGS)

.PHONY: cover
cover: 
	$(GO) test -cover $(PKGS)

# Generate coverage HTML at ./coverage.html
.PHONY: cover-html
cover-html: 
	$(GO) test -coverprofile=coverage.out $(PKGS)
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "wrote coverage.html"

.PHONY: check
check: fmt-check vet test 

# Install binary to GOPATH/bin
.PHONY: install
install: 
	$(GO) install $(CMD_DIR)

# Remove build artifacts
.PHONY: clean
clean: 
	rm -f $(BINARY) coverage.out coverage.html
