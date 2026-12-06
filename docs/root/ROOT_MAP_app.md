# ROOT_MAP · 根目录 Go 入口与 app/

> 覆盖根目录 Go 入口文件与 `app/` 全部包。每条格式：路径 —— 职责（修改影响范围）。
> 二级明细见 `docs/tree/_root.md` 与 `docs/tree/app_*.md`。
> 忽略项（全项目统一，只在此说明一次）：`.git/`、`node_modules/`、`frontend/dist/`、`frontend/bindings/`（Wails 自动生成，禁止手改）、`bin/`、`dist/`。`docs/flow-root/`、`docs/flow-tree/` 由功能链路索引维护，不属本索引。
> 架构提示：真实桌面入口是根目录 `main.go`（package main），`app/` 下不存在 `main.go`，以源码为准。

## 一、根目录 Go 入口

main.go —— 桌面端唯一入口：打开 SQLite、装配 11 个 Wails 服务、托盘与提醒调度（改动影响启动链路与全部绑定服务）
cli.go —— 无界面维护命令（--version/--status/--set-setting/--print-settings/--integrity/--counts）（影响运维与自动化验证）
app_options.go —— Wails 应用选项装配，含单实例开关与关闭行为（影响进程与窗口生命周期）
go.mod —— 桌面端 Go module 与依赖版本（影响构建与 Wails/SQLite 版本）
go.sum —— 桌面端依赖校验和（构建完整性）
shortcuts_guard.go —— 启动时校验全局快捷键，全部失败则回退默认组合（影响快捷键可用性，关联 FLOW_ID：SHORTCUT_REGISTER_001）

## 二、app/ 包总览

app/ —— 桌面端全部业务与平台代码，按包单一职责拆分（改动影响桌面客户端整体）
app/backup/ —— 备份、恢复与 JSON/CSV/ICS 导入导出（影响用户数据迁移与安全）
app/core/ —— 跨模块共享运行时能力（影响服务间事件广播）
app/db/ —— SQLite 连接、PRAGMA 与版本化迁移（影响本地数据层）
app/model/ —— 领域数据结构与输入 DTO（影响前后端绑定契约）
app/platform/ —— 窗口、托盘、快捷键、自启、通知、凭据等原生能力（影响所有平台行为）
app/reminder/ —— 本地提醒调度器（影响任务提醒、每日摘要、习惯提醒）
app/repeat/ —— 重复任务下次日期计算（影响重复任务生成）
app/service/ —— 暴露给前端的 Wails 绑定服务（影响全部页面 API）
app/settings/ —— 设置项权威 schema（影响全部设置键与默认值）
app/store/ —— SQLite 仓储与 outbox 变更日志（影响数据读写与同步）
app/sync/ —— 同步客户端、协议、引擎与自动同步（影响多端数据一致性）
app/update/ —— GitHub Releases 检查、下载与 SHA256 校验（影响自动更新）
app/util/ —— 日期与本地时间工具（影响全项目日期口径）

## 三、关键文件（高影响）

app/db/schema.go —— SQLite V1 全量建表 DDL，本地数据结构唯一来源（改动影响数据结构、迁移与同步负载）
app/db/db.go —— 打开连接、PRAGMA、只读/替换打开与事务封装（影响所有仓储）
app/db/migrate.go —— 按版本号顺序执行迁移并记录 schema_migrations（影响升级安全）
app/settings/schema.go —— 设置键、类型、默认值、scope、分类权威清单（改动影响设置中心与前端默认值）（关联 FLOW_ID：SETTINGS_SAVE_001）
app/model/model.go —— Task/List/Tag/Habit/Focus/设置等结构体与 JSON 标签（影响绑定与同步字段）
app/service/task_service.go —— 任务增删改查、批量、提醒、回收站绑定入口（影响任务全链路）（关联 FLOW_ID：TASK_CREATE_001、TASK_UPDATE_001、TASK_DELETE_001、TASK_BULK_001）
app/service/list_service.go —— 清单与文件夹 CRUD、排序绑定入口（影响侧边栏与清单视图）（关联 FLOW_ID：LIST_CREATE_001、LIST_UPDATE_001、LIST_DELETE_001）
app/service/tag_service.go —— 标签 CRUD 绑定入口（影响标签选择与筛选）（关联 FLOW_ID：TAG_CREATE_001、TAG_ASSIGN_001）
app/service/settings_service.go —— 设置读取/写入/重置与平台即时生效（影响设置中心全部操作）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_RESET_001）
app/service/backup_service.go —— 备份、恢复、导入导出、诊断与缓存清理入口（影响数据安全操作）（关联 FLOW_ID：BACKUP_CREATE_001、BACKUP_RESTORE_001、DATA_INTEGRITY_001）
app/service/sync_service.go —— 登录/注册/退出、同步状态与设备管理入口（影响多端同步）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_NOW_001、DEVICE_REVOKE_001）
app/service/desktop_service.go —— 窗口、通知、附件、文件选择、自启等桌面操作入口（影响系统交互）（关联 FLOW_ID：WINDOW_CLOSE_001、TASK_ATTACHMENT_001、NOTIFY_TEST_001）
app/service/update_service.go —— 版本检查、下载、校验与安装入口（影响自动更新）（关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_DOWNLOAD_001、UPDATE_INSTALL_001）
app/store/tasks_write.go —— 任务写入事务与 outbox 记录（影响任务数据一致性）（关联 FLOW_ID：TASK_CREATE_001、TASK_UPDATE_001、TASK_COMPLETE_001、TASK_BULK_001）
app/store/tasks_trash.go —— 软删除、恢复、清空与按保留期清理（影响回收站）（关联 FLOW_ID：TASK_DELETE_001、TASK_RESTORE_001、TASK_EMPTY_TRASH_001）
app/store/changes.go —— outbox 增删查与同步标记（影响增量同步）（关联 FLOW_ID：SYNC_PUSH_001）
app/store/sync_apply.go —— 远端变更应用到本地且不回写 outbox（影响同步结果）（关联 FLOW_ID：SYNC_PULL_001）
app/sync/engine.go —— 推送/拉取编排、冲突采纳与游标保存（影响同步正确性）（关联 FLOW_ID：SYNC_PUSH_001、SYNC_PULL_001、SYNC_NOW_001）
app/sync/client.go —— 同步 HTTP 客户端（影响请求协议与错误处理）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_DEVICES_001）
app/platform/desktop.go —— 窗口/托盘/快捷键/开机自启聚合管理（影响桌面交互全局）（关联 FLOW_ID：WINDOW_CLOSE_001、WINDOW_TOGGLE_001、TRAY_MENU_001）
app/platform/shortcuts.go —— 全局快捷键注册、校验与回滚（影响快捷键可用性）（关联 FLOW_ID：SHORTCUT_REGISTER_001）
app/platform/secret.go —— 凭据文件与 DPAPI 封装（影响 token/密码存储安全）（关联 FLOW_ID：SYNC_LOGIN_001）
