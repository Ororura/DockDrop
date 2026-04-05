APP_NAME := dockdrop
GO_FILES := $(shell rg --files -g '*.go')
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w -X 'share-qr/internal/platform.Version=$(VERSION)' -X 'share-qr/internal/platform.Commit=$(COMMIT)' -X 'share-qr/internal/platform.BuildDate=$(BUILD_DATE)'

.PHONY: build run test fmt tidy clean

build:
	mkdir -p bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o ./bin/$(APP_NAME) ./cmd/server

run:
	go run -trimpath -ldflags "$(LDFLAGS)" ./cmd/server

test:
	go test ./...

fmt:
	gofmt -w $(GO_FILES)

tidy:
	go mod tidy

clean:
	rm -rf ./bin
