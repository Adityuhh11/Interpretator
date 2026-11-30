.PHONY: build test lint fmt

build:
	go build ./...

test:
	go test -race -cover ./...

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2 run ./...

fmt:
	gofmt -l -w .
