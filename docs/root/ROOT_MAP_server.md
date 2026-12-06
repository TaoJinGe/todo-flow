# ROOT_MAP · server/

> 覆盖 `server/`：独立 Go module 的同步服务端（Gin + PostgreSQL）。每条：路径 —— 职责（影响范围）。
> 二级明细见 `docs/tree/server*.md`。协议语义以 `docs/sync-protocol.md` 为准，部署以 `docs/server-deployment.md` 为准。

## 一、模块根

server/ —— 独立 Go module，与桌面端仅通过 HTTP 交互（影响服务端构建与部署）
server/go.mod —— 服务端 module 与依赖（Gin、pgx、JWT 等）（影响构建）
server/go.sum —— 服务端依赖校验和（影响依赖可复现）

## 二、命令与入口

server/cmd/ —— 服务端可执行命令目录（影响启动入口）
server/cmd/server/ —— 服务端二进制入口与健康检查子命令（影响启动与容器检查）
server/cmd/server/main.go —— 服务端入口：加载配置、连接 PostgreSQL、执行迁移、装配路由并优雅退出（影响启动链路）
server/cmd/server/healthcheck.go —— 容器健康检查子命令，以 HTTP 探测 /api/health（影响 Docker 健康检查）
server/internal/ —— 服务端内部包，禁止被外部 module 导入（影响封装边界）
server/internal/buildinfo/ —— 构建版本信息注入与读取（影响版本展示与健康检查）
server/internal/config/ —— 环境变量配置加载与校验（影响部署参数）
server/internal/db/ —— PostgreSQL 连接池与内嵌迁移执行（影响数据库启动）
server/internal/httpapi/ —— Gin 路由、处理器、中间件与参数校验（影响全部 API）
server/internal/model/ —— 服务端领域模型、同步负载结构与校验（影响协议字段）
server/internal/security/ —— JWT、Argon2 密码与 IP 限流（影响认证安全）
server/internal/service/ —— 认证、设备与同步业务服务（影响业务规则）
server/internal/store/ —— 仓储接口与内存/PostgreSQL 实现（影响数据持久化）
server/internal/store/memory/ —— 内存仓储，供处理器测试使用（影响测试）
server/internal/store/postgres/ —— PostgreSQL 仓储实现（影响生产数据）
server/internal/synclogic/ —— 推送冲突决策逻辑（影响 LWW 与墓碑规则）
server/migrations/ —— 内嵌 SQL 迁移与 embed 入口（影响数据库结构）

## 三、高影响文件

server/internal/httpapi/router.go —— API 路由与中间件唯一装配点：/api/health、auth、me、devices、sync（改动影响全部接口）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_PUSH_001、SYNC_PULL_001、DEVICE_REVOKE_001）
server/internal/httpapi/auth_handler.go —— 注册/登录/刷新/登出处理器（影响认证链路）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_LOGOUT_001）
server/internal/httpapi/sync_handler.go —— push/pull 处理器与 mutation 构建（影响同步链路）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/httpapi/middleware_auth.go —— Bearer 校验与吊销设备拦截（影响全部受保护接口）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001、DEVICE_REVOKE_001）
server/internal/httpapi/middleware_limits.go —— 请求体上限与登录限流（影响抗滥用）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/httpapi/respond.go —— 统一错误响应与 JSON 解码（影响接口错误契约）
server/internal/service/auth.go —— 注册/登录/刷新/登出业务规则与密码校验（影响账号安全）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_LOGOUT_001）
server/internal/service/sync.go —— 推送/拉取业务编排（影响同步结果）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/store/postgres/sync.go —— 事务内应用 mutation、写实体与分页拉取（影响数据一致性）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/store/postgres/store.go —— PostgreSQL 仓储装配（影响生产实现选择）
server/internal/synclogic/decide.go —— LWW/墓碑/冲突判定纯逻辑（影响同步正确性，改动需同步测试）（关联 FLOW_ID：SYNC_PUSH_001）
server/internal/security/jwt.go —— HS256 令牌签发与校验（影响登录态）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/security/password.go —— Argon2id 密码哈希与校验（影响账号安全）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001）
server/internal/security/ratelimit.go —— 基于 IP 的时间窗限流（影响登录保护）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/config/config.go —— DATABASE_URL/JWT_SECRET 等配置加载与失败快速退出（影响部署）
server/migrations/0001_init.sql —— 初始 schema：users/devices/entities/sync_mutations（影响数据库结构）