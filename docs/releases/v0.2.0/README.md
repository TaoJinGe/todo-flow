**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.0/docs/releases/v0.2.0/README.ja.md)

# Todo Flow v0.2.0

界面结构精简版：应用收敛为「待办」单页看板，并修复托盘重复图标与勾选框比例。数据格式、同步协议与数据库结构未变化。

## 新增功能

- **单页待办看板**：打开应用直接进入「待办」页，看板一列 = 一个清单，列内仍是任务卡片；可在顶部工具栏切换分组维度、排序与列表/看板模式。
- **安装完成页可勾选启动**：安装向导最后一步新增「立即运行 Todo Flow」勾选项，默认不勾选；勾选后点击完成会直接启动软件。

## 问题修复

- 修复系统托盘同时出现两个图标：启动时窗口创建已建立托盘，紧接着应用全部设置时 `general.language` 又触发一次重建，而 Wails 的托盘注册延迟到 `app.Run`，先销毁再新建会残留一个无法移除的图标。现改为语言未变化时不重建（实测启动只创建一次）。
- 修复任务勾选框偏扁：`box-sizing: border-box` 后恢复 18×18（此前实际为 21.6×18）。

## 优化改进

- 左侧仅保留 50px 图标栏：logo、待办、底部 已完成 / 回收站 / 设置；展开式侧栏（新建任务、待办、清单树、同步状态）整体移除。
- 今天 / 明天 / 最近七天 / 日历 / 四象限 / 专注 / 习惯 / 统计等入口从界面移除，旧路径统一跳回待办页；对应视图代码保留，便于后续恢复。
- 新建任务改用顶栏 **+** 按钮与快捷键 **N**；同步状态在「设置」中查看。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.0-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.0-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-0.2.0-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.0/SHA256SUMS.txt) |

本版本**不提供** macOS / Linux 桌面端、Windows ARM64 安装包。

## 安装说明

1. 运行 `todoflow-0.2.0-windows-amd64-setup.exe`。
2. 首屏选择安装语言，目录页确认位置（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 安装完成页可按需勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.0-windows-amd64-setup.exe /S`。
5. 绿色版：解压 `todoflow-0.2.0-windows-amd64.zip` 后运行 `todoflow.exe`。

## 更新说明

- 从 v0.1.x 升级：直接安装覆盖即可，`InstallLocation` 与本地数据不受影响。
- **界面变化较大**：原有侧栏与多视图入口已移除，所有任务现在按清单分列展示在同一个看板里；数据未删除、未迁移。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。
- 生产部署请用反向代理终止 TLS，JWT 密钥使用 32 字符以上随机值。

## 验证范围

- UI（WebView2 CDP）：路由为 `/`、看板 4 列（Inbox / 项目看板4978 / 导入清单 / 导入日历）、展开侧栏已不存在、图标栏 4 个按钮、勾选框实测 `18×18`。
- 托盘：修复前启动记录两次托盘创建，修复后仅一次。
- 安装器：完成页出现「立即运行 Todo Flow」且默认未勾选；未勾选点完成进程数为 0，勾选后点完成进程数为 1。
- `vue-tsc --noEmit` 0 错误、`vitest` 61 测试通过、生产构建通过；`go vet` 与 `go test ./app/...` 通过；云端 CI 五个 job 全绿。
- **未验证**：安装包代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.0)
