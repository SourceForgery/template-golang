.DEFAULT_GOAL := build
BINARY ?= $(notdir $(shell go list -m))
.PHONY: build clean fmt-check lint test vet vuln check tools

build:
	go build -o bin/$(BINARY) .

clean:
	rm -rf bin

fmt-check:
	@files=$$(gofmt -l .) || exit 1; \
	if test -n "$$files"; then printf 'Run gofmt on:\n%s\n' "$$files"; exit 1; fi
	go mod tidy -diff

lint:
	golangci-lint run ./...

test:
	go test -race -cover ./...

vet:
	go vet ./...

vuln:
	govulncheck ./...

check: fmt-check vet lint test build vuln

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4
	go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
