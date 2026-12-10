**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.15/docs/releases/v0.2.15/README.ja.md)

# Todo Flow v0.2.15

任务详情全面简化：标题 + 日期 + 正文 + 子任务；子任务可以拖进拖出，任务之间也能互相拖拽变成子任务。

## 新增功能

- **任务之间拖拽成子任务**：把一张任务卡片拖到另一张卡片上松手，它就成为那张卡片的子任务，并自动对齐到对方的清单。
- **子任务可拖出**：在详情面板里把子任务行拖到看板任意一列，它会脱离原任务、重新变回列表里的独立待办。
- **拖进来变子任务**：把任意任务（看板卡片或子任务行）拖到详情面板的「子任务」区域，它就会挂到当前任务下面。

## 问题修复

- **卡片拖不动**：`BoardColumn` 里早前改布局时把 `.drag-item` 上的 `@dragstart` / `draggable` 绑定弄丢了，看板卡片实际上一直拖不起来（拖拽函数还在，只是没接上）。现已恢复，并补上 `dragend` 收尾，避免拖拽状态残留。

## 优化改进

- **详情面板极简化**：原来一屏塞着标题、日期、备注、子任务、提醒、附件、移动到清单、优先级、四象限、标签十来个区块。现在只留
  - 标题（可就地编辑）
  - 日期
  - 正文（一个无边框、随内容长高的文本框）
  - 子任务
  - 「更多」折叠区：提醒、附件、清单/优先级/四象限/标签
- **正文去掉「编辑 / 预览」双标签**：直接就是一个文本框，输入即存（500ms 防抖 + 失焦落盘），不再需要先点「编辑」。
- 优先级、移动清单、日期这些高频操作已在右键菜单里，详情面板不再重复堆叠。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.15-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.15-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-0.2.15-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.15/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.15-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.15-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.14 及更早版本升级：直接覆盖安装，数据不受影响。
- 提醒、附件、清单/优先级/四象限/标签并未移除，只是收进了「更多」折叠区。
- 任务数据结构新增的只有父子关系，同步协议沿用既有 `parentId` 字段，无协议变更。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 详情面板结构实测为 `["title-block","due-row","notes-input","subtasks","more-toggle"]`，正文为 `textarea.notes-input`，其余区块只在展开「更多」后出现。
- 卡片拖卡片：把任务 A 拖到任务 B 上，A 从看板消失（已成为 B 的子任务）。
- 子任务拖出：打开 B 的详情，把 A 的子任务行拖到第一列，A 重新出现在看板上（`parentId` 已清空），测试数据已恢复原位。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet`、`go test ./app/...` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.15`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行；真实鼠标拖拽手感（CDP 用合成 DragEvent 验证逻辑，不是真人拖拽）。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.15)
