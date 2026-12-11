**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.17/docs/releases/v0.2.17/README.ja.md)

# Todo Flow v0.2.17

撤销上一版加的列内分割线，改回正确做法：整列不再涂灰，「添加任务」是一条浅灰条，下面直接是纯白，靠底色差自然分隔。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **整列被涂成灰色**：上一版为了做出分隔，把空分组整列铺了 `#f7f7f7` 底色，结果「添加任务」条、空列提示和任务区全在一个灰块里，边界反而更不清晰。现已去掉整列底色，列背景恢复为纯白。
- **多余的分割线**：上一版在「添加任务」下方画了一条 1px 边线，这不是需求要的效果，已移除。

## 优化改进

- 「添加任务」条改为**无描边的浅灰条**（`--bg-sidebar`），下方是纯白背景，靠「浅灰 → 纯白」的色差自然分隔，与滴答清单一致；悬停时整条再加深一档。
- 空分组不再有整块灰底，只有「暂无任务」文字，和普通列视觉一致。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.17-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.17-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-0.2.17-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.17/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.17-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.17-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.16 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改列内配色与描边，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 计算样式实测：列背景 `rgba(0, 0, 0, 0)`（透明）、`.add-block` 边框 `0px`（无分割线）、「添加任务」条底色 `rgb(247, 247, 247)`、无描边（`box-shadow: none`）、页面底色 `rgb(255, 255, 255)`。
- 空列模拟（加 `empty` 类）：同样为透明背景，不再是整块灰。
- 截图核对：浅灰条与下方白色卡片之间有明确的白色间隔，无任何线条。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.17`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.17)
