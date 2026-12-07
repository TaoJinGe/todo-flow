# TREE_MAP · frontend/src/platform/web

> 覆盖 Web 客户端平台层：IndexedDB 仓储、查询、同步、重复规则、统计与适配器。修改影响浏览器端离线与同步行为。

frontend/src/platform/web/adapter.ts —— Web 平台适配器：组合任务/清单/标签/设置/习惯/专注/统计/同步等服务（影响 Web 客户端行为）
frontend/src/platform/web/api.ts —— 同步服务端 HTTP 客户端：健康检查、登录、注册、登出、push、pull、设备（影响 Web 客户端行为）
frontend/src/platform/web/apply.ts —— 远端变更应用到 IndexedDB 的入口（影响 Web 客户端行为）
frontend/src/platform/web/catalog.ts —— Web 端清单/标签/设置等目录数据维护与默认值（影响 Web 客户端行为）
frontend/src/platform/web/desktop.ts —— Web 桌面能力替代：打开外链、浏览器通知、不支持能力显式报错（影响 Web 客户端行为）
frontend/src/platform/web/events.ts —— Web 端轻量事件总线，供同步状态与界面刷新使用（影响 Web 客户端行为）
frontend/src/platform/web/focus.ts —— Web 专注会话仓储与统计查询（IndexedDB）（影响 Web 客户端行为）
frontend/src/platform/web/habits.ts —— Web 习惯与打卡仓储、连续天数与完成率计算（影响 Web 客户端行为）
frontend/src/platform/web/idb.ts —— IndexedDB 打开、升级与通用读写封装（影响 Web 客户端行为）
frontend/src/platform/web/ids.ts —— Web 端 UUID 生成工具（影响 Web 客户端行为）
frontend/src/platform/web/index.ts —— Web 适配器工厂入口（影响 Web 客户端行为）
frontend/src/platform/web/merge.test.ts —— 同步合并规则单元测试（影响 Web 客户端行为）
frontend/src/platform/web/merge.ts —— 同步合并规则：本地优先、远端较新、墓碑与硬删除（影响 Web 客户端行为）
frontend/src/platform/web/outbox.ts —— Web 变更队列：写入、分批读取与清理（影响 Web 客户端行为）
frontend/src/platform/web/query.test.ts —— 任务查询语义单元测试（影响 Web 客户端行为）
frontend/src/platform/web/query.ts —— Web 任务查询：视图过滤、关键词、标签、优先级、日期、排序与分组（影响 Web 客户端行为）
frontend/src/platform/web/repeat.test.ts —— 重复规则单元测试（含短月夹紧与 until）（影响 Web 客户端行为）
frontend/src/platform/web/repeat.ts —— Web 重复任务规则计算（与 Go repeat 对齐）（影响 Web 客户端行为）
frontend/src/platform/web/repo.ts —— IndexedDB 仓储基座：实体读写、事务与软删除（影响 Web 客户端行为）
frontend/src/platform/web/runtime.ts —— Web 运行环境标识与版本信息（影响 Web 客户端行为）
frontend/src/platform/web/schema.ts —— 加载构建期生成的设置 schema 镜像（影响 Web 客户端行为）
frontend/src/platform/web/session.ts —— Web 登录态保存、刷新与清除（IndexedDB meta）（影响 Web 客户端行为）
frontend/src/platform/web/settings-schema.json —— 由 Go 设置 schema 生成的 Web 设置镜像（自动生成，禁止手改）（影响 Web 客户端行为）
frontend/src/platform/web/stats.test.ts —— 统计口径单元测试（影响 Web 客户端行为）
frontend/src/platform/web/stats.ts —— Web 统计：完成数、专注分钟、习惯完成率与趋势（影响 Web 客户端行为）
frontend/src/platform/web/sync.ts —— Web 同步引擎：游标、自动同步、退避与冲突提示（影响 Web 客户端行为）
frontend/src/platform/web/sync_transfer.ts —— Web push/pull 传输与批量游标处理（影响 Web 客户端行为）
frontend/src/platform/web/task_common.ts —— 任务字段校验、默认值与序列化公共逻辑（影响 Web 客户端行为）
frontend/src/platform/web/task_ops.ts —— 任务批量操作、移动清单与复制（影响 Web 客户端行为）
frontend/src/platform/web/task_read.ts —— 任务读取、详情聚合与计数（影响 Web 客户端行为）
frontend/src/platform/web/task_reminder.ts —— 任务提醒增删与相对时间计算（影响 Web 客户端行为）
frontend/src/platform/web/task_write.ts —— 任务创建、更新、完成与重复实例生成（影响 Web 客户端行为）
frontend/src/platform/web/tasks.ts —— 任务服务聚合，向适配器暴露统一接口（影响 Web 客户端行为）
frontend/src/platform/web/sections.ts —— Web 端任务分组 IndexedDB 读写与 outbox 入队
