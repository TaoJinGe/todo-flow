**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.28/docs/releases/v0.2.28/README.ja.md)

# Todo Flow v0.2.28

编辑浮窗重做：标题不限行、按弹窗高度自适应，正文永远保底可见；正文变成「文字 + 子任务」混排文档，行首一个 `+` 就能插入待办。

## 新增功能

- **正文混排编辑**：正文不再是「一大块文字 + 下面一堆子任务」，而是同一篇文档——文字段落和子任务行按顺序交错。每个行首有一个淡色 `+`，点它就**在这一行之后插入一条子任务**；点 `+` 旁的空白就直接写正文。
- **插入即聚焦**：新子任务建好后自动聚焦并全选占位标题，直接打字就替换掉。
- **子任务可原地改**：勾选、改标题、删除都在正文行里完成，行顺序与渲染顺序一致。

## 优化改进

- **标题不限行数**：标题输入框随内容自动长高，排版立即换行显示完整，不再只露一行。
- **正文保底可见**：标题区最大高度由弹窗决定（`flex: 0 1 auto` + `min-height: 0` + 内部滚动），正文区 `min-height: 128px`（约 5~6 行）。实测 540 字标题时：标题区 426px 可滚动、正文 128px 仍可见。
- **标题短时正文紧贴其下**：标题只有一两行时，正文紧接着标题显示，不会被固定高度的标题区顶到底部（实测标题 34px 时正文紧贴其下）。
- **滚动条同样按需出现**：标题区与正文区都沿用 v0.2.27 的悬停显示样式。

## 数据兼容

- 子任务在正文中用一行不可见标记 `[[tf:<id>]]` 定位，导出 CSV 时会自动剔除，子任务仍作为带 `parentId` 的独立行导出，滴答清单格式不受影响。
- 打开带子任务的老任务时，子任务会自动补进正文末尾，无需迁移脚本。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.28-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.28-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-0.2.28-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.28/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.28-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.28-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.27 及更早版本升级：直接覆盖安装，数据不受影响。
- 正文里的子任务标记只存在于本地 notes，导出时会剔除；同步协议与滴答清单兼容性未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 短标题（34px）：标题区 34px、正文区 520px，正文紧贴标题下方。
- 长标题（238px）：标题区 246px、正文 308px，均完整显示。
- 超长标题（540px）：标题区 426px 且 `scrollHeight > clientHeight`（可滚动），正文被压到恰好 **128px**（= `min-height`，约 5 行）。
- 行首 `+` 实测：点击后行数 2 → 3、子任务行 1 行、焦点落在新行标题并全选占位文字。
- 新增 `bodyDoc` 单元测试 6 条（解析 / 序列化 / 插入 / 删除 / 导出剥离），前端用例总数 67 条全部通过。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、真实备份往返测试（760 → 760）全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.28)
