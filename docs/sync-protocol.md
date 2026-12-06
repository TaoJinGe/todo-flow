# Todo Flow 同步协议（v1）

> 本文件是客户端与服务端共同遵守的协议事实来源。任何字段变更都必须同步更新两端与 `docs/flow-tree/sync.md`。

## 1. 原则

- 本地优先：桌面端 SQLite 是事实源，断网可完整使用；同步是可选增强。
- 增量：客户端推送本地变更（outbox），按服务端序号游标拉取增量。
- 幂等：每条 mutation 携带客户端生成的 `mutationId`，服务端重复收到同一 ID 不得重复应用。
- 删除不复活：删除写入墓碑（`deletedAt` 非空）；墓碑时间戳不早于更新时不会被普通更新覆盖。
- 冲突可见：服务端保留较新版本，并在推送响应中返回冲突实体与服务端当前负载，客户端采纳服务端版本。

## 2. 实体与负载

同步实体统一以 JSON 负载存储，实体类型与本地表一致：

| entity | 说明 | 关键字段 |
| --- | --- | --- |
| `list` | 清单 / 文件夹 | id, kind, name, folderId, sortOrder, viewMode, deletedAt, updatedAt |
| `task` | 任务 | id, listId, parentId, title, status, priority, dueDate, dueTime, repeatRule, sortOrder, tagIds, deletedAt, updatedAt |
| `tag` | 标签 | id, name, color, deletedAt, updatedAt |
| `reminder` | 提醒 | id, taskId, remindAt, offsetMinutes, deletedAt, updatedAt |
| `attachment` | 附件元数据 | id, taskId, name, size, deletedAt, updatedAt |
| `habit` | 习惯 | id, name, frequency, goal, deletedAt, updatedAt |
| `habit_log` | 打卡 | id, habitId, date, count, deletedAt, updatedAt |
| `focus_session` | 专注记录 | id, taskId, mode, actualSeconds, startedAt, deletedAt, updatedAt |
| `setting` | 跨设备偏好 | 键作为 entityId，负载为 `{"key":...,"value":...}` |
| `device` | 设备（服务端维护） | 不参与客户端推送 |

`updatedAt` 使用 UTC RFC3339。`deletedAt` 非空表示墓碑；`payload.hard == true` 表示永久删除。

## 3. 认证

- `POST /api/auth/register` `{email, password, deviceName, platform}` → `{accessToken, user:{id,email}, deviceId}`
- `POST /api/auth/login` `{email, password, deviceName, platform}` → `{accessToken, refreshToken, user, deviceId}`
- `POST /api/auth/refresh` `{refreshToken}` → `{accessToken, refreshToken}`
- `GET /api/devices` → 当前用户设备列表
- `DELETE /api/devices/{id}` → 吊销设备（吊销后该设备 token 失效）
- 除注册/登录/刷新/健康检查外，所有接口要求 `Authorization: Bearer <accessToken>`，且服务端校验 token 中 `deviceId` 未被吊销。

密码使用 Argon2id（或 bcrypt cost≥12）哈希；token 使用 HS256，密钥来自环境变量，禁止硬编码。

## 4. 推送

`POST /api/sync/push`

```json
{
  "deviceId": "uuid",
  "mutations": [
    {
      "mutationId": "uuid",
      "entity": "task",
      "entityId": "uuid",
      "op": "upsert",
      "payload": { "...": "实体完整快照" },
      "updatedAt": "2026-12-01T10:00:00Z"
    }
  ]
}
```

响应：

```json
{
  "results": [
    {"mutationId": "uuid", "status": "applied", "seq": 42},
    {"mutationId": "uuid", "status": "conflict", "serverPayload": { "..." : "..." }, "seq": 43}
  ],
  "cursor": 43
}
```

规则：

1. `mutationId` 已处理过（记录在 `sync_mutations`）→ 返回 `duplicate`，不重复应用。
2. 实体不存在 → 插入，`seq = nextval`。
3. 已存在且 `incoming.updatedAt > existing.updated_at` → 覆盖，`seq = nextval`。
4. 已存在且 `incoming.updatedAt == existing.updated_at` 且 incoming 是墓碑而 existing 不是 → 覆盖（删除优先）。
5. 其余情况 → `conflict`，保留服务端版本并回传。
6. 单次最多 500 条 mutation，超出返回 413。

## 5. 拉取

`GET /api/sync/pull?since=<seq>&limit=500`

```json
{
  "changes": [
    {"seq": 44, "entity": "task", "entityId": "uuid", "op": "upsert", "payload": {"...": "..."}}
  ],
  "cursor": 44,
  "hasMore": false
}
```

- `since` 为上次拉取的游标（默认 0，表示全量初始化）。
- 只返回当前用户的数据。
- 变更按 seq 升序；客户端应用后保存 `cursor`。
- 客户端应用远端变更时不得回写 outbox。

## 6. 客户端行为

- 登录成功后立即执行一次 push 再 pull。
- 自动同步间隔由设置 `sync.intervalSeconds` 控制（默认 120 秒），失败指数退避（10s → 300s 上限）。
- 推送失败保留 outbox 并重试；成功按 mutation 逐条标记已同步。
- 拉取到 `hard=true` 的墓碑时本地硬删除；普通墓碑软删除。
- 冲突采纳服务端版本后更新本地并提示用户。

## 7. 安全与运维

- 所有查询必须带 `user_id` 过滤。
- 请求体限制 4MB；登录接口限流（每 IP 每分钟 10 次）。
- 日志不得输出密码、token、任务内容。
- 健康检查 `GET /api/health` 返回 `{"status":"ok","version":"x"}`。