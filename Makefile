.PHONY: build test lint fmt

build:
	go build ./...

test:
	go test -race -cover ./...

lint:
	golangci-lint run

fmt:
	gofmt -l -w .
