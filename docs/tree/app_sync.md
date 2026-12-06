# TREE_MAP · app/sync

> 覆盖 `app/sync/`：桌面端增量同步。修改影响多端数据一致性与冲突处理。

app/sync/protocol.go —— 同步协议数据结构：Mutation/PushResult/Change 与错误类型（影响两端字段契约）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
app/sync/client.go —— 同步 HTTP 客户端：登录/注册/推送/拉取/设备撤销（影响请求与错误处理）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_DEVICES_001）
app/sync/engine.go —— 同步引擎：登录/退出编排、游标与凭据保存（影响同步正确性）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001、SYNC_NOW_001）
app/sync/engine_transfer.go —— 推送/拉取的实体转换与远端应用（影响同步一致性）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
app/sync/auto.go —— 自动同步定时器与失败退避调度（影响后台同步频率）（关联 FLOW_ID：SYNC_AUTOSYNC_001）
app/sync/client_test.go —— 同步 HTTP 客户端测试：设备列表包装、登出与推拉契约（影响协议兼容回归）
