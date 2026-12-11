**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.26/docs/releases/v0.2.26/README.ja.md)

# Todo Flow v0.2.26

修复「删除本列点了确认没反应」：收集箱不能删，但现在可以**清空本列**，失败也不再静默。

## 新增功能

- **清空本列**：列标题右键 →「清空本列」→ 确认框写明会清空多少条任务 → 任务进回收站，清单本身保留。收集箱（Inbox）用这个入口清空即可。

## 问题修复

- **删除本列点了确认没有反应**：删除收集箱会被后端拒绝（`收集箱不能删除`），而当时异常没有反馈到界面，看起来像什么都没发生。现在：
  - 删除失败会弹出「收集箱不能删除」的提示；
  - 收集箱改为提供「清空本列」，直接解决「怎么删掉误导入的那一列任务」。
- **确认对话框文案**：清空与删除分成两条确认，分别说明「任务进回收站、清单保留」与「清单和任务一起删除」。

## 优化改进

- 新增 `ListService.ClearTasks`，在一个事务里把清单内任务软删除并写入同步变更，返回清空条数。

## 现在怎么清掉误导入的 639 条

装上本版：右键 `Inbox` 列标题 →「清空本列」→ 确认。任务进回收站（可恢复），列还在，之后可以重新导入滴答清单的 CSV。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.26-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.26-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-0.2.26-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.26/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.26-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.26-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.25 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只新增清空入口与错误提示，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 临时清单实测：菜单项为 `["编辑","清空本列","删除本列"]`；确认框文案「将清空清单「tf清空测试」中的 1 条任务（进回收站，可恢复），清单本身保留。继续？」；确认后卡片数 1 → 0，清单仍在。
- 收集箱删除实测：弹出「收集箱不能删除」提示，列保持存在，不再静默。
- 用临时清单验证后已自行删除，未触碰真实数据。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.26)
