.PHONY: build run test tidy

build:
	go build ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy
