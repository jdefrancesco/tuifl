.PHONY: run build test fmt

run:
	go run ./cmd/tuifl

build:
	go build ./cmd/tuifl

test:
	go test ./...

fmt:
	gofmt -w .
