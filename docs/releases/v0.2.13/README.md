**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.13/docs/releases/v0.2.13/README.ja.md)

# Todo Flow v0.2.13

添加任务与添加分组的交互按滴答清单对齐：输入框不再发光、不再变大、宽度不超过下方任务卡片；「添加分组」变成与「添加任务」同款整条；悬停只作用在卡片和整条按钮上，列背景不再变色。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **添加任务输入框会「浮起来」**：点开输入后原本带有 `0 0 0 3px` 的蓝色外圈光晕，看起来像浮起或变大。现在聚焦只把边框从灰色换成蓝色，不发光、不改尺寸。
- **输入框比任务卡片宽**：之前左右各外扩 6px 导致蓝框超出卡片边缘。现在添加条与输入框宽度都严格等于卡片宽度（实测均为 266px，左边缘同为 68px）。
- **「添加分组」输入框过小**：原来只有 150×28，现在与「添加任务」完全同款：整条 266×32、圆角 8px、浅底细描边，聚焦同样只用蓝色边框。
- **「添加分组」少了加号图标**：`BoardView` 里漏了 `AppIcon` 的导入，`<AppIcon>` 被当成未知标签渲染成 `<appicon>`，图标从未显示。已补上导入。
- **整列悬停变色**：上一版把整列做了 `:hover` 背景，理解错了滴答清单的行为。现已移除，列背景始终透明（空列仍保留浅色底用于区分「这列还没有任务」）。

## 优化改进

- **悬停只作用于具体元素**：单张任务卡片悬停时改成更浅底色 + 加深描边；「添加任务」整条与「添加分组」整条悬停时整条变深，与滴答清单一致。
- **「添加分组」与列对齐**：整条按钮与各列「添加任务」处于同一水平线，宽度与列同宽，视觉上就是「再加一列」。
- 输入标题回车即可创建该分组，创建后新列自带「添加任务」整条，可直接往里加任务（创建逻辑沿用 v0.2.7，本次未改动）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.13-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.13-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-0.2.13-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.13/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.13-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.13-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.12 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改交互与样式，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测（点开添加任务输入框后）：卡片 `x=68 w=266`、添加条 `x=68 w=266`、输入框 `x=68 w=266 h=32`，三者左右完全对齐；输入框 `box-shadow: none`，聚焦边框 `rgb(59, 130, 246)`。
- 「添加分组」整条 `w=266 h=32`、背景 `rgb(250, 250, 250)`，`svg` 图标已真实渲染（此前是不存在的 `<appicon>` 标签）。
- 样式表检查：`.column:hover` 规则已不存在，列背景计算值为 `rgba(0, 0, 0, 0)`；`.card:hover` 同时带 `border-color` 与 `background`。
- 截图核对：输入框蓝框与下方卡片左右边缘齐平，无超出、无光晕。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet`、`go test ./app/...` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.13`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行；本机无法截图滴答清单做像素级对照，交互行为按用户描述实现。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.13)
