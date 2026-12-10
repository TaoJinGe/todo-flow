**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.3/docs/releases/v0.2.3/README.ja.md)

# Todo Flow v0.2.3

看板体验补全：最后一列右侧新增「添加分组」按钮，空分组显示与页面不同的浅色底。

## 新增功能

- **看板末尾「添加分组」**：在最后一列右侧，点击后直接输入名称回车即可新增一列。按清单分组时新增的是一列清单，按分组维度分组时新增的是一个分组。
- 新增列会立即出现在看板末尾，可直接往里添加任务。

## 问题修复

- 本版本无 bug 修复。

## 优化改进

- **空分组有底色**：没有任务的分组显示浅灰圆角面板（`#f7f7f7`），与白色页面背景区分，一眼能看出"这列还空着"。
- 列间距改为 10px，视觉上更容易区分相邻分组。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.3-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.3-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-0.2.3-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.3/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.3-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.3-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.2 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测：看板末尾出现「添加分组」按钮；点击后输入名称回车，列数由 4 变 5 并出现新列；新空列背景 `rgb(247, 247, 247)`、页面背景 `rgb(255, 255, 255)`。
- 实机静默安装为 `0.2.3`，卸载后目录与注册表清空；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.3)
