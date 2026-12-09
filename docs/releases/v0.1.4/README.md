**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.4/docs/releases/v0.1.4/README.ja.md)

# Todo Flow v0.1.4

本版本只调整任务勾选框样式：由圆形改为圆角方形，勾选后是蓝底白色对勾，与应用 logo 的方形圆角保持一致。数据与功能无变化。

## 新增功能

- 本版本无新增功能。

## 问题修复

- 修复「已完成」任务勾选框里对勾图标被 flex 压成 0 宽度、只看到纯色方块的问题（图标改为不可压缩）。

## 优化改进

- 任务勾选框由圆形改为 5px 圆角的方形，未选为细边框空心方框，完成后为蓝底白色对勾，与 logo 的方形圆角视觉统一。
- 日历任务胶囊里的小勾选框同步改为 4px 圆角方形。
- 勾选框增加悬停时边框变蓝的反馈。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.1.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.1.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-0.1.4-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.4/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包。

## 安装说明

1. 运行 `todoflow-0.1.4-windows-amd64-setup.exe`。
2. 首屏选择安装语言，目录页确认安装位置（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 静默安装：`todoflow-0.1.4-windows-amd64-setup.exe /S`。
4. 绿色版：解压 `todoflow-0.1.4-windows-amd64.zip`，运行 `todoflow.exe`。
5. 首次启动在 `%LOCALAPPDATA%\TodoFlow` 创建数据；账号可选。

## 更新说明

- 从 v0.1.3 及更早版本升级：直接安装本版覆盖即可，`InstallLocation` 与本地数据不受影响。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。
- 生产部署请用反向代理终止 TLS，JWT 密钥使用 32 字符以上随机值。

## 验证范围

- 通过 WebView2 CDP 驱动真实界面并放大截图确认：未勾选为圆角方框、已勾选为蓝底白色对勾（图标 11×11 正常渲染，此前宽度为 0）。
- `vue-tsc --noEmit` 0 错误、生产构建通过；`go vet` 与 `go test ./app/...` 通过。
- 实机静默安装后 `todoflow.exe` 版本为 `0.1.4`，卸载后目录与注册表清空。
- 云端 CI 在发布提交上五个 job 全部通过。
- **未验证**：安装包代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.4)
