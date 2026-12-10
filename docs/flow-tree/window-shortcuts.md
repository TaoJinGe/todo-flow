# FLOW_TREE —— 窗口 / 托盘 / 全局快捷键 / 开机自启

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（窗口、托盘与全局快捷键）。
> 覆盖页面：系统窗口标题栏、托盘图标菜单、`/settings/window`、`/settings/shortcuts`、`/settings/general`。
> 事实来源：`app/platform/{desktop,tray,shortcuts,autostart,state}.go`、`app/service/desktop_service.go`、`shortcuts_guard.go`、`frontend/src/views/settings/{SettingsWindow,SettingsShortcuts,SettingsGeneral}.vue`、`frontend/src/components/settings/ShortcutRecorder.vue`、`frontend/src/composables/useAppBootstrap.ts`。
> 约定：窗口/快捷键为桌面端原生能力，没有 HTTP 入口；`window-state.json` 保存窗口几何。本文件 ≤300 行。

## WINDOW_CLOSE_001
- FLOW_ID：WINDOW_CLOSE_001
- 功能名称：关闭主窗口时按设置隐藏、退出或询问
- 入口页面：无边框窗口的前端顶栏关闭按钮（`TopBar`），以及系统窗口事件。
- 触发点：`TopBar` 关闭按钮 → `platform.desktop.closeWindow()`；或 Wails `WindowClosing` 原生事件。
- 前端文件：`frontend/src/components/layout/TopBar.vue`、`frontend/src/composables/useAppBootstrap.ts`（监听 `app:close-request`）、`frontend/src/stores/ui.ts`（`askConfirm`）。
- 前端函数或事件：`close()` → `platform.desktop.closeWindow()` → `Desktop.CloseRequest()`；`events.on('app:close-request')` → `ui.askConfirm` → `platform.desktop.quit()` 或 `platform.desktop.hideWindow()`。
- API/后端入口：`DesktopService.CloseWindow` 复用 `Desktop.handleCloseRequest()`；前端确认后调用 `DesktopService.Quit`/`HideWindow`。
- 后端核心文件：`app/platform/desktop.go`（`CloseRequest`/`registerWindowEvents`/`handleCloseRequest`/`RequestQuit`）、`app/service/desktop_service.go`。
- 数据影响：读取 `settings` 的 `window.closeAction`/`general.backgroundPersist`；不写业务表；退出时保存 `window-state.json`（x/y/width/height/maximised）。
- 状态变化：`Desktop.quitting` 置位；窗口隐藏或进程退出；`app:visibility(false)`；`general.backgroundPersist=false` 时直接退出，`window.closeAction=quit` 退出、`ask` 发 `app:close-request`、默认隐藏。
- 关联功能：WINDOW_CONTROL_001、WINDOW_HIDE_001、WINDOW_TOGGLE_001、SETTINGS_SAVE_001。
- 风险等级：中
- 验证方式：在 `/settings/window` 设 `window.closeAction=tray`，点顶栏关闭按钮断言窗口隐藏、进程仍存活、托盘可再次打开；改为 `quit` 后断言进程退出；改为 `ask` 后断言弹出确认框且“取消”隐藏窗口。

## WINDOW_CONTROL_001
- FLOW_ID：WINDOW_CONTROL_001
- 功能名称：无边框窗口的自绘标题栏（拖拽、最小化、最大化、关闭）
- 入口页面：应用顶栏（`TopBar`，覆盖除 50px 图标栏外的主区域顶部）。
- 触发点：顶栏空白区按住拖动 → 移动窗口；最小化/最大化/关闭按钮点击。
- 前端文件：`frontend/src/components/layout/TopBar.vue`、`frontend/src/platform/desktop.ts`、`frontend/src/platform/types.ts`、`frontend/src/platform/web/desktop.ts`、`frontend/src/components/common/AppIcon.vue`。
- 前端函数或事件：`minimise()` → `platform.desktop.minimise()`；`toggleMaximise()` → `platform.desktop.toggleMaximise()`；`close()` → `platform.desktop.closeWindow()`；拖拽依赖 CSS `--wails-draggable: drag`（按钮容器为 `no-drag`）。
- API/后端入口：Wails `DesktopService.Minimise/ToggleMaximise/CloseWindow`。
- 后端核心文件：`app/platform/desktop.go`（`Frameless`、`CloseRequest`）、`app/service/desktop_service.go`。
- 数据影响：不写业务表；移动/缩放沿用 `window-state.json` 保存逻辑。
- 状态变化：窗口最小化/最大化/关闭；关闭走 `window.closeAction`；Web 端按钮不渲染（`isDesktop` 判定）。
- 关联功能：WINDOW_CLOSE_001、WINDOW_HIDE_001、WINDOW_TOGGLE_001。
- 风险等级：中
- 验证方式：Windows 下拖动顶栏空白区移动窗口；连点最大化/还原断言尺寸切换；点击关闭按 `window.closeAction` 表现；确认按钮区域不触发拖拽。

## WINDOW_HIDE_001
- FLOW_ID：WINDOW_HIDE_001
- 功能名称：隐藏主窗口到托盘
- 入口页面：顶栏“隐藏”按钮；`/settings/window` 的 `window.minimizeAction=tray` 时最小化。
- 触发点：TopBar 隐藏按钮；系统最小化事件。
- 前端文件：`frontend/src/components/layout/TopBar.vue`、`frontend/src/composables/useAppBootstrap.ts`。
- 前端函数或事件：`hideWindow()` → `platform.desktop.hideWindow()`；监听 `app:visibility` 更新 `ui.windowHidden`。
- API/后端入口：Wails `DesktopService.HideWindow()`。
- 后端核心文件：`app/platform/desktop.go`（`HideWindow`/`WindowMinimise`）、`app/service/desktop_service.go`。
- 数据影响：不写 `settings` 或业务表；`window-state.json` 仅在移动/缩放/退出时保存。
- 状态变化：窗口 `Visible=false`、`ui.windowHidden=true`、`app:visibility(false)`；进程与前端状态保留，重新显示不重载页面。
- 关联功能：WINDOW_TOGGLE_001、WINDOW_CLOSE_001、TRAY_MENU_001。
- 风险等级：中
- 验证方式：点击顶栏隐藏按钮，断言窗口消失、托盘图标仍存在、任务计时/专注计时继续；再次点击托盘“打开”断言窗口恢复且当前路由/详情状态未丢失。

## WINDOW_TOGGLE_001
- FLOW_ID：WINDOW_TOGGLE_001
- 功能名称：用全局快捷键或托盘点击切换主窗口显隐
- 入口页面：任意桌面场景；默认快捷键 `Ctrl+Shift+Space`；托盘图标左键。
- 触发点：全局快捷键 `toggleMain`；托盘 `OnClick`。
- 前端文件：无直接前端调用；前端通过 `app:visibility` 事件同步 `ui.windowHidden`。
- 前端函数或事件：`useAppBootstrap` 的 `events.on('app:visibility')`。
- API/后端入口：`Desktop.ToggleWindow()`（`app/platform/shortcuts.go` 注册的 handler）。
- 后端核心文件：`app/platform/shortcuts.go`、`app/platform/tray.go`、`app/platform/desktop.go`（`ToggleWindow`/`ShowWindow`）。
- 数据影响：读取 `settings` 的 `window.showOnCurrentMonitor`/`window.activateOnShow`；不写业务表；显示时按设置移动、聚焦。
- 状态变化：窗口可见/隐藏切换；`app:visibility(true/false)`；`ui.windowHidden` 同步；托盘 tooltip 保留。
- 关联功能：SHORTCUT_ACTION_001、WINDOW_HIDE_001、TRAY_MENU_001。
- 风险等级：中
- 验证方式：按 `Ctrl+Shift+Space` 断言窗口隐藏，再按一次断言显示并聚焦；窗口可见且已聚焦时按快捷键断言隐藏；用托盘图标点击重复同样断言；切换 `window.activateOnShow=false` 后断言显示但不抢焦点。

## SHORTCUT_REGISTER_001
- FLOW_ID：SHORTCUT_REGISTER_001
- 功能名称：录制、校验并注册全局快捷键
- 入口页面：`/settings/shortcuts`。
- 触发点：ShortcutRecorder 点击后按下组合键；单项“恢复默认”；`shortcuts.enabled` 开关。
- 前端文件：`frontend/src/views/settings/SettingsShortcuts.vue`、`frontend/src/components/settings/ShortcutRecorder.vue`、`frontend/src/stores/settings.ts`。
- 前端函数或事件：`start()`/`onKeydown()`/`apply(accel)` → `platform.desktop.validateShortcut(accel)` → `save('shortcuts.global.*', accel)`；`resetOne()` → `settings.reset([key])`。
- API/后端入口：Wails `DesktopService.ValidateShortcut`、`SettingsService.SetMany`/`Reset`。
- 后端核心文件：`app/platform/shortcuts.go`（`registerShortcuts`/`ValidateShortcut`）、`app/platform/desktop.go`（`Apply`）、`app/service/settings_service.go`、`shortcuts_guard.go`。
- 数据影响：写 `settings` 的 `shortcuts.enabled`/`shortcuts.global.*`（ScopeLocal，不写 `changes`）；注册结果保存在 `Desktop.lastShortcuts` 与 `runtime-status.json`。
- 状态变化：`settings.values` 更新、`registeredShortcuts` 重新读取、`runtime-status.json` 写入；冲突时注册失败并回滚设置；启动时全部注册失败会恢复默认组合键并广播 `shortcut:failed`。
- 关联功能：SHORTCUT_ACTION_001、SETTINGS_SAVE_001、SETTINGS_RESET_001。
- 风险等级：中
- 验证方式：在 `/settings/shortcuts` 录制 `Ctrl+Shift+9`，断言状态徽标显示“已注册”、`settings` 值更新、快捷键立即生效；录制一个被系统占用的组合断言提示失败且值保持原样；关闭 `shortcuts.enabled` 断言全部快捷键失效。

## SHORTCUT_ACTION_001
- FLOW_ID：SHORTCUT_ACTION_001
- 功能名称：全局快捷键执行打开快速添加或页面跳转
- 入口页面：任意桌面场景；默认 `Ctrl+Shift+A`/`I`/`T`/`F`/`,`。
- 触发点：`quickAdd`/`inbox`/`today`/`search`/`settings` 快捷键。
- 前端文件：`frontend/src/composables/useAppBootstrap.ts`（监听 `app:quick-add`/`app:navigate`）。
- 前端函数或事件：`events.on('app:quick-add')` → `ui.openQuickAdd()`；`events.on('app:navigate')` → `router.push(target)`。
- API/后端入口：`app/platform/shortcuts.go` 的 handler → `Desktop.ShowWindow()` + `hub.QuickAdd()`/`hub.Navigate(route)`。
- 后端核心文件：`app/platform/shortcuts.go`、`app/core/hub.go`（`EventQuickAdd`/`EventNavigate`）、`app/platform/desktop.go`（`ShowWindow`）。
- 数据影响：不写业务表；只有后续用户在快速添加中提交才会写 `tasks`。
- 状态变化：窗口显示、`ui.quickAddOpen=true` 或路由切换；`app:navigate` 目标为 `/inbox`、`/today`、`/search`、`/settings`。
- 关联功能：WINDOW_TOGGLE_001、SHORTCUT_REGISTER_001、TASK_CREATE_001。
- 风险等级：低
- 验证方式：按 `Ctrl+Shift+A` 断言窗口显示且快速添加弹层打开；按 `Ctrl+Shift+T` 断言路由 `/today`；按 `Ctrl+Shift+F` 断言路由 `/search`；按 `Ctrl+Shift+,` 断言路由 `/settings`；在输入框内按这些组合键断言不被拦截（全局快捷键仍可能触发）。

## AUTOSTART_001
- FLOW_ID：AUTOSTART_001
- 功能名称：开启/关闭开机自启
- 入口页面：`/settings/general` 的“开机自启”开关。
- 触发点：SettingToggle 切换；设置页挂载时读取真实自启状态。
- 前端文件：`frontend/src/views/settings/SettingsGeneral.vue`、`frontend/src/components/settings/SettingToggle.vue`、`frontend/src/stores/settings.ts`。
- 前端函数或事件：`save('general.startAtLogin', 'true'/'false')`；`refreshInfo()` → `platform.desktop.info()` 读取 `autostart`/`autostartPath`。
- API/后端入口：Wails `SettingsService.SetMany` → `Desktop.Apply` → `Desktop.applyAutostart()`。
- 后端核心文件：`app/platform/autostart.go`、`app/platform/desktop.go`、`app/service/settings_service.go`；Windows 注册表 `HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run\\todo-flow`。
- 数据影响：写 `settings` 的 `general.startAtLogin`（ScopeLocal，不写 `changes`）；系统启动项增加/移除。
- 状态变化：`settings.values['general.startAtLogin']` 更新；`AppInfo.autostart`/`autostartPath` 更新；注册表值真实写入或删除。
- 关联功能：SETTINGS_SAVE_001、WINDOW_CLOSE_001。
- 风险等级：中
- 验证方式：开启开关后查询注册表 `Get-ItemProperty 'HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Run' -Name todo-flow` 断言存在；关闭后断言值不存在；在 `/settings/general` 点刷新断言状态徽标与注册表一致。

## TRAY_MENU_001
- FLOW_ID：TRAY_MENU_001
- 功能名称：托盘菜单打开、隐藏、快速添加、跳转、同步、检查更新与退出
- 入口页面：系统托盘图标右键菜单。
- 触发点：托盘菜单项点击；托盘图标左键切换窗口。
- 前端文件：`frontend/src/composables/useAppBootstrap.ts`（接收 `app:navigate`/`app:quick-add`/`app:notify`）。
- 前端函数或事件：菜单动作由 Go 端直接处理；前端只响应 hub 事件。
- API/后端入口：`Desktop.CreateTray()` 注册菜单；`OnSync`/`OnCheckUpdate` 由 `main.go` 注入。
- 后端核心文件：`app/platform/tray.go`、`app/platform/desktop.go`、`main.go`、`app/service/sync_service.go`、`app/service/update_service.go`。
- 数据影响：不直接写业务表；“同步”触发 `SyncNow` 后可能写 `changes`/`sync_state` 与远端；“检查更新”只跳转设置页。
- 状态变化：窗口显隐、路由跳转、快速添加弹层、同步状态、toast 通知；托盘 tooltip 显示同步错误状态（`SetSyncState("error")`）。
- 关联功能：WINDOW_TOGGLE_001、SYNC_NOW_001、UPDATE_CHECK_001、SHORTCUT_ACTION_001。
- 风险等级：中
- 验证方式：右键托盘断言菜单包含打开/隐藏/快速添加/今天/设置/同步/检查更新/退出；逐项点击断言对应窗口/路由/弹层/同步/toast；开启同步错误后断言 tooltip 带错误提示。