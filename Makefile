.DEFAULT_GOAL := help

SHELL := /bin/bash

GO ?= go
GOFMT ?= gofmt

PKGS := ./...
CMD_DIR := ./cmd/tuifl
BINARY ?= tuifl

.PHONY: help
help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*##/ {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: tidy
tidy: ## go mod tidy
	$(GO) mod tidy

.PHONY: fmt
fmt: ## gofmt all Go files
	$(GOFMT) -w .

.PHONY: fmt-check
fmt-check: ## Check formatting (fails if gofmt would change files)
	@test -z "$$($(GOFMT) -l .)" || (echo "gofmt needed:"; $(GOFMT) -l .; exit 1)

.PHONY: vet
vet: ## go vet
	$(GO) vet $(PKGS)

.PHONY: build
build: ## Build the app
	$(GO) build -o $(BINARY) $(CMD_DIR)

.PHONY: run
run: ## Run the app
	$(GO) run $(CMD_DIR)

.PHONY: test
test: ## Run unit tests
	$(GO) test $(PKGS)

.PHONY: test-race
test-race: ## Run unit tests with the race detector
	$(GO) test -race $(PKGS)

.PHONY: test-verbose
test-verbose: ## Run unit tests (verbose)
	$(GO) test -v $(PKGS)

.PHONY: cover
cover: ## Run tests and print coverage summary
	$(GO) test -cover $(PKGS)

.PHONY: cover-html
cover-html: ## Generate coverage HTML at ./coverage.html
	$(GO) test -coverprofile=coverage.out $(PKGS)
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "wrote coverage.html"

.PHONY: check
check: fmt-check vet test ## Run format check, vet, and tests

.PHONY: install
install: ## Install binary to GOPATH/bin
	$(GO) install $(CMD_DIR)

.PHONY: clean
clean: ## Remove build artifacts
	rm -f $(BINARY) coverage.out coverage.html
