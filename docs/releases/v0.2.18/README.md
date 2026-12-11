**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.18/docs/releases/v0.2.18/README.ja.md)

# Todo Flow v0.2.18

点击分组名就地改名的输入框，现在与「添加分组」的起名框完全一致。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **改名框又小又黑**：列标题的改名输入框没有写 `type="text"`，因此项目里的输入框基础样式（背景、1px 边框、圆角、内边距、`outline: none`）全都没匹配上，一直在用浏览器默认的 `inset` 粗边框与 `outline: auto`，看起来像一个突兀的小黑框。现已补上 `type="text"`，并沿用「添加分组」输入框的尺寸：高 30px、内边距 `0 9px`、圆角 8px、字号 12px。
- **「添加分组」输入框同样存在该隐患**：一并补上 `type="text"`，两者现在真正同款。

## 优化改进

- 改名框在列头内横向自适应（`flex: 1`），宽度随列宽变化，不再是固定 130px。
- 聚焦时与添加分组框一致：只把边框变成主色，没有外圈光晕。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.18-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.18-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-0.2.18-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.18/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.18-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.18-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.17 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改输入框样式，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 两个输入框的实测计算样式完全一致：高 30px、内边距 `0 9px`、圆角 8px、字号 12px、白底、`0.8px solid` 边框、聚焦色 `rgb(59,130,246)`、`box-shadow: none`、`outline: none`、`type="text"`。
- 宽度差异符合预期：改名框 190px（填满列头剩余空间），添加分组框 266px（整列宽）。
- 截图核对：改名框与添加分组框的边框、圆角、字号相同，不再出现粗黑边。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.18)
