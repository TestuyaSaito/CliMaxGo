APP_NAME := climaxgo
BUILD_DIR := bin
MAIN_PKG := ./cmd/climaxgo

# Build flags
VERSION ?= dev
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: all build run test lint clean fmt vet

all: lint test build

build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PKG)

run: build
	./$(BUILD_DIR)/$(APP_NAME)

test:
	go test ./... -v -race -count=1

test-cover:
	go test ./... -coverprofile=coverage.txt -covermode=atomic
	go tool cover -html=coverage.txt -o coverage.html

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	goimports -w .

vet:
	go vet ./...

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.txt coverage.html

dev: build
	./$(BUILD_DIR)/$(APP_NAME) --network devnet

deps:
	go mod tidy
	go mod verify
