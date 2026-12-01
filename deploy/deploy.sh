#!/usr/bin/env bash
# DeepBBS 服务器端部署脚本。
#
# 由 GitHub Actions 通过 SSH 调用，也可在服务器手动执行：
#   ./deploy.sh v1.0.0
#   SKIP_PULL=1 ./deploy.sh local      # 使用服务器本地镜像
#
# 职责：
#   1. 部署前备份 SQLite（db + wal + shm 一起停容器后打包）；
#   2. 拉取指定 tag 的镜像并启动 compose；
#   3. 健康检查失败时回滚到上一个 tag；
#   4. 成功后写入新 tag，并清理本项目旧镜像（保留最近 3 个）。
set -euo pipefail

TAG="${1:?usage: deploy.sh <image-tag>}"
if [[ ! "$TAG" =~ ^[A-Za-z0-9._-]+$ ]]; then
  echo "非法镜像 tag: $TAG" >&2
  exit 2
fi

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$APP_DIR"

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"
ENV_FILE=".env"
[ -f "$COMPOSE_FILE" ] || { echo "缺少 $APP_DIR/$COMPOSE_FILE" >&2; exit 1; }
[ -f "$ENV_FILE" ] || { echo "缺少 $APP_DIR/$ENV_FILE" >&2; exit 1; }

# 从 .env 读取配置（不 source，避免执行任意内容）。
ENV_DATA_DIR="$(grep -E '^DEEPBBS_DATA_DIR=' "$ENV_FILE" 2>/dev/null | tail -1 | cut -d= -f2- || true)"
ENV_PORT="$(grep -E '^DEEPBBS_PORT=' "$ENV_FILE" 2>/dev/null | tail -1 | cut -d= -f2- || true)"
ENV_IMAGE="$(grep -E '^DEEPBBS_IMAGE=' "$ENV_FILE" 2>/dev/null | tail -1 | cut -d= -f2- || true)"
ENV_TAG="$(grep -E '^DEEPBBS_IMAGE_TAG=' "$ENV_FILE" 2>/dev/null | tail -1 | cut -d= -f2- || true)"

DATA_DIR="${DEEPBBS_DATA_DIR:-${ENV_DATA_DIR:-$APP_DIR/data}}"
PORT="${DEEPBBS_PORT:-${ENV_PORT:-8080}}"
IMAGE_REPO="${DEEPBBS_IMAGE:-${ENV_IMAGE:-}}"
IMAGE_REPO="${IMAGE_REPO%:*}"
PREV_TAG="${DEEPBBS_IMAGE_TAG:-${ENV_TAG:-}}"

mkdir -p "$DATA_DIR" "$APP_DIR/backups"
# 容器以 uid 10001 运行；bind mount 必须可写。
if [ "$(id -u)" = "0" ]; then
  chown -R 10001:10001 "$DATA_DIR"
fi

echo "当前 tag: ${PREV_TAG:-none}；目标 tag: $TAG"
echo "镜像仓库: ${IMAGE_REPO:-unknown}；端口: $PORT；数据目录: $DATA_DIR"

# SQLite 的 db + wal + shm 必须在停容器后一起备份，避免复制出不一致快照。
if [ -f "$DATA_DIR/deepbbs.db" ]; then
  mkdir -p "$APP_DIR/backups"
  BACKUP="$APP_DIR/backups/deepbbs-$(date +%Y%m%d-%H%M%S).tar.gz"
  echo "停止容器以备份数据..."
  docker compose -f "$COMPOSE_FILE" stop >/dev/null 2>&1 || true
  tar -czf "$BACKUP" -C "$DATA_DIR" .
  docker compose -f "$COMPOSE_FILE" start >/dev/null 2>&1 || true
  echo "已备份: $BACKUP"
  # 只保留最近 14 天的备份。
  find "$APP_DIR/backups" -name 'deepbbs-*.tar.gz' -mtime +14 -delete 2>/dev/null || true
fi

if [ "${SKIP_PULL:-0}" = "1" ]; then
  echo "SKIP_PULL=1，跳过镜像拉取（使用本地镜像）"
else
  echo "拉取镜像 $TAG..."
  pull_ok=0
  for attempt in 1 2 3 4 5; do
    if DEEPBBS_IMAGE_TAG="$TAG" docker compose -f "$COMPOSE_FILE" pull; then
      pull_ok=1
      break
    fi
    echo "镜像拉取失败（第 ${attempt}/5 次），5 秒后重试..." >&2
    sleep 5
  done
  if [ "$pull_ok" -ne 1 ]; then
    echo "镜像拉取失败，终止部署" >&2
    exit 1
  fi
fi

echo "启动新版本..."
DEEPBBS_IMAGE_TAG="$TAG" docker compose -f "$COMPOSE_FILE" up -d --remove-orphans

echo "等待健康检查..."
ok=0
for _ in $(seq 1 30); do
  if curl -fsS "http://127.0.0.1:${PORT}/healthz" >/dev/null 2>&1; then
    ok=1
    break
  fi
  sleep 2
done

if [ "$ok" -ne 1 ]; then
  echo "健康检查失败，最近日志：" >&2
  docker compose -f "$COMPOSE_FILE" logs --tail=80 >&2 || true
  if [ -n "$PREV_TAG" ] && [ "$PREV_TAG" != "$TAG" ]; then
    echo "尝试回滚到 $PREV_TAG..." >&2
    DEEPBBS_IMAGE_TAG="$PREV_TAG" docker compose -f "$COMPOSE_FILE" up -d --remove-orphans || true
  fi
  exit 1
fi

# 健康后才写入新 tag，保证下一次回滚有目标。
if grep -qE '^DEEPBBS_IMAGE_TAG=' "$ENV_FILE"; then
  sed -i "s/^DEEPBBS_IMAGE_TAG=.*/DEEPBBS_IMAGE_TAG=${TAG}/" "$ENV_FILE"
else
  printf '\nDEEPBBS_IMAGE_TAG=%s\n' "$TAG" >> "$ENV_FILE"
fi

# prune_images 只删除本项目旧镜像：
# - 按创建时间保留最新 KEEP_IMAGES 个（默认 3：当前 + 两个可回滚版本）；
# - 正在被容器使用的镜像永不删除；
# - 只匹配本项目仓库名，不影响服务器上的 deeptalk / vaultwarden。
prune_images() {
  local keep="${KEEP_IMAGES:-3}"
  if [ -z "${IMAGE_REPO:-}" ]; then
    echo "未识别镜像仓库名，跳过旧镜像清理"
    return 0
  fi

  local removed=0 kept=0 index=0 id
  while read -r id; do
    [ -n "$id" ] || continue
    index=$((index + 1))
    if [ "$index" -le "$keep" ]; then
      kept=$((kept + 1))
      continue
    fi
    if docker ps -a --filter "ancestor=$id" --format '{{.ID}}' | grep -q .; then
      continue
    fi
    if docker rmi "$id" >/dev/null 2>&1; then
      removed=$((removed + 1))
    fi
  done < <(
    docker images --filter "reference=${IMAGE_REPO}*" --format '{{.ID}} {{.CreatedAt}}' \
      | sort -k2,3 -r \
      | awk '{print $1}' \
      | awk '!seen[$0]++'
  )
  echo "旧镜像清理：删除 ${removed} 个，保留 ${kept} 个（KEEP_IMAGES=${keep}）"
}

echo "部署成功: $TAG"
docker compose -f "$COMPOSE_FILE" ps
prune_images
