**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.20/docs/releases/v0.2.20/README.ja.md)

# Todo Flow v0.2.20

子任务回到看板上：父卡片下方缩进显示最多 3 条未完成的子任务，浅灰、不可勾选，点进编辑框才能操作。

## 新增功能

- **看板上的子任务预览**：父任务卡片下方缩进显示它的子任务，最多 3 条，只显示**未完成**的。这些行是浅灰色、勾选框不可点，纯展示；要打勾或查看全部，点卡片进编辑框。
- **编辑框里的「添加任务」条**：详情正文下方是与看板同款的浅灰条，点一下变输入框，按回车添加一条，输入框保持打开可以**连续添加**下一条。

## 问题修复

- **子任务在看板上完全不显示**：看板查询此前不带子任务（`includeSubtasks: false`），子任务只能进父任务详情看到。现在看板会取回子任务并按父任务归组展示。
- **已完成的子任务不再外露**：已在编辑框里勾掉的子任务不会出现在看板预览里，父卡片的 `已完成/总数` 计数仍然准确。

## 优化改进

- 子任务计数（如 `0/2`）显示在父卡片的信息行里，一眼能看出还有几条子任务没做完。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.20-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.20-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-0.2.20-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.20/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.20-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.20-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.19 及更早版本升级：直接覆盖安装，数据不受影响。
- 只有看板查询多了 `includeSubtasks`，数据结构与同步协议没有变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 编辑框连续添加实测：在「添加任务」条里输入并回车两次，两条子任务都进列表（`["看板预览测试2","看板预览测试1"]`），输入框保持打开。
- 看板实测：关闭编辑框后，父卡片下方出现两条缩进浅灰行，内容为刚加的子任务，勾选框不可交互；父卡片信息行显示 `0/2`。
- 清理实测：删掉这两条测试子任务后，`.preview` 从卡片上消失，测试数据已清空。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet`、`go test ./app/...` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.20`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.20)
