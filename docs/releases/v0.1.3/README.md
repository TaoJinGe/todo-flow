**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.1.3/docs/releases/v0.1.3/README.ja.md)

# Todo Flow v0.1.3

本版本精简界面结构并修复「已完成任务不显示」的问题。数据格式、同步协议与数据库结构未变化。

## 新增功能

- **侧栏只保留一个入口**：主导航精简为「待办」一项，点击直接进入全部任务；不再放今天/最近七天/收集箱/明天等重复入口。清单树与底部「已完成 / 回收站 / 同步状态」保留。
- **分组内已完成折叠**：看板每一列在待办之后增加分隔线与「已完成 N」，默认收起；展开后按完成时间倒序展示（最多 20 条），列头计数只统计未完成任务。
- **任务详情改为浮窗**：点击任务弹出居中浮窗（宽 560px）并带半透明遮罩，支持右上角关闭、Esc 与点击遮罩关闭；不再是右侧窄面板。

## 问题修复

- 修复「收件箱 / 今天 / 明天 / 最近七天」视图无法显示已完成任务的问题：这些查询分支把 `status = 'todo'` 写死，忽略了「包含已完成」参数，导致看板底部永远拿不到已完成任务。现已按参数决定。

## 优化改进

- 看板每列的已完成区只渲染最近 20 条，避免历史任务过多拖慢渲染；计数仍显示该列已完成总数。
- 任务详情浮窗复用原有详情组件，编辑、子任务、提醒、附件等功能无变化。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.1.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.1.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-0.1.3-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.1.3/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包，这些平台未完成实机验证，不做发布。

## 安装说明

1. 运行 `todoflow-0.1.3-windows-amd64-setup.exe`。
2. 首屏选择安装语言（默认跟随系统语言）。
3. 在「选择目标位置」页确认安装目录，默认 `C:\Program Files (x86)\Todo Flow`；需要装到其它盘时用右侧盘符下拉切换，或点「浏览」选择任意文件夹。
4. 点击「安装」；安装器需要管理员权限。
5. 静默安装：`todoflow-0.1.3-windows-amd64-setup.exe /S`（默认目录与系统语言）。
6. 绿色版：解压 `todoflow-0.1.3-windows-amd64.zip`，直接运行 `todoflow.exe`。
7. 首次启动会在 `%LOCALAPPDATA%\TodoFlow` 创建数据库与配置；账号可选，纯本地即可使用。

## 更新说明

- 从 v0.1.2 / v0.1.1 升级：直接安装本版覆盖即可，安装目录沿用上次记录的 `InstallLocation`，本地任务数据不受影响。
- 从 v0.1.0 升级：旧版装在 `C:\Program Files\Todo Flow\Todo Flow`，建议先在「应用和功能」卸载旧版，再安装本版。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256 完整性。

## 安全提示

- 所有附件均为本机原生环境构建，`SHA256SUMS.txt` 覆盖全部附件，下载后可自行校验。
- 安装包**未做代码签名**，Windows SmartScreen 可能提示未知发布者，请核对哈希后再运行。
- 同步服务端默认关闭注册（`ALLOW_REGISTRATION=false`），首次建号时临时开启，建号后请改回。
- 生产部署请用反向代理终止 TLS；服务端 JWT 密钥请使用至少 32 字符随机值，`docker/.env` 不得提交。

## 验证范围

- 用应用自带的 WebView2 CDP 通道驱动真实桌面界面并断言：侧栏导航项数量为 1 且文案为「待办」；收集箱列底部出现「已完成 N」且展开后条目正确；点击任务后浮窗显示、遮罩为 `rgba(17, 20, 26, 0.28)`、浮窗宽 560px；点关闭与按 Esc 后浮窗隐藏。
- 前端 `vue-tsc --noEmit` 0 错误、`vitest` 8 文件 61 测试通过、生产构建通过；`go vet` 与 `go test ./app/...` 全部通过。
- 实机静默安装到默认目录后 `todoflow.exe` 版本为 `0.1.3`，注册表 `DisplayVersion / InstallLocation` 正确；静默卸载后目录、注册表、快捷方式全部清除。
- 云端 CI（GitHub Actions）在发布提交上五个 job 全部通过。
- **未验证**：安装包代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.1.3)
