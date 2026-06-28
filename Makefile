GOCACHE := $(CURDIR)/.cache/go-build
GOLANGCI_LINT_CACHE := $(CURDIR)/.cache/golangci-lint

.PHONY: fmt lint test

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './.git/*')

lint:
	GOCACHE=$(GOCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) golangci-lint run ./...

test:
	GOCACHE=$(GOCACHE) go test ./...
