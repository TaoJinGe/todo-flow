**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.9/docs/releases/v0.2.9/README.ja.md)

# Todo Flow v0.2.9

任务卡片上不再出现「已逾期」字样：过去日期直接显示具体日期（如「12月7日」），逾期只靠文字变红表达。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **不再显示「已逾期」**：此前逾期任务的日期位置会整段替换成「已逾期」三个字，反而看不到实际是哪一天。现在直接显示具体日期，并用红色区分逾期。
- 「昨天」也改为显示具体日期，避免同一天在不同位置出现两种写法。

## 优化改进

- 逾期展示统一为「日期 + 红色」：看板卡片、列表行、四象限、搜索结果保持一致。
- 「今天 / 明天」仍保留友好写法，其余日期一律显示为「M月D日」或带年份的完整日期。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.9-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.9-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-0.2.9-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.9/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.9-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.9-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.8 及更早版本升级：直接覆盖安装，数据不受影响。
- 只改日期文案与配色，任务数据、同步协议与设置项均未变化。
- 按到期日分组时，列表头仍然是「已逾期 / 今天 / 明天 / 最近七天」这类分组名，那是对任务的分组归类，不是单条任务的日期文案。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测：看板 6 个日期胶囊文案为 `12月7日` 这类具体日期，逾期文字颜色 `rgb(229, 72, 77)`，整页文本中已无「已逾期」。
- 实机截图确认卡片左下角显示红色日期，无「已逾期」字样。
- `vue-tsc`、61 个 vitest 用例、前端生产构建通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.9`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.9)
