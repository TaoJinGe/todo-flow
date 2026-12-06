# FLOW_TREE —— 软件更新

> 对应 FLOW_ROOT_MAP：`/docs/flow-root/FLOW_ROOT_MAP_data.md`（软件更新）。
> 覆盖页面：`/settings/update`；托盘“检查更新”；`/settings/general` 的启动检查开关。
> 事实来源：`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/UpdateReleasePanel.vue`、`frontend/src/platform/desktop.ts`、`app/service/update_service.go`、`app/update/{updater,checksum}.go`、`main.go`。
> 约定：更新来自固定 GitHub Releases 仓库；下载校验 SHA256；安装必须用户确认。本文件 ≤300 行。

## UPDATE_CHECK_001
- FLOW_ID：UPDATE_CHECK_001
- 功能名称：检查 GitHub Releases 最新版本
- 入口页面：`/settings/update` 的“检查更新”；托盘“检查更新”（跳转设置页）。
- 触发点：点击“检查”；页面挂载只读版本号，不自动检查（自动检查见 UPDATE_AUTO_001）。
- 前端文件：`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/UpdateReleasePanel.vue`、`frontend/src/stores/ui.ts`。
- 前端函数或事件：`check()` → `platform.update.check()` → `info`/`hasUpdate` 更新；失败设置 `error`。
- API/后端入口：Wails `UpdateService.Check()`；对外 `GET https://api.github.com/repos/TaoJinGe/todo-flow/releases/latest`。
- 后端核心文件：`app/service/update_service.go`（`Check`/`Version`）、`app/update/updater.go`（`Checker.Check`/`CompareVersions`/`PickAsset`）。
- 数据影响：不写 `settings`、`sync_state` 或业务表；只发起 HTTPS 请求并缓存最近一次 `ReleaseInfo` 到 `UpdateService.last`。
- 状态变化：`checking`/`info`/`error` 更新；`hasUpdate` 决定显示“已是最新”或更新卡片；`latestVersion/notes/publishedAt/assets/downloadUrl` 展示。
- 关联功能：UPDATE_DOWNLOAD_001、UPDATE_INSTALL_001、UPDATE_AUTO_001、UPDATE_SIGNATURE_001。
- 风险等级：中
- 验证方式：点击检查，断言版本号与 `GET /releases/latest` 的 `tag_name` 一致、有更新时显示更新卡片、无更新时显示“已是最新”；断网断言错误提示且不崩溃；检查后确认 `changes` 与业务表无变化。

## UPDATE_DOWNLOAD_001
- FLOW_ID：UPDATE_DOWNLOAD_001
- 功能名称：下载当前平台更新包并校验 SHA256
- 入口页面：`/settings/update` 更新卡片的“下载”。
- 触发点：检查到新版本后点击“下载”。
- 前端文件：`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/UpdateReleasePanel.vue`、`frontend/src/composables/useAppBootstrap.ts`。
- 前端函数或事件：`download()` → `platform.update.download()`；监听 `update:progress` 更新进度条；成功 `installedPath` 赋值并 toast。
- API/后端入口：Wails `UpdateService.DownloadLatest()`。
- 后端核心文件：`app/service/update_service.go`（`DownloadLatest`）、`app/update/updater.go`（`Checker.Download`/`PickAsset`）、`app/update/checksum.go`（`verifyChecksum`）。
- 数据影响：不写 `settings` 或业务表；把安装包写入 `<数据目录>/updates/<name>`；若发布含 `SHA256SUMS.txt` 则下载并校验，清单缺失目标文件则删除安装包并报错。
- 状态变化：`downloading=true`、`progress.percent/downloaded/total` 更新、`installedPath` 设置；每 25% 触发一次 toast；失败显示 `downloadFailed` 并保留原版本。
- 关联功能：UPDATE_CHECK_001、UPDATE_INSTALL_001、UPDATE_SIGNATURE_001。
- 风险等级：高
- 验证方式：有更新时点击下载，断言 `updates` 目录出现安装包、进度到 100%、`Get-FileHash` 与 `SHA256SUMS.txt` 一致、toast 提示已下载；删除/篡改 SHA256SUMS 后下载断言失败且文件被清理；无当前平台资产断言“当前平台没有可用安装包”。

## UPDATE_INSTALL_001
- FLOW_ID：UPDATE_INSTALL_001
- 功能名称：启动已下载的更新安装程序
- 入口页面：`/settings/update` 更新卡片的“安装”。
- 触发点：下载完成后点击“安装”→ 危险确认。
- 前端文件：`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/UpdateReleasePanel.vue`。
- 前端函数或事件：`install()` → `ui.askConfirm` → `platform.update.install(installedPath)`；成功 toast “安装程序已启动”。
- API/后端入口：Wails `UpdateService.Install(path)`。
- 后端核心文件：`app/service/update_service.go`（`Install`/`DownloadedPath`）、`app/platform/open.go`。
- 数据影响：不写 `settings` 或业务表；对 `.exe/.msi/.dmg/.AppImage/.deb` 执行安装程序，其他压缩包调用 `OpenPath` 打开所在目录由用户手动替换；更新失败保留原版本。
- 状态变化：`installedPath` 必须非空才可点；确认后启动外部进程；成功 toast，失败 `installFailed`；应用本身不自动退出。
- 关联功能：UPDATE_DOWNLOAD_001、UPDATE_CHECK_001。
- 风险等级：高
- 验证方式：下载完成后点击安装并确认，断言安装程序进程启动、应用仍可继续使用；无下载包时断言按钮禁用；对 `.zip` 断言打开文件管理器而非执行；检查 `settings` 与任务数据未变化。

## UPDATE_AUTO_001
- FLOW_ID：UPDATE_AUTO_001
- 功能名称：启动检查与每日自动检查更新，可按设置自动下载
- 入口页面：`/settings/general` 的“启动时检查更新”；`/settings/update` 的“自动检查/自动下载”。
- 触发点：应用启动后 `RunAutoNotify` 首次循环；之后每 24 小时一次。
- 前端文件：`frontend/src/views/settings/SettingsGeneral.vue`、`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/SettingToggle.vue`、`frontend/src/composables/useAppBootstrap.ts`。
- 前端函数或事件：设置保存走 `SETTINGS_SAVE_001`；自动检查结果通过 `app:notify` 显示 toast。
- API/后端入口：`main.go` → `go updateService.RunAutoNotify()`。
- 后端核心文件：`main.go`、`app/service/update_service.go`（`RunAutoNotify`/`Check`/`DownloadLatest`）、`app/core/hub.go`（`Notify`）。
- 数据影响：读 `settings` 的 `general.checkUpdateOnStart`/`update.autoCheck`/`update.autoDownload`；`autoDownload=true` 时写 `<数据目录>/updates/` 文件；不写业务表。
- 状态变化：发现新版本时 `hub.Notify("发现新版本 x")`；自动下载成功改为“新版本 x 已下载”；`first` 标记保证启动检查只执行一次；无更新静默。
- 关联功能：UPDATE_CHECK_001、UPDATE_DOWNLOAD_001、SETTINGS_SAVE_001、NOTIFY_TEST_001。
- 风险等级：中
- 验证方式：开启 `general.checkUpdateOnStart` 与 `update.autoCheck` 后重启，断言启动后收到检查结果 toast；关闭两者重启断言无网络请求/无 toast；开启 `update.autoDownload` 断言发现新版本后自动下载到 `updates` 并提示。

## UPDATE_RELEASES_001
- FLOW_ID：UPDATE_RELEASES_001
- 功能名称：打开 GitHub Releases 页面
- 入口页面：`/settings/update` 的“打开发布页”；更新卡片的“打开 Release 页面”。
- 触发点：点击“打开发布页”或“打开 Release 页面”。
- 前端文件：`frontend/src/views/settings/SettingsUpdate.vue`、`frontend/src/components/settings/UpdateReleasePanel.vue`。
- 前端函数或事件：`openReleases()` → `platform.update.releasesPage()`；`openReleasePage()` → `platform.desktop.openUrl(info.releaseUrl)`。
- API/后端入口：Wails `UpdateService.OpenReleasesPage()` / `DesktopService.OpenURL(url)`。
- 后端核心文件：`app/service/update_service.go`（`OpenReleasesPage`）、`app/service/desktop_service.go`（`OpenURL`）、`app/platform/open.go`。
- 数据影响：不写 `settings` 或业务表；由系统默认浏览器打开固定仓库 Releases 页面或当前版本 `html_url`。
- 状态变化：成功无应用内状态变化；失败 toast “打开链接失败”；外部页面不受应用控制。
- 关联功能：UPDATE_CHECK_001、ABOUT_LINK_001。
- 风险等级：低
- 验证方式：点击“打开发布页”断言系统浏览器打开 `https://github.com/TaoJinGe/todo-flow/releases`；有更新时点“打开 Release 页面”断言打开对应版本页；断网/无浏览器时断言 toast 错误且应用不崩溃。

## UPDATE_SIGNATURE_001
- FLOW_ID：UPDATE_SIGNATURE_001
- 功能名称：展示更新包签名验证可用状态
- 入口页面：`/settings/update` 的“签名校验”行。
- 触发点：页面挂载时读取 `signatureAvailable`。
- 前端文件：`frontend/src/views/settings/SettingsUpdate.vue`。
- 前端函数或事件：`onMounted` → `platform.update.signatureAvailable()`；`signature` 布尔值映射“已配置/未配置”文案。
- API/后端入口：Wails `UpdateService.SignatureAvailable()`。
- 后端核心文件：`app/service/update_service.go`（`SignatureAvailable`/`VerifySignature`）、`app/update/checksum.go`。
- 数据影响：不写 `settings` 或业务表；只读返回当前是否配置签名公钥（当前固定 `false`），下载在有 `SHA256SUMS.txt` 时做完整性校验。
- 状态变化：`signature` 为 `null`（加载中）/`true`（已配置）/`false`（未配置）；文案与颜色对应成功/警告；不影响下载和安装按钮。
- 关联功能：UPDATE_DOWNLOAD_001、UPDATE_CHECK_001。
- 风险等级：低
- 验证方式：打开页面断言显示“未配置更新签名”（当前实现返回 false）；检查下载日志只声明 SHA256 校验、不宣称签名已验证；若未来配置公钥，断言 `SignatureAvailable` 返回 true 且文案切换。