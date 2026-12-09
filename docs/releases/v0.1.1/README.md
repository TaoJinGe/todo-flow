**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.1/docs/releases/v0.1.1/README.ja.md)

# Todo Flow v0.1.1

本版本只改安装程序，桌面端功能与 v0.1.0 一致；数据格式、同步协议、数据库结构均未变化。

## 新增功能

- **安装语言可选择**：安装向导第一步可选 简体中文 / English / 繁體中文 / 日本語 / Español，默认跟随系统语言（中文系统默认简体中文）。选择其它语言后安装器会以该语言重启一次，随后所有页面与按钮均为该语言。
- **安装盘符可选择**：目录页新增盘符下拉框，只列出本机真实存在的固定磁盘与可移动磁盘（光驱、`subst` 虚拟盘不会出现）；切换盘符后路径自动变为 `<盘符>:\Program Files (x86)\Todo Flow`，只替换盘符，其余目录不变。
- **可用空间提示**：目录页实时显示目标磁盘剩余空间，切换盘符时同步刷新。

## 问题修复

- 修复安装界面此前全英文的问题：语言选择、欢迎页、目录页、完成页与提示文本均已本地化。
- 修复卸载后残留空目录的问题（卸载程序工作目录仍在安装目录内导致无法删除）。

## 优化改进

- 默认安装位置改为 `C:\Program Files (x86)\Todo Flow`，与安装向导展示一致。
- 安装时写入 `InstallLocation` 注册表项，再次安装会默认沿用上次选择的位置。
- 安装包版本号改由构建变量统一注入，避免安装包版本与程序版本不一致。
- 安装/卸载的静默模式（`/S`）保持可用，且静默安装不会弹出语言选择。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.1.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.1.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-0.1.1-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.1/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包，这些平台未完成实机验证，不做发布。

## 安装说明

1. 运行 `todoflow-0.1.1-windows-amd64-setup.exe`。
2. 首屏选择安装语言；如需换语言，选好后安装器会自动重启一次。
3. 在“选择目标位置”页确认安装目录，默认 `C:\Program Files (x86)\Todo Flow`；需要装到其它盘时用右侧下拉切换盘符，或点“浏览”选择任意文件夹。
4. 点击“安装”开始；安装器需要管理员权限。
5. 静默安装：`todoflow-0.1.1-windows-amd64-setup.exe /S`（使用默认目录与系统语言）。
6. 绿色版：解压 `todoflow-0.1.1-windows-amd64.zip`，直接运行 `todoflow.exe`。
7. 首次启动会在 `%LOCALAPPDATA%\TodoFlow` 创建数据库与配置；可选账号，纯本地即可使用。

## 更新说明

- 从 v0.1.0 升级：直接安装 v0.1.1 即可，程序功能与数据格式不变。
- **注意安装位置变化**：v0.1.0 装到 `C:\Program Files\Todo Flow\Todo Flow`，v0.1.1 默认装到 `C:\Program Files (x86)\Todo Flow`。升级前建议先在 Windows“应用和功能”里卸载旧版，再安装新版，避免两份程序并存；卸载不会删除 `%LOCALAPPDATA%\TodoFlow` 中的任务数据。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256 完整性。

## 安全提示

- 所有附件均为本机原生环境构建，`SHA256SUMS.txt` 覆盖全部附件，下载后可自行校验。
- 安装包**未做代码签名**，Windows SmartScreen 可能提示未知发布者，请核对哈希后再运行。
- 同步服务端默认关闭注册（`ALLOW_REGISTRATION=false`），首次建号时临时开启，建号后请改回。
- 生产部署请用反向代理终止 TLS；服务端 JWT 密钥请使用至少 32 字符随机值，`docker/.env` 不得提交。

## 验证范围

- `makensis 3.13` 编译通过（5 个语言表、4 个页面），安装包版本信息为 `0.1.1`。
- 实机截图验证：语言选择页（简体中文默认，按钮“确定/取消”）、目录页默认 `C:\Program Files (x86)\Todo Flow`、切换盘符后路径仅盘符变化、选择 English 后整体界面为英文。
- 实机静默安装到默认目录后 `todoflow.exe` 版本为 `0.1.1`，注册表 `DisplayName/DisplayVersion/InstallLocation` 正确；静默卸载后目录、注册表、快捷方式全部清除。
- 云端 CI（GitHub Actions）在发布提交上五个 job 全部通过。
- **未验证**：安装包代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.1)
