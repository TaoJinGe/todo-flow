**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.7/docs/releases/v0.2.7/README.ja.md)

# Todo Flow v0.2.7

无边框窗口 + 自绘标题栏，看板列的「添加任务」移到列顶，分组名可直接点击改名。

## 新增功能

- **无边框窗口与自绘标题栏**：Windows / Linux 去掉系统外框，标题栏由界面自己绘制，右上角是最小化、最大化/还原、关闭三个按钮；**双击标题栏**可在最大化和还原之间切换。macOS 仍保留系统红绿灯与圆角。
- **标题栏关闭按钮遵循关闭设置**：点自绘的关闭按钮与点系统叉号行为一致，仍按「关闭窗口时」的设置执行（最小化到托盘 / 退出 / 每次询问）。
- **添加任务置顶**：看板每列的「添加任务」入口移到任务列表上方，长列表也不必滚到底部才能新增。
- **分组名就地改名**：按分组查看时，点击列标题即可直接编辑名称，回车保存、Esc 取消；系统分组（如「未分组」）不允许改名。

## 问题修复

- 本版本无 bug 修复。

## 优化改进

- 看板列样式抽到独立样式表，`BoardColumn` / `BoardView` 组件体积明显变小，便于后续维护。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.7-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.7-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-0.2.7-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.7/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.7-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.7-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.6 及更早版本升级：直接覆盖安装，数据不受影响。
- 界面变成无边框后，窗口的拖动区域是顶部标题栏；若发现某处拖不动窗口，请反馈具体位置。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 实机启动截图确认：无系统外框、自绘标题栏含 3 个窗口按钮、窗口标题「待办」正常、左侧图标栏完好。
- 每列顶部出现「添加任务」入口；分组模式下点击列标题进入就地改名。
- `go vet`、`go test ./...`、`gofmt`、`actionlint`、`vue-tsc`、61 个 vitest 用例、前端生产构建、5 个平台交叉编译全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.7`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.7)
