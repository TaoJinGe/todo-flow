**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.34/docs/releases/v0.2.34/README.ja.md)

# Todo Flow v0.2.34

四件事：列菜单不再被裁切、同时只会有一个且点别处自动收起、列宽加大到滴答清单那种尺寸、设置改成可拖动的悬浮窗。

## 问题修复

- **最左列的菜单被裁掉一半**：菜单原来渲染在列内部（`position: absolute`），被滚动容器和列自身裁切。现在用 `Teleport` 挂到 `body` 上、`position: fixed`，并按窗口边界夹取坐标，任何位置的列都不会再被裁掉。
- **连续右键会同时留下多个菜单、且点别处不消失**：菜单状态收到看板统一管理，同一时刻只有一个；点菜单外任何位置、按 `Esc`、或触发任意菜单项都会关闭。
- **列被挤窄时宽度还会变**（上一版修了空列，这次统一）：列宽默认值从 282 调整为 **320**，与参考图一致。

## 新增功能

- **设置改成悬浮窗**：点左侧「设置」图标直接弹出窗口（不再跳转页面），包含原来的全部分类与搜索。
  - 按住标题栏可**拖动**到任意位置；
  - 点窗口以外的遮罩区、点右上角 `✕`、或按 `Esc` 都会关闭；
  - 再次点击设置图标即可重新打开；
  - 原来的 `/settings` 独立页面与路由已移除，「关于」页里的「前往更新」也改为在该窗口内切换分区。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.34-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.34-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-0.2.34-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.34/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.34-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.34-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.33 及更早版本升级：直接覆盖安装，数据不受影响。
- 列宽是设置项（`appearance.boardColumnWidth`），默认值变为 320；如果你以前手动调过，仍沿用你自己的值，可在 设置 → 外观 里改。
- 设置窗口位置不持久化，每次打开都居中显示。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 列菜单：在最左列右键，菜单出现在 `(120,120)` 且完整可见；再右键第二列后 `.col-menu` 数量仍为 **1**；点击页面空白后数量变 **0**。
- 列宽：实测所有列 `320px`。
- 设置悬浮窗：点侧栏「设置」后窗口出现（13 个分类项），拖动标题栏从 `(278,82)` 移到 `(538,156)`；点遮罩关闭、点 `✕` 关闭、再次点击图标可重新打开，均实测通过。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：设置窗口在极小窗口尺寸下的布局（1280×800 以上已验证）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.34)
