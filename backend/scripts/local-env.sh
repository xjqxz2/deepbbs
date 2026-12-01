#!/usr/bin/env bash
# DeepBBS 开发环境变量（本机沙箱专用）。
# 说明：当前 DSH 会话只允许写入工作区，Go 默认的 GOMODCACHE/GOCACHE/GOPATH
# 位于 ~/.gvm 与 ~/.cache，属工作区外，写入会被拒绝，因此把缓存迁移到工作区
# 的 .cache 目录；正式 CI 上无需该脚本，直接用系统 Go 即可。
source /home/xjqxz/.gvm/scripts/gvm >/dev/null 2>&1 || true
export GOPATH="/home/xjqxz/Workplace/deepbbs/.cache/gopath"
export GOMODCACHE="${GOPATH}/pkg/mod"
export GOCACHE="${GOPATH}/build-cache"
export GOPROXY="https://goproxy.cn,direct"
export CGO_ENABLED=0
mkdir -p "$GOMODCACHE" "$GOCACHE"
