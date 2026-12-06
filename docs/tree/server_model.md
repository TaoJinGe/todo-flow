# TREE_MAP · server/internal/model

> 覆盖服务端领域模型与同步负载解析。修改影响协议字段与冲突判定。

server/internal/model/model.go —— User/Device/Mutation/PushResult/Change 等结构体与可推送实体校验（影响协议契约）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001）
server/internal/model/payload.go —— 负载元信息解析（deletedAt/hard 等墓碑标记）（影响删除语义）（关联 FLOW_ID：SYNC_PULL_001）
server/internal/model/payload_test.go —— 负载元信息解析测试（影响回归保护）