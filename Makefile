# zlib-lite 本地构建脚本
#   make               构建当前平台，产物 bin/zlib-lite
#   make size           查看产物大小
#   make clean          删除当前平台产物
#   make install        安装到 ~/.local/bin（可用 INSTALL_DIR=... 覆盖）
#   make darwin-arm64   macOS Apple Silicon
#   make darwin-amd64   macOS Intel
#   make linux-amd64    Linux x86_64
#   make windows-amd64  Windows x86_64 -> bin/zlib-lite.exe
# Go 不在 PATH 时: make GO=/你的/go/bin/go

GO ?= go
BIN := bin/zlib-lite
INSTALL_DIR ?= $(HOME)/.local/bin
VERSION ?= v0.0.0-lite
TRIM := -trimpath
LDFLAGS := -s -w -X github.com/heartleo/zlib/internal/zlib.Version=$(VERSION)
SRC := cmd/zlib-lite/main.go internal/lite/*.go internal/zlib/*.go

.PHONY: all check-go size clean install darwin-arm64 darwin-amd64 linux-amd64 windows-amd64

all: check-go $(BIN)

check-go:
	@command -v $(GO) >/dev/null 2>&1 || { echo "找不到 Go。请先装 Go 1.26.11+，或用 make GO=/path/to/go 指定路径"; exit 1; }

$(BIN): $(SRC) go.mod go.sum
	@mkdir -p bin
	$(GO) build $(TRIM) -ldflags="$(LDFLAGS)" -o $(BIN) ./cmd/zlib-lite
	@echo "已构建 $(BIN)"

size: $(BIN)
	@ls -lh $(BIN)

clean:
	rm -f $(BIN)

install: $(BIN)
	@mkdir -p $(INSTALL_DIR)
	@cp $(BIN) $(INSTALL_DIR)/.zlib-lite.tmp
	@chmod +x $(INSTALL_DIR)/.zlib-lite.tmp
	@mv -f $(INSTALL_DIR)/.zlib-lite.tmp $(INSTALL_DIR)/zlib-lite
	@echo "已安装到 $(INSTALL_DIR)/zlib-lite"

darwin-arm64: check-go
	@mkdir -p bin
	GOOS=darwin GOARCH=arm64 $(GO) build $(TRIM) -ldflags="$(LDFLAGS)" -o bin/zlib-lite-darwin-arm64 ./cmd/zlib-lite

darwin-amd64: check-go
	@mkdir -p bin
	GOOS=darwin GOARCH=amd64 $(GO) build $(TRIM) -ldflags="$(LDFLAGS)" -o bin/zlib-lite-darwin-amd64 ./cmd/zlib-lite

linux-amd64: check-go
	@mkdir -p bin
	GOOS=linux GOARCH=amd64 $(GO) build $(TRIM) -ldflags="$(LDFLAGS)" -o bin/zlib-lite-linux-amd64 ./cmd/zlib-lite

windows-amd64: check-go
	@mkdir -p bin
	GOOS=windows GOARCH=amd64 $(GO) build $(TRIM) -ldflags="$(LDFLAGS)" -o bin/zlib-lite.exe ./cmd/zlib-lite
