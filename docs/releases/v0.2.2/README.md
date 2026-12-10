**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.2/docs/releases/v0.2.2/README.ja.md)

# Todo Flow v0.2.2

安装完成页的「立即运行 Todo Flow」改为**默认勾选**：装完点完成就直接打开软件；想先不启动，取消勾选即可。其余功能与 v0.2.1 一致。

## 新增功能

- 安装完成页「立即运行 Todo Flow」默认勾选（此前默认不勾选）。

## 问题修复

- 本版本无 bug 修复。

## 优化改进

- 保持取消勾选的能力：不想要自动启动时，把勾去掉再点「完成」。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-0.2.2-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.2/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.2-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」，直接点「完成」即可启动。
4. 静默安装：`todoflow-0.2.2-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.1 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 安装器 UI 自动化：完成页勾选框默认状态 `BM_GETCHECK=1`；直接点「完成」后进程数为 1（自动启动）。
- 静默安装为 `0.2.2`，卸载后目录与注册表清空；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.2)
