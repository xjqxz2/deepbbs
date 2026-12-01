# DeepBBS 构建入口。
# 约定：CGO 关闭（SQLite 使用纯 Go 驱动 modernc/glebarez），支持交叉编译。
APP        ?= deepbbs
BIN_DIR    ?= bin
WEB_DIR    ?= ../frontend
WEB_DIST   := web/dist
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT     ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

GOFLAGS := -trimpath
CGO     ?= 0
LDFLAGS := -s -w \
  -X main.version=$(VERSION) \
  -X main.commit=$(COMMIT) \
  -X main.buildTime=$(BUILD_TIME)

GOPROXY ?= https://goproxy.cn,direct
GOSUMDB ?= sum.golang.google.cn
export GOPROXY GOSUMDB

.PHONY: all build build-with-web web-dist build-linux build-linux-arm64 build-windows build-darwin build-all run test test-race fmt vet tidy clean

all: build

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP) .

# 构建前端并把 dist 复制到 web/dist，再用 embedui 标签编译单二进制。
build-with-web: web-dist
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) go build $(GOFLAGS) -tags embedui -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP) .

web-dist:
	cd $(WEB_DIR) && npm ci --no-audit --no-fund && npm run build
	rm -rf $(WEB_DIST)
	cp -R $(WEB_DIR)/dist $(WEB_DIST)

build-linux:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP)-linux-amd64 .

build-linux-arm64:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) GOOS=linux GOARCH=arm64 go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP)-linux-arm64 .

build-windows:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) GOOS=windows GOARCH=amd64 go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP)-windows-amd64.exe .

build-darwin:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) GOOS=darwin GOARCH=arm64 go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP)-darwin-arm64 .

build-all: build-linux build-linux-arm64 build-windows build-darwin
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=$(CGO) GOOS=darwin GOARCH=amd64 go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(APP)-darwin-amd64 .

run:
	go run . serve

test:
	go test ./...

# 竞态检测需要 CGO；仅在具备 C 工具链的机器上使用。
test-race:
	CGO_ENABLED=1 go test -race ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR) $(WEB_DIST)
