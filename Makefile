# orgnotes — single static binary build
BINARY  = orgnotes
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  = -s -w -X main.version=$(VERSION)

# Fetch dependencies (run once after cloning or after go.mod changes)
.PHONY: deps
deps:
	go mod tidy

# Static build (no CGO)
.PHONY: build
build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

# Static Linux binary (for deploy / Docker)
.PHONY: build-linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BINARY)-linux-amd64 .

# Static macOS binary (arm64 / Apple Silicon)
.PHONY: build-mac-arm
build-mac-arm:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BINARY)-darwin-arm64 .

# Static macOS binary (Intel)
.PHONY: build-mac-amd
build-mac-amd:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BINARY)-darwin-amd64 .

# Build all platforms
.PHONY: all
all: build-linux build-mac-arm build-mac-amd

.PHONY: run
run:
	go run . --addr :8080 --dir ./notes

.PHONY: clean
clean:
	rm -f $(BINARY) $(BINARY)-*
