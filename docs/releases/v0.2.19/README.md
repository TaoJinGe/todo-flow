**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.19/docs/releases/v0.2.19/README.ja.md)

# Todo Flow v0.2.19

任务详情只剩「标题 + 日期 + 正文」，正文里直接能写可勾选的待办行；同时删掉 5 个已无入口的组件。

## 新增功能

- **正文里的待办行**：任务详情现在是一篇文档——上面是标题，中间是正文（可写说明/笔记），下面直接是缩进的待办行，每行带勾选框，勾掉即完成。末尾一行「+ 添加子任务」点一下就能继续往下写，回车即新增，像在同一篇笔记里加待办。

## 问题修复

- **「更多」折叠区已移除**：上一版把提醒、附件、清单/优先级/四象限/标签收进了「更多」，但这些都是冗余入口（优先级、移动清单、日期在右键菜单里已经有了）。现在整块删掉，浮窗只剩标题、日期、正文、待办行四段。
- **删除无入口的组件**：`ReminderList`、`AttachmentList`、`DetailSchedule`、`TagPicker`、`TimePickerPopover` 共 5 个文件已无任何引用，全部删除；连带 `TaskDetail` 里的相关导入与状态一并清掉。

## 优化改进

- 详情面板的标题直接就是看板上那条待办的名字，点进去即可改。
- 待办行缩进对齐正文，视觉上是同一篇文档的一部分，不再是独立的「子任务区块」。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.19-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.19-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-0.2.19-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.19/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.19-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.19-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.18 及更早版本升级：直接覆盖安装，数据不受影响。
- **能力变化**：提醒、附件、标签、四象限的设置入口已随组件一起移除，界面里无法再新增或编辑它们。后端数据结构、同步协议与已存在的数据都没有改动，这些字段仍然完整保留；如果你需要找回其中某一项，告诉我，我可以把它挂到右键菜单里。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 详情面板实测子节点为 `["title-block","due-row","notes-input","checklist"]`，`.more-toggle` 已不存在。
- 正文待办行实测：点「添加子任务」→ 输入「验证正文待办」→ 回车，新行出现在正文下方且带勾选框；随后删除该行，测试数据已清理。
- 布局实测：待办容器 `x=507 w=522`、输入框 `x=539 w=486`，均在浮窗内不溢出。
- 全局扫描：`views/` 无孤立文件；`components/` 删除后 5 个组件在 `src` 内的引用数均为 0。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.19`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.19)
