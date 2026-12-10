**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.8/docs/releases/v0.2.8/README.ja.md)

# Todo Flow v0.2.8

看板视觉对齐：去掉卡片左侧的红色竖条，逾期只用日期变红表示；「添加任务」改成有底色的整条按钮。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **去掉卡片左侧红条**：此前逾期任务的看板卡片带一条 3px 红色左边框、列表行带一条内阴影红条，视觉上像「报错」。现在卡片与列表行不再有红条，逾期只通过左下角日期文字变红表示。
- 逾期日期颜色保持不变（红），非逾期日期恢复为灰色，两者对比更清晰。

## 优化改进

- **「添加任务」改成整条按钮**：每列顶部的新增入口延伸为占满列宽的浅灰底条，带细描边与圆角；悬停时底色加深、文字加深。在白色列与浅灰空列上都能清楚读出来，层级与滴答清单一致。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.8-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.8-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-0.2.8-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.8/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.8-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.8-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.7 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改样式，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测：卡片左边框宽度 `0.8px`（普通描边，不再有 3px 红条）、卡片无红色投影；逾期日期文字颜色 `rgb(229, 72, 77)`。
- 「添加任务」条：背景 `rgb(245, 245, 245)`、内描边 1px、圆角 7px，悬停时底色变深。
- 实机截图确认看板四列顶部都是灰底添加条，卡片左侧干净。
- `vue-tsc`、61 个 vitest 用例、前端生产构建通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.8`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.8)
