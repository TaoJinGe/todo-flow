**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.21/docs/releases/v0.2.21/README.ja.md)

# Todo Flow v0.2.21

编辑浮窗按你的四条反馈调整：去掉标题前的勾选、添加条挪到待办行上方、正文可滚动、日期做成明显的胶囊按钮。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **标题前多余的勾选框**：编辑浮窗的标题行原本带一个圆形勾选框，与「编辑任务」的语义不符（勾选是列表/看板上的操作），已移除。标题只保留文字，点击即可编辑。
- **「添加任务」条位置**：原来在子任务列表最下面，现在移到**子任务上方**，紧接着正文；新加的子任务出现在它下面。
- **正文过长没有滚动条**：正文输入框此前只长到 420px 且 `overflow: hidden`，内容一多就被截断、看不到后面的文字。现在高度上限 320px，超出部分在框内滚动（右侧出现滚动条），弹窗本身不会被撑爆。
- **编辑浮窗里日期不显眼**：日期原来是一段 11px 的浅灰小字，没设置日期时几乎看不见。现在做成带描边的胶囊按钮（与看板上日期胶囊同一套组件），没日期时显示「设置日期」，点开是同一个日期选择器，可直接在浮窗里设置到期日。

## 优化改进

- 正文增加了 `word-break`，超长中文/英文串也会正常换行，不再横向溢出。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.21-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.21-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-0.2.21-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.21/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.21-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.21-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.20 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只调整编辑浮窗的布局与样式，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 浮窗结构实测 `["title-block","due-row","notes-input","checklist"]`；标题行内 `.checkbox` 数量为 0。
- 顺序实测：`checklist` 的第一个子元素就是添加条（点开后为输入框），待办行排在其后。
- 正文实测：`overflow-y: auto`、`max-height: 320px`。
- 日期实测：`.due-row .due` 文本为「12月7日」，边框 `solid 0.8px`（有描边的胶囊）。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.21`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.21)
