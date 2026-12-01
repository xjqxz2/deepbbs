# syntax=docker/dockerfile:1.7
# DeepBBS 单镜像：Vue 构建 -> Go embed 编译 -> Alpine 运行。
#
# 构建：
#   docker build -t deepbbs:local .
#
# 说明：
# - 前端产物通过 -tags embedui 嵌入 Go 二进制，运行期不需要静态文件目录；
# - CGO_ENABLED=0，使用纯 Go SQLite 驱动，Alpine 无需 gcc；
# - 运行层非 root（uid 10001），数据卷挂在 /app/data。

ARG NODE_VERSION=22
ARG GO_VERSION=1.26
ARG ALPINE_VERSION=3.22
ARG GOPROXY=https://goproxy.cn,direct

# ---------- 前端构建 ----------
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-alpine AS ui
WORKDIR /src/frontend
# 先复制依赖清单，最大化利用 Docker 层缓存。
COPY frontend/package.json frontend/package-lock.json frontend/.npmrc ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# ---------- 后端编译（嵌入前端） ----------
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS backend
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown
ARG GOPROXY
ENV CGO_ENABLED=0 GOPROXY=${GOPROXY}
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY backend/ ./
# 前端产物必须存在于 web/dist 才能使用 embedui 标签编译。
COPY --from=ui /src/frontend/dist ./web/dist
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -tags embedui \
      -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildTime=${BUILD_TIME}" \
      -o /out/deepbbs .

# ---------- 运行层 ----------
FROM alpine:${ALPINE_VERSION}
# 国内构建可传 --build-arg APK_MIRROR=mirrors.tuna.tsinghua.edu.cn 加速 apk。
ARG APK_MIRROR=
RUN if [ -n "$APK_MIRROR" ]; then \
      sed -i "s|dl-cdn.alpinelinux.org|${APK_MIRROR}|g" /etc/apk/repositories; \
    fi \
    && apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S -g 10001 deepbbs \
    && adduser -S -D -H -u 10001 -G deepbbs deepbbs

WORKDIR /app
COPY --from=backend /out/deepbbs /app/deepbbs
COPY backend/configs /app/configs
RUN mkdir -p /app/data && chown -R deepbbs:deepbbs /app

USER deepbbs
ENV HOME=/app \
    TZ=Asia/Shanghai \
    DEEPBBS_CONFIG=/app/configs/app.yaml \
    DEEPBBS_DB_PATH=/app/data/deepbbs.db \
    DEEPBBS_ADDR=0.0.0.0:8080 \
    DEEPBBS_BASE_URL=http://localhost:8080 \
    DEEPBBS_ENV=prod \
    DEEPBBS_MODE=release \
    DEEPBBS_LOG_FORMAT=json \
    DEEPBBS_AUTO_MIGRATE=true

VOLUME ["/app/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/app/deepbbs", "serve"]
