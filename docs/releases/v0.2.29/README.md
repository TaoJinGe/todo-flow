**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.29/docs/releases/v0.2.29/README.ja.md)

# Todo Flow v0.2.29

看板列可以拖着左右换位置了，带吸附落点提示，松手即生效并保存顺序。

## 新增功能

- **拖拽列排序**：按住列标题左右拖动，就能调整各列顺序；按清单分组、按分组分组都支持。
- **吸附落点**：拖动时鼠标在哪一列上，会按光标在该列的左右半边，在对应一侧显示一条主色竖条（带发光），松手就把列插到那里——左半边插到该列前面，右半边插到后面。
- **拖动反馈**：被拖的列半透明并轻微缩小，拖影使用列本身，落点更直观。
- **顺序持久化**：松手后立即写库（清单走 `lists.reorder`，分组走 `sections.reorder`），重启后保持。

## 问题修复

- **之前只有按清单分组能拖列**：拖动能力被限制在 `groupBy === 'list'`，按分组时完全不能拖。现在两种分组方式都启用。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.29-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.29-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-0.2.29-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.29/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.29-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.29-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.28 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改看板列的拖拽与排序，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 模拟拖拽实测（CDP 构造 dragstart/dragover/drop）：起始顺序 `[Inbox, 项目看板4978, 导入清单, 导入日历]`；把 Inbox 拖到第 3 列右半边，落点类名为 `column drop-after`，松手后顺序变为 `[项目看板4978, 导入清单, Inbox, 导入日历]`。
- 吸附提示：拖到某列左半边时类名为 `column drop-before`，被拖列同时带 `dragging` 类（半透明 + 缩放）。
- 测试后已把列顺序还原为原始状态，未留下副作用。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标拖拽在 WebView2 下的手感（已用合成事件覆盖逻辑路径）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.29)
