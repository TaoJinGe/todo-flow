**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.11/docs/releases/v0.2.11/README.ja.md)

# Todo Flow v0.2.11

细节打磨：添加任务条变浅并加宽，习惯图标不再和统计重复，图标栏悬停提示改为瞬间出现。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **「习惯」图标与「统计」重复**：两者原本都是柱状图，仅高度不同。习惯改为圆圈打勾，「统计」保留柱状图，八个小图标现在各自可辨。
- **图标栏悬停提示延迟**：原来用的是系统原生 `title` 提示，要停留约 1 秒才弹出。现在改为自绘提示，鼠标一移上去立即出现，位置跟随图标垂直居中，深色气泡、白色文字。

## 优化改进

- **添加任务条更浅**：底色从 `#f5f5f5` 改为 `#fafafa`（深色主题同步调浅），描边也相应减淡，不再显得比卡片重。
- **添加任务条加宽**：左右各向外扩 6px，比下方任务卡片略宽，视觉上与整列同宽；圆角由 7px 调整为 8px 与卡片一致。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.11-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.11-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-0.2.11-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.11/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.11-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.11-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.10 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改界面细节，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 添加任务条：`x` 从 68 变为 62、宽度从 266 变为 278（卡片仍为 68/266），底色 `rgb(250, 250, 250)`。
- 图标：习惯路径为圆圈打勾、统计为柱状图，两者不再相同；八项标签为 待办/日历/四象限/专注/习惯/统计/已完成/回收站/设置。
- 悬停提示：`mouseenter` 后 20ms 内 `.rail-tip` 已存在并显示「习惯」，`transition-duration` 为 `0s`，且按钮上已无原生 `title` 属性（不会出现双重提示）。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.11`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.11)
