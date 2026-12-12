**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.36/docs/releases/v0.2.36/README.ja.md)

# Todo Flow v0.2.36

看板底部滚动条加粗并改成按需出现；列与列之间的空白处现在可以按住拖动，像拖画布一样左右平移。

## 新增功能

- **空白处按住拖动平移**：在列与列之间的缝隙、列体下方空白、看板右侧空白上按下左键并水平拖动，整个看板跟着手指走（往左拖 → 内容往左，`scrollLeft` 变大），等价于「按住画布拖动」。
  - 卡片、列标题、按钮、输入框、正文行等交互元素不受影响，仍然正常点击；
  - 拖动中光标变为抓手（grabbing），松手恢复。
- **底部横向滚动条按需显示并加粗**：
  - 默认完全隐藏（透明），不占视觉；
  - **鼠标移动到看板底部 56px 以内**时淡入；
  - **正在拖动平移**时保持显示；
  - **按住 Shift + 滚轮**横向滚动时显示，停止 1 秒后淡出；
  - 滑块高度从 10px 提高到 **16px**，带 4px 内边距和圆角，比之前更明显、更好抓。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.36-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.36-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-0.2.36-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.36/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.36-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.36-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.35 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只动看板交互与样式，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 平移：在列间缝隙 `pointerdown` 后，`.scroller` 同时带上 `bar-visible` 与 `panning` 两个类；向左拖 220px 后 `scrollLeft` 由 `0` 变为 `173.6`（被 `scrollWidth-clientWidth=174` 夹住），松手后保持。
- 滚动条显隐：鼠标在中部时无 `bar-visible`；移到距底部 20px 时出现；`pointerleave` 后消失；派发 `shiftKey` 的 `wheel` 事件后重新出现；实测滚动条高度为 `16px`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：Windows 触控板惯性滚动下的手感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.36)
