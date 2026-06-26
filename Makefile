BINARY=mockigo
MAIN_PACKAGE=./cmd/mockigo/

.PHONY: all build run test test-cover vet fmt lint tidy deps clean

all: fmt vet test build

build:
	go build -o $(BINARY) $(MAIN_PACKAGE)

run:
	go run $(MAIN_PACKAGE)

test:
	go test -v ./...

test-cover:
	go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out

vet:
	go vet ./...

fmt:
	go fmt ./...

lint: fmt vet

tidy:
	go mod tidy

deps:
	go mod download

clean:
	rm -f $(BINARY) coverage.out
