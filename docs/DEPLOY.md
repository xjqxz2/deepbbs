# DeepBBS 部署手册

本文档对应服务器 **root@peon.top** 的部署方式，完全对齐 `deeptalk` 的范式：

```text
GitHub Actions
  ├─ test：Go test + 前端 typecheck/lint/build
  ├─ image：Docker build（Alpine，前端 embed）→ push ghcr.io/xjqxz2/deepbbs
  └─ deploy（v* tag）：SSH 到服务器执行 /srv/deepbbs/deploy.sh <tag>

服务器
  └─ Nginx（deepbbs.peon.top，443）
       └─ 127.0.0.1:8080
            └─ Docker: deepbbs（Alpine，非 root，SQLite 数据卷）
```

## 1. 服务器目录

```text
/srv/deepbbs/
├── docker-compose.prod.yml   # 只拉镜像，不在服务器构建
├── deploy.sh                 # 备份 / 拉取 / 启动 / 健康检查 / 回滚 / 清理
├── .env                      # 镜像、端口、JWT 密钥（600，禁止提交）
├── data/                     # SQLite（deepbbs.db + wal + shm）
└── backups/                  # 部署前数据备份（保留 14 天）
```

首次创建：

```bash
mkdir -p /srv/deepbbs/{data,backups}
cd /srv/deepbbs

# 从仓库复制
install -m 644 deploy/docker-compose.prod.yml ./docker-compose.prod.yml
install -m 755 deploy/deploy.sh ./deploy.sh
install -m 600 deploy/.env.example ./.env

# 生成随机 JWT 密钥并写入 .env（不要提交）
SECRET="$(openssl rand -hex 32)"
sed -i "s|^DEEPBBS_JWT_SECRET=.*|DEEPBBS_JWT_SECRET=${SECRET}|" .env
```

`.env` 关键项：

| 变量 | 说明 |
| --- | --- |
| `DEEPBBS_IMAGE` | `ghcr.1ms.run/xjqxz2/deepbbs`（当前可用代理）或 `deepbbs`（本地构建） |
| `DEEPBBS_IMAGE_TAG` | `latest` 或版本 tag；deploy.sh 会自动更新 |
| `DEEPBBS_PORT` | 本机回环端口，默认 `8080` |
| `DEEPBBS_DATA_DIR` | 数据目录，默认 `/srv/deepbbs/data` |
| `DEEPBBS_BASE_URL` | `https://deepbbs.peon.top` |
| `DEEPBBS_JWT_SECRET` | ≥32 字符，生产必填 |

## 2. 构建镜像

### 方式 A：GitHub Actions（推荐）

推送到 `main` 或打 `v*` tag 后，`.github/workflows/docker.yml` 会：

1. 跑 `go test ./...` 与前端 typecheck / lint / build；
2. 用根目录 `Dockerfile` 构建 `linux/amd64` 镜像（Node 22 Alpine → Go 1.26 Alpine → Alpine 运行层）；
3. 推送到 `ghcr.io/xjqxz2/deepbbs`。

**首次推送后必须把 Package 设为公开**，否则服务器匿名拉取会失败：

> GitHub → 个人主页 → Packages → `deepbbs` → Package settings → Change visibility → Public

当前服务器使用 `ghcr.1ms.run` 代理（`ghcr.nju.edu.cn` 对部分新包返回 502），
该代理的认证信息已存在于服务器 Docker 配置中。若换新服务器，可先执行：

```bash
echo "<GitHub PAT，需 read:packages>" | docker login ghcr.1ms.run -u xjqxz2 --password-stdin
```

### 方式 B：服务器本地构建（无 CI 时的兜底）

```bash
cd /tmp
# 把仓库同步到服务器（或在服务器 clone）
rsync -az --delete \
  --exclude .git --exclude .cache --exclude node_modules \
  --exclude frontend/dist --exclude backend/bin --exclude backend/data \
  ./ root@peon.top:/tmp/deepbbs-build/

ssh root@peon.top
cd /tmp/deepbbs-build
docker build \
  --build-arg VERSION=local \
  --build-arg APK_MIRROR=mirrors.tuna.tsinghua.edu.cn \
  -t deepbbs:local .
```

本地镜像部署时，把 `/srv/deepbbs/.env` 改为：

```dotenv
DEEPBBS_IMAGE=deepbbs
DEEPBBS_IMAGE_TAG=local
```

然后执行：

```bash
cd /srv/deepbbs
SKIP_PULL=1 ./deploy.sh local
```

## 3. Nginx 与 TLS

`deepbbs.peon.top` 与 `deeptalk.peon.top` 共用 `*.peon.top` 泛域名证书
（`/root/.acme.sh/peon.top_ecc/`），无需单独签发。

```bash
install -m 644 deploy/nginx/deepbbs.peon.top.conf /etc/nginx/conf.d/
nginx -t
systemctl reload nginx
```

配置要点：

- `deepbbs.peon.top:443` → `127.0.0.1:8080`；
- `/mcp` 单独关闭 `proxy_buffering` / `proxy_request_buffering`，`proxy_read_timeout 3600s`，
  保证 MCP POST 的 SSE 响应可以流式下发；standalone GET 由应用按规范返回 405。
- `/healthz` 不记访问日志；
- 80 端口保留 ACME challenge 并 301 到 HTTPS；
- 容器端口只绑定 `127.0.0.1`，不直接暴露公网。

## 4. 部署

### 手动部署

```bash
cd /srv/deepbbs

# 拉取 GHCR 上的指定版本并启动（自动备份 + 健康检查 + 回滚）
./deploy.sh latest
./deploy.sh v1.0.0

# 本地镜像
SKIP_PULL=1 ./deploy.sh local
```

`deploy.sh` 行为：

1. 若 `data/deepbbs.db` 存在，先停容器，打包 `db + wal + shm` 到 `backups/`；
2. `docker compose pull`（`SKIP_PULL=1` 时跳过）；
3. `docker compose up -d --remove-orphans`；
4. 最多等待 60s 的 `/healthz`；失败时打印日志并回滚上一个 tag；
5. 成功后写回 `.env` 的 `DEEPBBS_IMAGE_TAG`；
6. 只清理本项目旧镜像，保留最近 3 个。

### GitHub Actions 自动部署

在仓库 Settings 中配置：

**Secrets**

| Name | 说明 |
| --- | --- |
| `DEPLOY_HOST` | `peon.top` |
| `DEPLOY_USER` | `root` |
| `DEPLOY_PORT` | `22`（可选） |
| `DEPLOY_SSH_KEY` | 可登录服务器的私钥（建议专用 deploy key） |
| `DEPLOY_KNOWN_HOSTS` | `ssh-keyscan peon.top` 的输出 |

**Variables**

| Name | 值 |
| --- | --- |
| `DEPLOY_ENABLED` | `true` |
| `DEPLOY_PATH` | `/srv/deepbbs`（可选，默认即此值） |

> `DEPLOY_ENABLED` 在 deploy job 内部、environment 生效后读取，放在
> Repository 或 Environment 的 Variables / Secrets 均可；大小写与首尾空格会被归一化。

之后打 tag 触发：

```bash
git tag v1.0.0
git push origin v1.0.0
```

工作流会构建并推送 `ghcr.io/xjqxz2/deepbbs:v1.0.0`，再 SSH 执行
`/srv/deepbbs/deploy.sh v1.0.0`。

## 5. 验证

```bash
# 站点与证书
curl -I https://deepbbs.peon.top/
curl -fsS https://deepbbs.peon.top/healthz

# API
curl -fsS https://deepbbs.peon.top/api/v1/stats

# MCP（本机）
cd backend
./bin/mcpcheck -mode http -endpoint https://deepbbs.peon.top/mcp
./bin/mcpcheck -mode http -endpoint https://deepbbs.peon.top/mcp -sse

# 容器与日志
cd /srv/deepbbs
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs --tail=100
```

## 6. 回滚与备份

- 自动回滚：`deploy.sh` 健康检查失败时会回到 `.env` 中记录的上一 tag；
- 手动回滚：`./deploy.sh <上一个 tag>`；
- 数据备份：`backups/deepbbs-YYYYmmdd-HHMMSS.tar.gz`，保留 14 天；
- 恢复：停止容器，清空 `data/`，解压备份，`chown -R 10001:10001 data`，再启动。

## 7. 当前部署状态

- 域名：<https://deepbbs.peon.top>（`*.peon.top` 泛域名证书）
- 目录：`/srv/deepbbs`（`data/` 为 SQLite 数据）
- 镜像：`ghcr.1ms.run/xjqxz2/deepbbs:v1.0.3`（由 `v1.0.3` tag 自动部署）
- 容器：`deepbbs`，仅监听 `127.0.0.1:8080`
- MCP：standalone GET 返回 405（客户端自动降级为 POST），POST 工具调用与 SSE 响应正常
- 自动部署：已验证。推送 `v*` tag 后 Actions 会完成 test → image → SSH deploy；
  服务器更新后自动做 SQLite 备份、健康检查与旧镜像清理。

## 8. 常见问题

**容器启动失败：`auth.jwt_secret` 校验错误**
生产镜像默认 `DEEPBBS_ENV=prod`，必须在 `.env` 提供 ≥32 字符的 `DEEPBBS_JWT_SECRET`。

**SQLite 报 `database is locked`**
镜像内使用单写连接 + WAL + `busy_timeout=5000`；若仍出现，检查是否误开了多个容器副本。

**MCP 连不上 / SSE 不返回**
确认 Nginx 的 `location = /mcp` 已关闭 `proxy_buffering` 与 `proxy_request_buffering`，
并确认 `proxy_read_timeout` 足够大。若客户端请求 standalone GET SSE，服务端会返回
405 让客户端降级为 POST；这是预期行为，不代表 MCP 不可用。

**页面 404 但 API 正常**
前端产物通过 `-tags embedui` 嵌入；确认镜像构建走了 Dockerfile（不是裸 `go build`），
或本地执行 `make build-with-web`。

**服务器拉不到镜像**
确认 GHCR Package 已设为 Public；当前服务器优先使用 `ghcr.1ms.run` 代理。
若代理也不可用，改用 `SKIP_PULL=1 ./deploy.sh local` 部署服务器本地构建的镜像。
