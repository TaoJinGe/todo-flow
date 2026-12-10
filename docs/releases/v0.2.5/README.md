**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.5/docs/releases/v0.2.5/README.ja.md)

# Todo Flow v0.2.5

去掉右上角那排操作图标，并修复「点关闭后托盘唤不回主窗口」的问题。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **托盘唤不回窗口（重要）**：Wails v3 处理窗口关闭事件时，会先同步执行 hook，再把普通监听器丢进 goroutine 并发执行；而「销毁窗口」的监听器是 Wails 在创建窗口时自己注册的。所以此前业务代码在 `OnWindowEvent` 里调用 `e.Cancel()` 拦不住销毁 —— 点叉号后窗口被真正销毁，托盘图标还在，`Show()` 对已销毁的窗口无效，于是托盘左键和右键「打开主界面」都没反应。
  现在改为用 `RegisterHook` 在事件分发前取消，窗口只隐藏不销毁，托盘可正常唤回。
- **幽灵托盘图标**：切换语言时不再销毁重建托盘（销毁是异步的，会在通知区留下一个没有点击处理函数的图标），改为复用实例只重建菜单。

## 优化改进

- **右上角图标清空**：顶部栏只剩「待办」标题；列表头只剩标题、列表/看板切换与排序/分组选择。搜索、新建、同步、设置、隐藏、显示已完成、批量选择、更多、新建等 9 个按钮全部移除。
- 保留入口：新建任务用列内「添加任务」或快捷键 `N`；设置用图标栏底部齿轮或 `Ctrl+Shift+,`；搜索用 `Ctrl+Shift+F`；隐藏窗口用最小化或托盘菜单。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.5-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.5-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-0.2.5-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.5/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.5-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.5-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.4 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 图标：`.topbar` 内按钮数 `0`，`.title-row` 内按钮数 `2`（仅列表/看板切换），图标栏 9 项。
- 关闭：发送 `WM_CLOSE` 后 `IsWindow=True`、`IsWindowVisible=False`、进程存活 —— 窗口是隐藏而非销毁。
- 唤回：向托盘隐藏窗口投递真实的 `wmUserSystray(0x0401)` + `WM_BUTTONUP` 回调消息后，窗口恢复 `visible=True`。
- 运行时状态：`trayReady=true`、`windowAlive=true`、托盘菜单 10 项完整。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、61 个 vitest 用例、生产构建全部通过；实机静默安装为 `0.2.5`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.5)
