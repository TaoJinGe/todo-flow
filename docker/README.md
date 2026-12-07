# Todo Flow 服务端 Docker 部署

本目录包含同步服务端的容器化文件：

| 文件 | 作用 |
| --- | --- |
| `Dockerfile.server` | 多阶段构建：`golang:1.26-alpine` 编译，`gcr.io/distroless/static-debian12:nonroot` 运行 |
| `docker-compose.yml` | `server` + `postgres:17-alpine`，可选 `caddy` TLS profile；命名卷、健康检查、`service_healthy` 依赖 |
| `Caddyfile` | 内置 Caddy：自动 HTTPS、HSTS、4 MiB 请求体上限、安全响应头 |
| `.env.example` | 环境变量模板（无真实密钥），复制为 `.env` 后填写 |

> 本项目开发环境没有 Docker，因此本目录**未实际执行过** `docker build` / `docker compose up`。详见
> [`docs/server-deployment.md`](../docs/server-deployment.md) 的“验证状态”一节。

## 1. 准备

要求：Docker Engine 24+（含 Compose V2）。

```bash
cd docker
cp .env.example .env
# 编辑 .env：
# - POSTGRES_PASSWORD：URL 安全的长随机密码（openssl rand -hex 24）
# - JWT_SECRET：至少 32 字符随机串（openssl rand -base64 48）
# - CORS_ORIGINS：Web 前端的准确来源，例如 https://todo.example.com
```

`JWT_SECRET` 缺失或少于 32 字符时服务端会拒绝启动。不要提交 `.env`。

## 2. 启动

```bash
cd docker
docker compose --env-file .env up -d --build
docker compose ps
docker compose logs -f server
```

- 构建上下文是仓库根目录（`context: ..`），因为服务端是独立 Go module；
  `Dockerfile.server.dockerignore` 会把上下文裁剪为 `server/`，避免把 `.env` 或前端依赖送进构建器。
- PostgreSQL 不映射宿主机端口，只加入内部 `backend` 网络。
- 服务端首次启动会自动执行 `server/migrations/*.sql`，并写入 `schema_migrations`。
- 默认 `ALLOW_REGISTRATION=false`；创建首个账号时在 `.env` 临时设为 `true`，建号后改回并重启。
- API 默认只绑定 `127.0.0.1:8080`，外部必须走 Caddy；如自行在宿主机终止 TLS，再设 `SERVER_BIND=0.0.0.0`。
- 健康检查：`GET /api/health` 应返回 `{"status":"ok","version":"..."}`。

## 3. 反向代理与 HTTPS

生产环境必须由反向代理终止 TLS，只暴露 80/443。

### 内置 Caddy（推荐）

仓库提供 `docker/Caddyfile` 与 compose `tls` profile，Caddy 自动申请/续期证书：

```bash
cp .env.example .env
# 设置 DOMAIN / POSTGRES_PASSWORD / JWT_SECRET；首次建号临时 ALLOW_REGISTRATION=true
docker compose --profile tls up -d
```

compose 默认只把 API 绑定到 `127.0.0.1`，外部流量必须经过 Caddy；不要同时把 8080 暴露到公网。

### 手工 Caddy

```caddyfile
todo.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

### Nginx

```nginx
server {
    listen 443 ssl http2;
    server_name todo.example.com;

    ssl_certificate     /etc/letsencrypt/live/todo.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/todo.example.com/privkey.pem;

    client_max_body_size 4m;

    location / {
        proxy_pass         http://127.0.0.1:8080;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
    }
}
```

- 服务端只信任 `TRUSTED_PROXIES` 中列出的代理来源。代理在宿主机上时保持
  `TRUSTED_PROXIES=127.0.0.1,::1`；代理在 Compose 网络内时填写代理容器 IP/网段。
- 登录限流按客户端 IP 统计，代理未正确配置时所有请求会共享代理 IP。
- 建议限制 `/api/auth/login` 的额外网关限流，但应用内已有每 IP 每分钟 10 次。

## 4. 备份与恢复

```bash
# 逻辑备份（推荐每日 cron）
docker compose exec -T postgres \
  pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc > "backup-$(date +%F).dump"

# 恢复到一个空的数据库
docker compose stop server
docker compose exec -T postgres \
  pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists < backup.dump
docker compose start server
```

命名卷 `postgres_data` 保存数据库文件；卷快照适合整机备份。备份文件应异地保存并定期演练恢复。

## 5. 升级与回滚

```bash
cd docker
# 1) 先备份
docker compose exec -T postgres pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc > pre-upgrade.dump
# 2) 拉取新代码后重建
docker compose build --pull
docker compose up -d
docker compose logs --tail=100 server
```

迁移只增不改，并在启动时自动执行；已应用的版本记录在 `schema_migrations`。回滚应用镜像不会撤销
数据库迁移，因此升级前必须备份。若迁移失败，服务端会退出而不是带病启动。

## 6. 安全清单

- [x] 容器以非 root（`nonroot`）运行，根文件系统只读，`no-new-privileges`
- [x] PostgreSQL 不对公网暴露
- [x] 密码 Argon2id，JWT HS256，密钥来自环境变量
- [x] `.env` 不入库，`.env.example` 仅占位符
- [x] 健康检查使用服务端二进制（distroless 无 shell/curl）
- [ ] 生产反向代理 HTTPS（按上文配置）
- [ ] 定期备份与恢复演练（按上文配置）