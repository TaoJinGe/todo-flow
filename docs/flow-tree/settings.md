# FLOW_TREE —— 设置中心

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_desktop.md`（设置中心）。
> 覆盖页面：`/settings/:section`，13 个分类（general/launch/window/shortcuts/appearance/tasks/datetime/notifications/focus/sync/data/update/about）。
> 事实来源：`frontend/src/views/settings/**`、`frontend/src/components/settings/**`、`frontend/src/stores/settings.ts`、`app/service/settings_service.go`、`app/store/settings.go`、`app/settings/schema.go`、`app/platform/desktop.go`。
> 约定：设置 schema 由 Go 端唯一提供；前端控件只传键值，桌面端经 Wails 绑定。本文件 ≤300 行。

## SETTINGS_SAVE_001
- FLOW_ID：SETTINGS_SAVE_001
- 功能名称：修改单个设置项并立即生效
- 入口页面：`/settings/general`、`/launch`、`/window`、`/appearance`、`/tasks`、`/datetime`、`/notifications`、`/focus`、`/sync`、`/data`、`/update`。
- 触发点：SettingToggle 开关；SettingSelect 下拉；SettingNumber 失焦/回车；SettingText 失焦；SettingColor 选色；SettingMulti/CardFieldsEditor/WorkdaysEditor 变更。
- 前端文件：`frontend/src/components/settings/SettingToggle.vue`、`SettingSelect.vue`、`SettingNumber.vue`、`SettingText.vue`、`SettingColor.vue`、`SettingMulti.vue`、`useSettingControls.ts`、`frontend/src/stores/settings.ts`。
- 前端函数或事件：控件 `save(key, value)` → `settingsStore.set()` → `platform.settings.setMany()`；`useSaver().save()` 负责成功 toast/失败提示。
- API/后端入口：Wails `SettingsService.SetMany(map[string]string)`。
- 后端核心文件：`app/service/settings_service.go`（`SetMany` 快照/回滚）、`app/store/settings.go`（`SetMany` 校验 + `changes`）、`app/settings/schema.go`（键/类型/默认值/scope）、`app/platform/desktop.go`（`Apply(keys)`）。
- 数据影响：写 `settings(key,value,updated_at)`；`ScopeSynced` 的键同时写 `changes`（entity=setting，payload `{key,value}`）；`ScopeLocal` 不参与同步。
- 状态变化：`settings.values` 合并新值；`Desktop.Apply` 立即应用 `window.alwaysOnTop`、`appearance.zoom`、快捷键重注册、托盘重建、开机自启；前端 `settings:changed` 触发 `settings.load`、主题/语言/密度/缩放重应用；失败时后端回滚并保留旧值。
- 关联功能：SETTINGS_RESET_001、SETTINGS_LANGUAGE_001、SHORTCUT_REGISTER_001、AUTOSTART_001、REMINDER_DIGEST_001。
- 风险等级：中
- 验证方式：运行 `go test ./app/store -run TestSettingsValidationAndRollback`；界面切换“深色主题”和“紧凑密度”，断言 `settings` 行更新、根元素 `data-theme`/`data-density` 变化、synced 键产生 `changes`；把某快捷键改成已被占用的组合，断言提示失败且 `settings` 值保持原值。

## SETTINGS_RESET_001
- FLOW_ID：SETTINGS_RESET_001
- 功能名称：恢复单个设置、当前分类或全部设置为默认值
- 入口页面：各设置分类页底部“恢复本页默认/恢复全部默认”；`/settings/shortcuts` 单项恢复按钮。
- 触发点：SectionShell 的 `resetSection()`/`resetAll()`；SettingsShortcuts 每行的恢复按钮。
- 前端文件：`frontend/src/components/settings/SectionShell.vue`、`frontend/src/views/settings/SettingsShortcuts.vue`、`frontend/src/stores/settings.ts`。
- 前端函数或事件：`resetSection()` → `settingsStore.reset(keys)`；`resetAll()` → `settingsStore.resetAll()`；`resetOne(key)` → `settingsStore.reset([key])`；均先 `ui.askConfirm`。
- API/后端入口：Wails `SettingsService.Reset(keys)` / `ResetAll()`。
- 后端核心文件：`app/service/settings_service.go`（`Reset`/`ResetAll` 回滚）、`app/store/settings.go`（`Reset`/`ResetAll` 删除行 + synced outbox）、`app/settings/schema.go`。
- 数据影响：`Reset` 删除指定 `settings` 行，`ResetAll` 删除全部设置行，读取时与默认值合并；synced 键写 `changes`（setting）。
- 状态变化：`settings.values` 重新加载为默认值；平台副作用重新应用（快捷键、主题、语言、自启）；toast 提示；失败时恢复旧值。
- 关联功能：SETTINGS_SAVE_001、SHORTCUT_REGISTER_001。
- 风险等级：中
- 验证方式：界面把主题改为深色后点“恢复本页默认”，断言 `settings` 中 `appearance.theme` 行被删除、`settings.values` 回到 `system`、主题恢复；点“恢复全部默认”后断言所有设置键等于 `app/settings/schema.go` 默认值且快捷键重新注册成功。

## SETTINGS_SEARCH_001
- FLOW_ID：SETTINGS_SEARCH_001
- 功能名称：搜索设置项并跳转所属分类
- 入口页面：`/settings/:section` 顶部搜索框。
- 触发点：输入关键词；上下方向键移动；回车或点击结果。
- 前端文件：`frontend/src/components/settings/SettingsSearch.vue`、`frontend/src/views/settings/SettingsView.vue`、`frontend/src/components/settings/catalog.ts`、`frontend/src/components/settings/useSettingControls.ts`。
- 前端函数或事件：`hits` 计算属性按 `settings.labels` 过滤；`submit()`/`choose()` → `emit('navigate', section)` → `SettingsView.navigate()` → `router.push('/settings/'+section)`。
- API/后端入口：无（纯前端，读取已加载的 i18n 文案与设置键索引）。
- 后端核心文件：无（数据源为 `app/settings/schema.go` 经 `SettingsService.Schema()` 预加载）。
- 数据影响：不写数据库；只读 `settings.schema` 与 `settings.values`。
- 状态变化：`SettingsSearch.query`、`active`、`focused` 变化；`SettingsView.section` 随路由变化并切换分类组件。
- 关联功能：SETTINGS_SAVE_001、SETTINGS_LANGUAGE_001。
- 风险等级：低
- 验证方式：在设置顶部输入“快捷键”，断言结果列表出现快捷键相关条目并显示所属分类；回车后断言路由变为 `/settings/shortcuts` 且分类标题正确；输入不存在关键词断言显示“无结果”。

## SETTINGS_LANGUAGE_001
- FLOW_ID：SETTINGS_LANGUAGE_001
- 功能名称：切换界面语言
- 入口页面：`/settings/general` 的“语言”下拉。
- 触发点：SettingSelect 选择语言。
- 前端文件：`frontend/src/views/settings/SettingsGeneral.vue`、`frontend/src/components/settings/SettingSelect.vue`、`frontend/src/stores/settings.ts`、`frontend/src/i18n/index.ts`、`frontend/src/composables/useAppBootstrap.ts`。
- 前端函数或事件：`save('general.language', value)` → `settingsStore.set()` → `platform.settings.setMany()`；`watch(settings.values['general.language'])` → `setLocale()`；`settings:changed` 监听重新应用语言与主题。
- API/后端入口：Wails `SettingsService.SetMany`。
- 后端核心文件：`app/service/settings_service.go`、`app/store/settings.go`、`app/platform/desktop.go`（`Apply` 中 `general.language` 重建托盘）。
- 数据影响：写 `settings` 的 `general.language`（ScopeSynced）与 `changes`（setting）；托盘菜单文案随之重建。
- 状态变化：`settings.values['general.language']` 更新、i18n locale 切换、托盘菜单重建、`settings:changed` 广播；界面文案即时更新。
- 关联功能：SETTINGS_SAVE_001、TRAY_MENU_001、SETTINGS_SEARCH_001。
- 风险等级：中
- 验证方式：界面切换语言为 English，断言设置页与侧栏文案变为英文、`settings` 中 `general.language='en'`、`changes` 新增 setting；重启应用断言语言保持；托盘菜单文案同步变化。