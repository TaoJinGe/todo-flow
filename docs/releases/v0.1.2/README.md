**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.2/docs/releases/v0.1.2/README.ja.md)

# Todo Flow v0.1.2

本版本修复 v0.1.1 安装程序的两个缺陷。桌面端功能、数据格式、同步协议与数据库结构均未变化。

## 新增功能

- 本版本无新增功能，只修复安装程序缺陷。

## 问题修复

- **修复：在目录页从下拉里选了其它盘符，左侧路径不变。**
  原因：下拉的选择变更通知触发时，组合框的文本尚未更新，程序读到的是旧盘符，于是算出的路径与原来相同。现改为按“选中项索引”推导盘符，与列表填充规则一致。
  现象对照：v0.1.1 中下拉显示 `D:` 但路径仍为 `C:\Program Files (x86)\Todo Flow`；修复后两者同步变为 `D:\Program Files (x86)\Todo Flow`。
- **修复：盘符下拉里的文字可以被划选变蓝。**
  原因：下拉框使用了可编辑样式。现改为“只能从列表选择”的样式，文字不可编辑、不会被划选，点击展开列表、点一下即切换。

## 优化改进

- 盘符切换逻辑改为不依赖界面文本，避免不同 Windows 消息时序下的不确定行为。
- 安装包版本号继续由构建变量统一注入（本版 `0.1.2`）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.1.2-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.1.2-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-0.1.2-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.2/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包，这些平台未完成实机验证，不做发布。

## 安装说明

1. 运行 `todoflow-0.1.2-windows-amd64-setup.exe`。
2. 首屏选择安装语言（默认跟随系统语言）。
3. 在“选择目标位置”页确认安装目录，默认 `C:\Program Files (x86)\Todo Flow`；需要装到其它盘时，点右侧盘符下拉，从列表里选一个盘，路径会同步变成 `<盘符>:\Program Files (x86)\Todo Flow`；也可以点“浏览”选择任意文件夹。
4. 点击“安装”；安装器需要管理员权限。
5. 静默安装：`todoflow-0.1.2-windows-amd64-setup.exe /S`（默认目录与系统语言）。
6. 绿色版：解压 `todoflow-0.1.2-windows-amd64.zip`，直接运行 `todoflow.exe`。
7. 首次启动会在 `%LOCALAPPDATA%\TodoFlow` 创建数据库与配置；账号可选，纯本地即可使用。

## 更新说明

- 从 v0.1.1 升级：直接安装 v0.1.2 覆盖即可，安装目录会沿用上次记录的 `InstallLocation`；卸载 v0.1.1 不会删除 `%LOCALAPPDATA%\TodoFlow` 中的任务数据。
- 从 v0.1.0 升级：v0.1.0 装在 `C:\Program Files\Todo Flow\Todo Flow`，建议先在“应用和功能”里卸载旧版，再安装本版（默认 `C:\Program Files (x86)\Todo Flow`），避免两份程序并存。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256 完整性。

## 安全提示

- 所有附件均为本机原生环境构建，`SHA256SUMS.txt` 覆盖全部附件，下载后可自行校验。
- 安装包**未做代码签名**，Windows SmartScreen 可能提示未知发布者，请核对哈希后再运行。
- 同步服务端默认关闭注册（`ALLOW_REGISTRATION=false`），首次建号时临时开启，建号后请改回。
- 生产部署请用反向代理终止 TLS；服务端 JWT 密钥请使用至少 32 字符随机值，`docker/.env` 不得提交。

## 验证范围

- `makensis 3.13` 编译通过，安装包版本信息为 `0.1.2`。
- **真实鼠标点击**（`SetCursorPos` + `mouse_event`，不使用合成窗口消息）验证盘符切换：`C:` ↔ `E:` 双向均正确，路径只变盘符；下拉文字不可划选（`CBS_DROPDOWNLIST`）。
- 实机静默安装到默认目录后 `todoflow.exe` 版本为 `0.1.2`，注册表 `DisplayVersion/InstallLocation` 正确；静默卸载后目录、注册表、快捷方式全部清除。
- 云端 CI（GitHub Actions）在发布提交上五个 job 全部通过。
- **未验证**：安装包代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.2)
