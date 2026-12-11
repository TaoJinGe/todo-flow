**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.31/docs/releases/v0.2.31/README.ja.md)

# Todo Flow v0.2.31

正文区去掉那圈边框，改成纯打字区；行由回车决定（自动换行不算新行），点行首 `+` 才长出可勾选的小方块。

## 问题修复

- **正文编辑区出现一个框**：全局样式 `textarea:focus` 会加主色描边 + 3px 光圈，正文与子任务标题没把它清掉，所以一聚焦就出现方框。现在这两处都显式重置：`border: none`、`box-shadow: none`、`background: transparent`、`outline: none`，聚焦后与普通文字没有区别。
- **自动换行被当成新行**：之前一个文字块按整段文字处理，软换行也算在里面。现在**只有回车才切行**——每行是一个独立块，行首都有自己的 `+`。

## 新增功能

- **回车切行**：在正文里按回车，就在当前行下面新建一行空文字并自动聚焦，光标位置正确。
- **空行退格合并**：在一行空文字上按退格，会删掉这一行、焦点回到上一行末尾。
- **行首 `+` 插入子任务**：点某行行首的 `+`，会在该行下面插入一条带小方块的子任务行，可以勾选；标题自动全选，直接打字就替换占位文字。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.31-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.31-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-0.2.31-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.31/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.31-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.31-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.30 及更早版本升级：直接覆盖安装，数据不受影响。
- 正文的存储格式没变（仍是带 `[[tf:id]]` 标记的文本），只是每行独立成块渲染；导出 CSV 仍会剔除标记。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 聚焦态实测：正文输入框 `border: none / 0px`、`box-shadow: none`、背景全透明——不再出现方框。
- 回车切行实测：输入「第一行正文」后按回车，行数由 2 变 3（含末尾插入条），`.notes-input` 数量变为 2，焦点落在新建的空行上。
- 行首 `+` 实测：点第一行的 `+` 后，行序变为 `[TEXT, TASK, TEXT]`，子任务行出现原生复选框（`input[type=checkbox]`，14×14），焦点落在新行标题并全选占位文字。
- 新增/更新 `bodyDoc` 单测共 7 条（按行解析、序列化、末尾空行裁剪、插入、删除、导出剥离），前端用例全部通过。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、前端生产构建全部通过；云端 CI 五个 job 全绿。
- 验证过程中建的临时子任务与临时正文已清理，未留在你的数据里。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.31)
