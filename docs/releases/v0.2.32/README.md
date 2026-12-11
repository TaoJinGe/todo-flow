**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.32/docs/releases/v0.2.32/README.ja.md)

# Todo Flow v0.2.32

修掉「空列被挤窄」：所有列宽严格保持设置里的宽度，不再随里面有没有任务变化。

## 问题修复

- **空列变成窄条**：看板列在无任务时会带上 `empty` 这个修饰类，而 `board-view.css` 里恰好有一条通用的 `.empty { flex: 1 }`（本来是给"整个看板为空"的占位用的）。由于 CSS 类选择器不区分元素，这条规则也命中了空列，把它从 `flex: 0 0 auto` 改成可伸缩的 `flex: 1` —— 于是看板一横向溢出，空列就被压成 110px 左右。
  - 现在把空看板占位改名为 `.board-empty`，并额外加了一条 `.column.empty { flex: 0 0 auto }` 兜底。
- **横向溢出时列宽被压**：修复后实测 9 列（含 5 个空列）全部 282px，`flex-shrink` 一律为 `0`，无论看板是否溢出。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.32-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.32-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-0.2.32-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.32/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.32-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.32-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.31 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改 CSS 选择器与类名，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 复现：新建 5 个空列使看板横向溢出（`scrollWidth 2081 > clientWidth 1485`），此时空列的 `flex-shrink` 为 `1`、实测宽度 111~113px。
- 修复后同条件实测：9 列全部 282px，`flex-shrink` 全部为 `0`，看板仍可横向滚动。
- 验证用的 5 个临时列已通过右键「删除本列」删掉，看板回到原有 4 列。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.32)
