**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.10/docs/releases/v0.2.10/README.ja.md)

# Todo Flow v0.2.10

操作与外观优化：看板支持 Shift + 滚轮横向滚动，左侧图标栏贴到窗口最顶部，logo 统一为同一个 svg 源，任务栏图标补齐。

## 新增功能

- **Shift + 滚轮横向滚动看板**：按住 Shift 滚动滚轮，向下滚内容往左走（看更右边的列），向上滚往右走。不按 Shift 时保持原来的纵向滚动。

## 问题修复

- **任务栏图标缺失**：Wails 在 Windows 上把窗口类图标固定成系统通用的「白纸」图标，可执行文件里虽然有正确图标，窗口却没用上。现在启动时显式把 exe 内嵌图标通过 `WM_SETICON` 设到大/小图标，并声明 `AppUserModelID`，任务栏、Alt+Tab 都会显示应用自己的图标。
- **macOS 图标资源里残留模板图标**：`build/appicon.icon/Assets/wails_icon_vector.svg` 原本是 Wails 模板的「W」字形，现已替换为本项目 logo，避免 macOS 打包时生成错误的图标。

## 优化改进

- **左侧图标栏贴到窗口最顶部**：去掉图标栏右侧分隔线与内边距，图标栏从窗口左上角一直贯穿到底部，顶部 logo 就在窗口左上角，不再像「网页里的一个框」。
- **去掉重复标题**：顶部标题栏已经显示当前页面名，内容区里那个同名大标题已删除，界面只剩一处标题。
- **顶部栏与内容同色**：去掉标题栏的底色与分隔线，标题栏只保留窗口按钮与拖动区域。
- **logo 统一同源**：界面内的 logo 改为直接引用 `frontend/src/assets/logo.svg`，托盘与任务栏图标由同一张图生成的 `build/windows/icon.ico`，三处外观一致。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.10-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.10-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-0.2.10-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.10/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.10-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.10-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.9 及更早版本升级：直接覆盖安装，数据不受影响。
- 若任务栏仍显示旧图标，是 Windows 图标缓存导致，重启资源管理器或重新登录即可刷新。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- Shift + 滚轮：临时制造横向溢出后实测，向下滚 `scrollLeft 0 → 200`，向上滚 `200 → 80`，不按 Shift 时 `scrollLeft` 保持 0（不会误触横向滚动）。
- 布局：图标栏 `x=0, y=0, 高度=窗口高度`，内容区标题只剩一处（`.view-head h2` 数量为 0）。
- logo：界面内 `<img>` 元素引用 `logo.svg`（打包后为内联 data URI），与托盘/任务栏同源。
- 窗口图标：`WM_GETICON(ICON_BIG)` 返回非零句柄，说明窗口图标已被替换；exe 图标资源提取后为本项目蓝色对勾。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：任务栏图标的肉眼效果（本机无法截取交互桌面）、代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.10)
