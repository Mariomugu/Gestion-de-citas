.PHONY: check install test

check:
	gofmt -e internal/

install:
	go mod download

test:
	go test ./...
