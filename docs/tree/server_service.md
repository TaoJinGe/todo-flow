# TREE_MAP · server/internal/service

> 覆盖服务端业务服务。修改影响注册登录、设备吊销与同步编排。

server/internal/service/auth.go —— 注册/登录/刷新/登出业务规则、邮箱归一化与用户枚举防护（影响账号链路）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_LOGOUT_001）
server/internal/service/device.go —— 设备列举与吊销业务（影响设备管理）（关联 FLOW_ID：SYNC_DEVICES_001、DEVICE_REVOKE_001）
server/internal/service/sync.go —— 推送/拉取业务编排与仓储调用（影响同步结果）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/service/errors.go —— 服务层错误定义与映射（影响接口错误码）