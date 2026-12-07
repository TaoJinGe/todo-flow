# Todo Flow 同步服务端：运行与部署

本文档描述 `server/` 独立 Go module（`github.com/TaoJinGe/todo-flow/server`）的配置、接口、数据库、
Docker 部署与验证状态。同步字段语义以 [`docs/sync-protocol.md`](sync-protocol.md) 为准。

## 1. 验证状态（务必先读）

| 项目 | 状态 |
| --- | --- |
| `go build ./...` / `go vet ./...` / `go test ./...` / `gofmt -l .` | 已在本机真实执行并通过 |
| 缺少 `DATABASE_URL` 时启动失败 | 已真实执行并确认退出码非 0 |
| 真实 PostgreSQL 上的迁移与 SQL 运行 | 已验证：本机 PostgreSQL 16.14 临时集群，集成测试通过 |
| 服务端 HTTP 冒烟（真实 PostgreSQL） | 已验证：注册/登录/刷新/登出、push 幂等、pull 分页、跨用户隔离 |
| `docker build` / `docker compose up` | **未验证**：本机无 Docker，仅做静态检查与文档 |
| 双设备真实同步联调 | **未验证**：依赖桌面端与真实数据库联调；服务端接口已单独验证 |

因此，PostgreSQL 专有行为（`citext`、`jsonb`、`bigserial`、事务/咨询锁、迁移执行）已在真实
PostgreSQL 16.14 上通过集成测试；Docker 相关文件仍未经容器启动验证，桌面端/Web 端联调也未进行。首次部署
请先在测试环境执行迁移、注册/登录、push/pull 与备份恢复演练。

## 2. 环境变量

| 变量 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- |
| `DATABASE_URL` | 是 | — | PostgreSQL 连接串，例如 `postgres://user:pass@host:5432/db?sslmode=disable` |
| `JWT_SECRET` | 是 | — | HS256 签名密钥，**至少 32 字符**；缺失或过短直接启动失败 |
| `PORT` | 否 | `8080` | HTTP 监听端口（1–65535） |
| `LOG_LEVEL` | 否 | `info` | `debug` / `info` / `warn` / `error` |
| `ALLOW_REGISTRATION` | 否 | `true` | `false` 时注册接口返回 403 |
| `CORS_ORIGINS` | 否 | 空 | 逗号分隔的精确来源白名单（含 scheme，禁止 `*`） |
| `TZ` | 否 | `UTC` | IANA 时区，用于日志/展示；数据库统一存 timestamptz |
| `TRUSTED_PROXIES` | 否 | `127.0.0.1,::1` | 信任的代理 IP/CIDR，用于 `ClientIP` 与登录限流 |

配置在启动时一次性校验；错误信息只指出变量名与规则，不会回显密钥。`JWT_SECRET` 不允许硬编码回退值。

## 3. 本地运行

```bash
cd server
export DATABASE_URL='postgres://todo_flow:secret@localhost:5432/todo_flow?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
go run ./cmd/server
```

启动流程：读取配置 → 连接并 ping PostgreSQL → 执行内嵌迁移 → 构建仓储/服务/路由 → 监听 HTTP。
收到 `SIGINT`/`SIGTERM` 后停止接收新连接，并在 15 秒内完成优雅退出。

Windows PowerShell：

```powershell
$env:DATABASE_URL = "postgres://todo_flow:secret@localhost:5432/todo_flow?sslmode=disable"
$env:JWT_SECRET = "replace-with-at-least-32-random-characters"
go run ./cmd/server
```

## 4. 数据库与迁移

- 连接池：pgx/v5 `pgxpool`，最多 10 连接、最少 1、连接寿命 1 小时、连接超时 10 秒。
- 迁移文件：`server/migrations/*.sql`，通过 `go:embed` 编译进二进制，启动时按文件名前缀排序执行。
- 已执行版本记录在 `schema_migrations (version bigint primary key, applied_at timestamptz)`。
- 每个迁移在独立事务中执行；迁移 SQL 与版本记录原子提交。重复启动不会重复执行。
- 迁移 0001 会执行 `CREATE EXTENSION IF NOT EXISTS citext`。托管数据库若不允许普通用户建扩展，
  需由 DBA 预先创建 `citext`，否则启动迁移失败并退出。

表结构：

| 表 | 关键列 |
| --- | --- |
| `users` | `id uuid pk`、`email citext unique`、`password_hash`、`created_at` |
| `devices` | `id uuid pk`、`user_id`、`name`、`platform`、`created_at`、`last_seen_at`、`revoked` |
| `entities` | `(user_id, entity, entity_id)` 复合主键、`payload jsonb`、`updated_at`、`deleted`、`seq bigserial`；索引 `(user_id, seq)` |
| `sync_mutations` | `(user_id, mutation_id)` 复合主键、`seq bigint`、`created_at`，用于幂等 |

所有业务查询都带 `user_id` 条件。push 在单个事务内完成：用户级 `pg_advisory_xact_lock` 串行化同一
用户的 push，随后执行幂等检查、实体 upsert 与 mutation 记录写入。

## 5. Docker 部署

文件位于 [`docker/`](../docker/README.md)：

```bash
cd docker
cp .env.example .env    # 填写 POSTGRES_PASSWORD、JWT_SECRET 等
docker compose --env-file .env up -d --build
```

- `Dockerfile.server`：`golang:1.26-alpine` 多阶段构建 → `gcr.io/distroless/static-debian12:nonroot`，
  非 root、无 shell，健康检查由二进制 `-healthcheck` 参数完成。
- Compose 只发布服务端端口（默认 8080）；PostgreSQL 仅在内部网络，数据保存在命名卷 `postgres_data`。
- 服务端 `depends_on.postgres.condition: service_healthy`，数据库健康后才启动迁移。
- `POSTGRES_PASSWORD` 必须是 URL 安全字符（建议 `openssl rand -hex 24`），因为 Compose 用它拼接
  `DATABASE_URL`；含 `@ : /` 等字符会导致连接串解析失败。
- 构建上下文是仓库根目录；若构建传输过慢，可在根目录增加 `.dockerignore` 排除 `frontend/node_modules`
  等目录（本模块按文件边界未修改仓库根目录）。
- 反向代理、HTTPS、备份、升级与安全清单见 [`docker/README.md`](../docker/README.md)。

### 反向代理与 HTTPS

生产环境只暴露 443，由 Caddy/Nginx 终止 TLS 并转发到 `127.0.0.1:8080`。必须转发
`X-Forwarded-For`，并把代理地址加入 `TRUSTED_PROXIES`，否则登录限流会把所有客户端视为同一个 IP。
建议代理层限制请求体为 4 MiB，与应用内限制一致。

仓库自带 Caddy 示例（`docker/Caddyfile` + compose `tls` profile）：

```bash
cp docker/.env.example docker/.env
# 编辑 DOMAIN、POSTGRES_PASSWORD、JWT_SECRET；首次建号时临时 ALLOW_REGISTRATION=true
docker compose --profile tls up -d
```

Caddy 会自动申请/续期证书并转发到内部 `server:8080`；compose 默认把 API 端口绑定到
`127.0.0.1`，外部只能通过 Caddy 访问。若在宿主机已有 Nginx，可设 `SERVER_BIND=0.0.0.0`
后仅开放 443，由宿主机代理终止 TLS。生产模板默认关闭注册（`ALLOW_REGISTRATION=false`），
创建首个账号时临时开启，完成后改回 false 并重启 server。

### 备份与恢复

```bash
docker compose exec -T postgres pg_dump -U todo_flow -d todo_flow -Fc > backup.dump
docker compose exec -T postgres pg_restore -U todo_flow -d todo_flow --clean --if-exists < backup.dump
```

升级前必须备份；迁移只增不改，回滚镜像不会回滚数据库。

## 6. HTTP 接口

所有响应均为 JSON（204 除外）。错误格式：

```json
{"error":{"code":"invalid_credentials","message":"email or password is incorrect"}}
```

| 方法 | 路径 | 认证 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/health` | 否 | `{"status":"ok","version":"..."}` |
| POST | `/api/auth/register` | 否 | `{email,password,deviceName,platform}` → `{accessToken,user,deviceId}`；每 IP 5 次/分钟 |
| POST | `/api/auth/login` | 否 | 同上入参 → `{accessToken,refreshToken,user,deviceId}`；每 IP 10 次/分钟 |
| POST | `/api/auth/refresh` | 否 | `{refreshToken}` → 新 `{accessToken,refreshToken}`；每 IP 30 次/分钟；旧 refresh 立即失效 |
| POST | `/api/auth/logout` | 是 | 吊销当前设备，返回 204 |
| GET | `/api/me` | 是 | `{id,email,createdAt}` |
| GET | `/api/devices` | 是 | `{devices:[{id,name,platform,createdAt,lastSeenAt,revoked}]}`，不含 token |
| DELETE | `/api/devices/{id}` | 是 | 只能吊销自己的设备；不存在/越权均返回 404 |
| POST | `/api/sync/push` | 是 | 最多 500 条 mutation；超限 413 |
| GET | `/api/sync/pull?since=&limit=` | 是 | `limit` 默认 500、最大 1000（超出截断） |

认证使用 `Authorization: Bearer <accessToken>`。每次受保护请求都会重新加载设备与用户：设备被吊销、
用户不存在、token 类型错误或过期都会返回 401。

请求体上限 4 MiB，由中间件统一执行。push 的 `deviceId` 若提供，必须与 access token 中的设备一致，
否则返回 403。注册响应按协议只返回 access token，不返回 refresh token。

## 7. 同步语义与实现选择

严格实现 `docs/sync-protocol.md` 的合并规则：

1. `mutationId` 已记录 → `duplicate`（返回原 seq，不再应用）。
2. 实体不存在 → `applied`。
3. `incoming.updatedAt > existing.updated_at` → `applied`。
4. 时间相等且 incoming 是墓碑、existing 不是 → `applied`（删除优先）。
5. 其余 → `conflict`，返回 `serverPayload` 与服务端 seq。
6. pull 按 `seq` 升序，`hasMore` 通过多取一条判断。

需要说明的实现选择（协议未细化，客户端对接时请注意）：

- **push 的 `cursor`**：取本次响应中所有 result 的最大 `seq`（含 duplicate/conflict 的原 seq），
  与协议示例一致。客户端应以 pull 返回的 cursor 作为持久游标；不要用 push cursor 跳过未拉取的变更。
- **duplicate**：返回原 mutation 的 seq；不包含 `serverPayload`。
- **conflict 不写 `sync_mutations`**：同一 mutation 重试会再次返回 conflict 及最新服务端 payload，
  而不是 duplicate；这样冲突可以持续可见，不会被幂等记录吞掉。
- **pull 的 `op`**：当前实体表保存的是最新快照，pull 统一返回 `op: "upsert"`；墓碑通过
  `payload.deletedAt` / `payload.hard` 表达，客户端据此软删/硬删。
- **refresh token 轮换**：每次刷新都会原子递增设备的 `token_version`；旧 refresh token 因版本不匹配立即失效（服务端单测覆盖重放拒绝）。吊销设备同样立即使其失效。
- **幂等记录保留 90 天**：服务端启动时及每 24 小时清理 `sync_mutations` 中超过 90 天的记录，避免幂等表无界增长；`entities` 快照与墓碑仍保留。
- **单用户实体配额**：同步快照与墓碑合计上限 100,000；超限的 push 返回 413 `quota_exceeded`，不会部分写入。
- **登录防爆破**：同一邮箱连续 5 次密码错误后锁定 15 分钟，返回 429 `account_locked`；成功登录后清除失败计数（PostgreSQL `login_failures` 表，迁移 `0003_login_failures.sql`）。
- **注册不签发 refresh token**：遵循协议第 3 节的注册响应字段；需要长期会话时客户端应登录。
- **`updatedAt` 精确到微秒**：服务端统一转 UTC 并截断到微秒，与 PostgreSQL `timestamptz` 精度一致。
- **删除 op**：接受 `op` 为 `upsert` 或 `delete`，墓碑判定始终来自 `payload.deletedAt`；`op=delete`
  必须携带非空 `payload.deletedAt`，否则返回 400，服务端不会改写 payload。

## 8. 安全实现

- 密码：Argon2id，64 MiB 内存、3 次迭代、4 并行、16 字节随机 salt、32 字节输出，PHC 字符串存储。
- JWT：HS256，access 15 分钟、refresh 30 天；claims 含 `sub`（用户）、`did`（设备）、`typ`、`ver`（设备令牌版本）、`exp`、`iat`。
  解析时强制校验算法、类型与有效期。
- 登录限流：进程内滑动窗口，每 IP 每分钟 10 次，超出返回 429 + `Retry-After`。
  多副本部署需要改用共享存储。
- CORS：只回显白名单来源；未命中不返回 CORS 头。
- 日志：只记录方法、路径、状态码、耗时、客户端 IP；不记录请求体、密码、token、任务内容。
- 内部错误统一返回 `internal_error`，详细错误只写服务端日志。
- `http.Server` 设置 ReadHeader/Read/Write/Idle 超时；信号触发 15 秒优雅退出。

## 9. 测试

已在 `server/` 下真实执行：

```bash
go build ./...
go vet ./...
go test ./...
gofmt -l .
```

覆盖范围：

- `internal/security`：Argon2id 哈希/校验/随机 salt/畸形哈希；JWT 签发/解析/过期/类型错误/错误密钥；
  限流器窗口与按 key 隔离。
- `internal/synclogic`：applied/conflict/duplicate、时间相等墓碑优先、双方墓碑冲突。
- `internal/model`：payload 墓碑/hard 解析及非法 JSON。
- `internal/config`：必填项、默认值、端口/日志级别/注册开关/CORS/时区校验。
- `internal/db`：内嵌迁移可加载、表与主键存在。
- `internal/httpapi`：未认证 401、注册/登录/刷新/登出、设备越权 404 与吊销后立即 401、
  push 幂等/冲突/墓碑、500 条上限 413、跨用户 pull 隔离、游标分页、登录限流 429、请求体 4 MiB 限制、
  CORS 白名单、pull 参数校验、内部错误响应不泄露数据库细节。
- `internal/store/postgres`（需真实数据库）：迁移执行与重复执行、`citext` 大小写不敏感邮箱、UUID/JSONB/
  `bigserial` 读写、咨询锁事务、push 幂等/冲突/墓碑、pull 分页、跨用户隔离、设备吊销。

真实 PostgreSQL 集成测试默认跳过；使用一次性数据库执行：

```bash
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/todo_flow_test?sslmode=disable' \
  go test ./internal/store/postgres -run TestPostgresIntegration -v
```

该测试会执行迁移并创建临时用户（测试结束自动删除）。请勿指向生产库。

未覆盖：Docker 构建/启动、桌面端与 Web 端联调。这些项目需要在具备 Docker 的环境按第 1 节说明补验。
