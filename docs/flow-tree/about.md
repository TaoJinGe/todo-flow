# FLOW_TREE —— 关于

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_data.md`（关于）。
> 覆盖页面：`/settings/about`；侧栏底部“关于”。
> 事实来源：`frontend/src/views/settings/SettingsAbout.vue`、`frontend/src/components/settings/InfoGrid.vue`、`frontend/src/platform/desktop.ts`、`app/service/desktop_service.go`。
> 约定：只读展示与外部链接，不写数据库。本文件 ≤300 行。

## ABOUT_INFO_001
- FLOW_ID：ABOUT_INFO_001
- 功能名称：读取并展示应用、构建与数据库信息
- 入口页面：`/settings/about`；侧栏底部“关于”按钮。
- 触发点：页面挂载。
- 前端文件：`frontend/src/views/settings/SettingsAbout.vue`、`frontend/src/components/settings/InfoGrid.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`onMounted` → `platform.desktop.info()` → `info`；`appItems`/`buildItems` 计算属性映射展示项。
- API/后端入口：Wails `DesktopService.Info()`。
- 后端核心文件：`app/service/desktop_service.go`（`Info`/`AppInfo`）、`app/platform/desktop.go`（`TrayAvailable`/`RegisteredShortcuts`/`AutostartStatus`）、`app/db/db.go`（schema 版本）。
- 数据影响：只读运行时信息与文件 stat（数据库大小/路径）；不写数据库、不产生 `changes`；展示应用名、版本、开发者、许可证、平台、数据库版本、数据目录。
- 状态变化：`info`/`error` 更新；`appItems`/`buildItems` 填充；桌面端不可用时显示未知/错误；第三方依赖列表为前端静态数据。
- 关联功能：ABOUT_LINK_001、DATA_DIAGNOSTICS_001、UPDATE_SIGNATURE_001。
- 风险等级：低
- 验证方式：进入 `/settings/about`，断言版本与 `UpdateService.Version()` 一致、平台/数据库版本/数据目录与 `DesktopService.Info()` 返回一致；检查 `changes` 无新增；断网不影响页面。

## ABOUT_LINK_001
- FLOW_ID：ABOUT_LINK_001
- 功能名称：打开仓库、发布、问题、许可证链接与更新页
- 入口页面：`/settings/about` 的链接按钮区。
- 触发点：点击“仓库/发布/问题/许可证”；点击“查看更新”。
- 前端文件：`frontend/src/views/settings/SettingsAbout.vue`、`frontend/src/platform/desktop.ts`。
- 前端函数或事件：`open(url)` → `platform.desktop.openUrl(url)`；`openUpdates()` → `router.push('/settings/update')`。
- API/后端入口：Wails `DesktopService.OpenURL(url)`；内部跳转走 Vue Router。
- 后端核心文件：`app/service/desktop_service.go`（`OpenURL`）、`app/platform/open.go`。
- 数据影响：不写 `settings` 或任何业务表（涉及表：无）；外部链接由系统默认浏览器打开，内部“查看更新”只切换路由。
- 状态变化：成功无应用内状态；失败 toast “打开链接失败”；路由从 `/settings/about` 切到 `/settings/update`。
- 关联功能：ABOUT_INFO_001、UPDATE_RELEASES_001、UPDATE_CHECK_001。
- 风险等级：低
- 验证方式：依次点击仓库/发布/问题/许可证，断言浏览器打开 `https://github.com/TaoJinGe/todo-flow` 对应路径；点击“查看更新”断言路由 `/settings/update`；断网/无默认浏览器时断言 toast 错误且应用不崩溃。