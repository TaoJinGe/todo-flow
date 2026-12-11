**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.22/docs/releases/v0.2.22/README.ja.md)

# Todo Flow v0.2.22

编辑浮窗里的「添加任务」条往下挪了一点，不再紧贴正文、占用正文的视觉空间。

## 新增功能

- 本版本无新增功能。

## 问题修复

- 本版本无问题修复。

## 优化改进

- **「添加任务」条与正文拉开间距**：原来它紧跟在正文下方（间距约 8px），看起来像正文的一部分、也压住了正文区。现在上边距 12px，与正文的实测间距由 8px 变为 **20px**，正文区域更松快，添加条也更好点。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.22-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.22-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-0.2.22-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.22/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.22-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.22-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.21 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只调整间距，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 实测正文底部到添加条顶部的间距为 **20px**（改前 8px），添加条位于 `y=281`。
- 截图核对：正文与「添加任务」条之间有明显留白，添加条不再看起来像正文的一部分。
- `vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.22`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.22)
