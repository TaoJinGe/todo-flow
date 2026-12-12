**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.35/docs/releases/v0.2.35/README.ja.md)

# Todo Flow v0.2.35

修掉 v0.2.34 带来的两个回归：设置悬浮窗背后看不到页面、以及列菜单点任何一项都没反应（包括空列删除）。

## 问题修复

- **设置窗口四周是纯白、看不到当前页面**：我上一版把 `<SettingsOverlay>` 插在了 `v-if="!ready"` 和 `v-else` 之间，把 Vue 的 `v-if/v-else` 链打断了——设置一打开，背后那个 `.app` 就不再渲染。现在浮层移到 `.app` 内部末尾，页面照常渲染，只盖一层 18% 的暗色遮罩（与滴答清单一致）：背后内容看得见，但点一下就退出设置。
- **列菜单点了没反应**：菜单组件的 `run()` 先发 `close` 再发动作事件，父级收到 `close` 就把 `colMenu` 清空了，动作读到的 key 变成空字符串直接返回——所以「编辑 / 清空本列 / 隐藏本列 / 删除本列」全部无效，空列删除自然也没反应。现在先派发动作、再关闭菜单。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.35-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.35-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-0.2.35-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.35/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.35-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.35-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.34 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改浮层挂载位置与菜单事件顺序，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 设置浮层：打开后 `.app` 仍在 DOM 中（`appBehind: true`），背后看板 4 列可见，遮罩为 `rgba(15,18,22,0.18)`；点背后区域关闭、按 `Esc` 关闭均实测通过。
- 列菜单：新建一个空列（0 条任务）→ 右键菜单项 `["编辑","清空本列","隐藏本列","删除本列"]` → 点「删除本列」弹出「将删除清单「tf空列测试」及其中的 0 条任务（进回收站，可恢复）」→ 确认后该列消失（`stillThere: false`）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.35)
