# TREE_MAP · server/internal/httpapi

> 覆盖 HTTP 层：路由、处理器、中间件、校验与响应。修改影响全部 API 契约与安全边界。

server/internal/httpapi/router.go —— 路由唯一装配点：健康检查、auth、me、devices、sync 与 404 兜底（影响全部接口）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_PUSH_001、SYNC_PULL_001、DEVICE_REVOKE_001）
server/internal/httpapi/auth_handler.go —— 注册/登录/刷新/登出处理器与错误映射（影响认证链路）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_LOGOUT_001）
server/internal/httpapi/account_handler.go —— 当前用户信息接口 /api/me（影响账号信息展示）
server/internal/httpapi/device_handler.go —— 设备列表与吊销接口（影响设备管理）（关联 FLOW_ID：SYNC_DEVICES_001、DEVICE_REVOKE_001）
server/internal/httpapi/health_handler.go —— /api/health 响应状态与版本（影响健康检查）
server/internal/httpapi/sync_handler.go —— push/pull 处理器：mutation 解析、参数分页与响应组装（影响同步链路）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/httpapi/pull_params.go —— 拉取参数 since/limit 解析与边界校验（影响分页）（关联 FLOW_ID：SYNC_PULL_001）
server/internal/httpapi/context.go —— 从 Gin 上下文读写用户与设备身份（影响鉴权信息传递）
server/internal/httpapi/middleware_auth.go —— Bearer 令牌校验与吊销设备拦截（影响受保护接口）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001、DEVICE_REVOKE_001）
server/internal/httpapi/middleware_cors.go —— CORS 来源白名单与预检处理（影响浏览器访问）
server/internal/httpapi/middleware_limits.go —— 请求体大小限制与登录 IP 限流（影响抗滥用）（关联 FLOW_ID：SYNC_LOGIN_001）
server/internal/httpapi/middleware_log.go —— 请求日志中间件，避免输出敏感字段（影响审计与排障）
server/internal/httpapi/respond.go —— 统一错误响应、JSON 解码与解码错误处理（影响错误契约）
server/internal/httpapi/validate.go —— 邮箱、注册/登录与设备信息校验（影响入参合法性）
server/internal/httpapi/auth_api_test.go —— 认证与设备接口集成测试（影响回归保护）
server/internal/httpapi/misc_api_test.go —— CORS、限流、请求体上限与错误泄露测试（影响回归保护）
server/internal/httpapi/pagination_api_test.go —— 拉取分页与用户隔离测试（影响回归保护）
server/internal/httpapi/pull_params_test.go —— 拉取参数解析测试（影响回归保护）
server/internal/httpapi/sync_api_test.go —— 推送幂等/冲突/墓碑与上限测试（影响回归保护）
server/internal/httpapi/testutil_test.go —— 处理器测试脚手架：测试 API、密码哈希与请求助手（影响测试）