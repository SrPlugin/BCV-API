.PHONY: build run clean test deps

BINARY_NAME=bcv-api
MAIN_PATH=./cmd/server

build:
	@go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

run:
	@go run $(MAIN_PATH)/main.go

clean:
	@rm -rf bin/
	@go clean

test:
	@go test -v ./...

deps:
	@go mod download
	@go mod tidy

install: deps build

