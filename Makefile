TARGET := bin/wiz
PKG    := ./cmd/wiz

VERSION  := $(shell git describe --tags --abbrev=0 2>/dev/null || git rev-parse --short HEAD 2>/dev/null || echo dev)
BUILD    := $(shell date +%Y-%m-%dT%H:%M:%S%z)
DEV_MODE := $(if $(filter production,$(GO_ENV)),false,true)

LDFLAGS := -X=main.Version=$(VERSION) -X=main.Build=$(BUILD) -X=main.devMode=$(DEV_MODE)
GO_FILES := $(shell find . -type f -name '*.go' -not -path './vendor/*' -not -path '*/.*')

.PHONY: all build install uninstall clean fmt check test run

all: check build

$(TARGET): $(GO_FILES)
	@mkdir -p $(dir $(TARGET))
	@go build -ldflags "$(LDFLAGS)" -o $(TARGET) $(PKG)

build: $(TARGET)

install:
	@go install -ldflags "$(LDFLAGS)" $(PKG)

uninstall: clean
	@rm -f "$$(command -v $(notdir $(TARGET)))"

clean:
	@rm -rf $(dir $(TARGET))

fmt:
	@gofmt -s -w $(GO_FILES)

check:
	@test -z "$$(gofmt -l $(GO_FILES) | tee /dev/stderr)" || echo "[WARN] Run 'make fmt' to fix formatting"
	@go vet ./...
	@golangci-lint run ./...

test:
	@go test ./...

run: build
	@$(TARGET)
