**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.25/docs/releases/v0.2.25/README.ja.md)

# Todo Flow v0.2.25

三处看板问题的修复：可以右键删除整列（连任务一起进回收站）、列宽固定不再被挤窄、鼠标停在某列上滚轮即可上下滚动。

## 新增功能

- **右键删除整列**：在列的标题上右键 →「删除本列」。会弹出确认框，写明将删除该清单及其中的 N 条任务，确认后**任务进回收站可恢复**，清单本身移除。列标题右侧的 `⋯` 菜单里也有同一项。

## 问题修复

- **空列被挤窄**：列宽改为 `flex: 0 0 auto` + 固定高度约束，任何列（包括没有任务的空列）都保持设置里的列宽，不再随内容收缩。
- **列内滚轮不生效**：根因在布局层——内容区 `.content` 没有高度约束，看板、列、列体一路被内容撑到 2900px 高，`overflow-y: auto` 自然永远不触发。给内容区补上 `flex: 1 1 auto; min-height: 0; overflow: hidden`，并让列体 `flex: 1 1 auto; min-height: 0` 后，列体高度被窗口限制、内容超出即出现滚动条。实测列体 `clientHeight 694 / scrollHeight 2885`，真实滚轮输入 `scrollTop 0 → 400 → 800`。
- **看板列被纵向拉伸**：滚动容器由 `align-items: flex-start` 改为 `stretch`，列与可视区同高，滚动交给列体自己处理。

## 优化改进

- 删除清单走新的 `ListService.DeleteWithTasks`，在一个事务里把任务、分组、清单一起软删除并写入同步变更，收藏箱仍然禁止删除。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.25-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-0.2.25-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.25-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-0.2.25-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.25/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.25-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.25-windows-amd64-setup.exe /S`。

## 清理误导入的那一列

装上本版后：在 `Inbox` 列的标题上右键 →「删除本列」→ 确认（会提示该列的任务数量，任务进回收站）。之后再按 设置 → 数据 → 导入 重新导入滴答清单的 CSV。

## 更新说明

- 从 v0.2.24 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改看板列宽、滚动与删除入口，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 右键列标题实测弹出菜单项 `["编辑","删除本列"]`；确认框文案为「将删除清单「tf测试列」及其中的 0 条任务（进回收站，可恢复）。继续？」；确认后列数 5 → 4，目标列消失（用临时清单测试，未动真实数据）。
- 每个列宽实测均为 282px（含空列）。
- 列内滚动：列体 `clientHeight 694 / scrollHeight 2885`；通过 CDP 真实滚轮输入两次，`scrollTop 0 → 400 → 800`。
- 新增单元测试 `TestDeleteListWithTasks`：删清单后任务进回收站、清单从列表消失、返回删除条数 2。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.25)
