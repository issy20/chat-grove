# Makefile for chat-grove — AI-powered knowledge tree CLI
#
# Usage:
#   make build                       — current OS/ARCH 向けに bin/chatgrove を生成
#   make test                        — go test -race -cover ./...
#   make release [VERSION=1.2.3]     — 4 OS/ARCH 向けに dist/chatgrove-* を生成
#   make checksums                   — dist/SHA256SUMS を生成
#   make clean                       — bin/ と dist/ を削除

# VERSION は CLI 引数 → 環境変数 → git describe の順で決定
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE    := $(shell date -u +%Y-%m-%d)
LDFLAGS := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(DATE)

# クロスコンパイル対象
TARGETS := darwin/arm64 darwin/amd64 linux/amd64 windows/amd64

.PHONY: build test release checksums clean help

# デフォルトターゲット
help:
	@echo "Available targets:"
	@echo "  make build       - build bin/chatgrove for current OS/ARCH"
	@echo "  make test        - run all tests with -race -cover"
	@echo "  make release     - cross-compile to dist/chatgrove-<version>-<os>-<arch>"
	@echo "  make checksums   - generate dist/SHA256SUMS"
	@echo "  make clean       - remove bin/ and dist/"
	@echo ""
	@echo "VERSION=$(VERSION)"
	@echo "COMMIT=$(COMMIT)"
	@echo "DATE=$(DATE)"

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/chatgrove ./cmd/chatgrove

test:
	go test -race -cover ./...

release: clean
	@mkdir -p dist
	@for target in $(TARGETS); do \
		os=$${target%/*}; arch=$${target#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="dist/chatgrove-$(VERSION)-$$os-$$arch$$ext"; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 \
			go build -ldflags "$(LDFLAGS)" -o $$out ./cmd/chatgrove || exit 1; \
	done

checksums:
	@cd dist && shasum -a 256 chatgrove-* > SHA256SUMS
	@echo "wrote dist/SHA256SUMS"

clean:
	rm -rf bin dist
