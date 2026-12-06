# TREE_MAP · docs/tree

> 覆盖 `docs/tree/`：二级文件索引。每个文件按真实目录拆分，条目数合计等于真实文件数（忽略项除外）。

docs/tree/_root.md —— 仓库根目录文件的 TREE_MAP（影响根文件定位）
docs/tree/app_backup.md —— `app/backup/` 备份与导入导出索引（影响数据迁移定位）
docs/tree/app_core.md —— `app/core/` 事件中枢索引（影响跨模块事件定位）
docs/tree/app_db.md —— `app/db/` 本地数据库与 schema 索引（影响数据结构定位）
docs/tree/app_model.md —— `app/model/` 领域模型索引（影响绑定契约定位）
docs/tree/app_platform.md —— `app/platform/` 原生能力索引（影响桌面行为定位）
docs/tree/app_reminder.md —— `app/reminder/` 提醒调度索引（影响提醒定位）
docs/tree/app_repeat.md —— `app/repeat/` 重复规则索引（影响重复任务定位）
docs/tree/app_service.md —— `app/service/` Wails 绑定服务索引（影响页面 API 定位）
docs/tree/app_settings.md —— `app/settings/` 设置 schema 索引（影响设置键定位）
docs/tree/app_store.md —— `app/store/` SQLite 仓储索引（影响数据读写定位）
docs/tree/app_sync.md —— `app/sync/` 同步引擎索引（影响同步定位）
docs/tree/app_update.md —— `app/update/` 更新检查索引（影响自动更新定位）
docs/tree/app_util.md —— `app/util/` 日期工具索引（影响日期口径定位）
docs/tree/build.md —— `build/` 根配置与图标源索引（影响构建配置定位）
docs/tree/build_darwin.md —— `build/darwin/` macOS 打包资源索引（影响 macOS 打包定位）
docs/tree/build_docker.md —— `build/docker/` 模板 Dockerfile 索引（影响镜像构建定位）
docs/tree/build_linux.md —— `build/linux/` Linux 打包资源索引（影响 Linux 打包定位）
docs/tree/build_windows.md —— `build/windows/` 打包资源索引（影响 Windows 打包定位）
docs/tree/components_board.md —— 看板组件索引（影响看板修改定位）
docs/tree/components_calendar.md —— 日历组件索引（影响日历修改定位）
docs/tree/components_common.md —— 公共基座组件索引（影响公共 UI 定位）
docs/tree/components_focus.md —— 专注组件索引（影响专注页定位）
docs/tree/components_habits.md —— 习惯组件索引（影响习惯页定位）
docs/tree/components_layout.md —— 全局布局组件索引（影响公共布局定位）
docs/tree/components_list.md —— 列表头部组件索引（影响列表页定位）
docs/tree/components_quadrant.md —— 四象限组件索引（影响象限页定位）
docs/tree/components_settings.md —— 设置控件索引（影响设置中心定位）
docs/tree/components_stats.md —— 统计组件索引（影响统计页定位）
docs/tree/components_task.md —— 任务组件索引（影响任务全链路定位）
docs/tree/composables.md —— 应用级组合式函数索引（影响启动逻辑定位）
docs/tree/docker.md —— `docker/` 部署文件索引（影响容器部署定位）
docs/tree/docs.md —— `docs/` 根文档索引（影响规范文档定位）
docs/tree/docs_flow.md —— 功能链路目录说明（影响 flow 索引定位）
docs/tree/docs_root.md —— 本目录 ROOT_MAP 清单（影响一级索引定位）
docs/tree/docs_releases.md —— `docs/releases/` 发布说明目录索引（影响发布文档定位）
docs/tree/docs_todo.md —— `docs/todo/` 任务清单索引（影响任务进度定位）
docs/tree/docs_tree.md —— 本文件：TREE_MAP 自身清单（影响二级索引定位）
docs/tree/frontend.md —— 前端根配置索引（影响前端构建定位）
docs/tree/frontend_src.md —— 前端入口文件索引（影响前端启动定位）
docs/tree/github_workflows.md —— GitHub Actions 索引（影响 CI 定位）
docs/tree/i18n.md —— 国际化实例索引（影响文案定位）
docs/tree/locales.md —— 五语言文案索引（影响翻译定位）
docs/tree/platform.md —— 平台适配层索引（影响 API 调用定位）
docs/tree/router.md —— 路由表索引（影响页面导航定位）
docs/tree/server.md —— 服务端模块根索引（影响服务端构建定位）
docs/tree/server_buildinfo.md —— 版本信息索引（影响版本展示定位）
docs/tree/server_cmd_server.md —— 服务端入口索引（影响启动定位）
docs/tree/server_config.md —— 服务端配置索引（影响部署参数定位）
docs/tree/server_db.md —— 服务端数据库索引（影响迁移定位）
docs/tree/server_httpapi.md —— HTTP 层索引（影响 API 定位）
docs/tree/server_migrations.md —— SQL 迁移索引（影响数据库结构定位）
docs/tree/server_model.md —— 服务端模型索引（影响协议字段定位）
docs/tree/server_security.md —— 安全原语索引（影响认证定位）
docs/tree/server_service.md —— 服务层索引（影响业务规则定位）
docs/tree/server_store.md —— 仓储接口索引（影响持久化契约定位）
docs/tree/server_store_memory.md —— 内存仓储索引（影响测试定位）
docs/tree/server_store_postgres.md —— PostgreSQL 仓储索引（影响生产数据定位）
docs/tree/server_synclogic.md —— 冲突决策索引（影响同步正确性定位）
docs/tree/stores.md —— Pinia 状态索引（影响全局状态定位）
docs/tree/styles.md —— 全局样式索引（影响全站视觉定位）
docs/tree/utils.md —— 前端工具索引（影响工具函数定位）
docs/tree/views.md —— 页面视图索引（影响页面定位）
docs/tree/views_settings.md —— 设置分区页面索引（影响设置页定位）
docs/tree/.gitkeep —— 模板占位文件，保留以兼容初次接入（无运行影响）