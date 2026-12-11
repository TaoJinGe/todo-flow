**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.24/docs/releases/v0.2.24/README.ja.md)

# Todo Flow v0.2.24

修正导入后只有一列的问题（滴答清单的看板列现在直接变成看板上的列），并去掉列头的折叠箭头。

## 问题修复

- **导入后只剩一列**：上一版把滴答清单的 `Column Name`（看板列）建成了「分组」，而本程序的看板首页是按**清单**分列的，分组默认不显示，于是所有任务挤在唯一的 Inbox 一列里。现在改为**把每个看板列直接建成清单**——本程序「一个清单 = 看板的一列」，导入后立刻恢复原来的多列布局。
- **列头多了折叠箭头**：看板列标题前的 `∨` 展开/收起箭头已移除，列不支持折叠，标题左侧不再有干扰元素。

## 优化改进

- 判重范围随列一起分开：不同列里的同名同日期任务不再互相判重，实测跳过行数从 15 降到 8。
- 组件的 `toggle-collapse` 相关绑定一并清理。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.24-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.24-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-0.2.24-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.24/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.24-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.24-windows-amd64-setup.exe /S`。

## 已经用 v0.2.23 导入过的数据怎么办

那一批任务都堆在 Inbox 一列里，列信息没写进库里，需要重新导入一次：

1. 设置 → 数据 → 备份列表：如果有导入前的自动备份，先**恢复**它（最干净）。
2. 没有备份的话：在 Inbox 那一列的列表视图里进入批量选择，把误导入的任务删掉（进回收站，可再清空），再导入一次。
3. 装上 v0.2.24 后重新执行：设置 → 数据 → 导入 → 选择滴答清单的 CSV。

## 更新说明

- 从 v0.2.23 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改 CSV 导入的归类方式与列头样式，任务数据结构、同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 真实备份导入（临时库）：`tasks=760 lists=38 tags=2 skipped=8 errors=0`，分组数为 0（列已改为清单）；完成 105 条、全天 572 条、重复规则 9 条、子任务 9 条。
- 往返一致性：导出后再导入，任务数与清单数均不变（760 → 760，清单 38 → 38）。
- 列头实测：4 列（含空列），`.col-head .collapse` 数量为 **0**，列头仅剩「新建任务」按钮。
- `go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：把导出的 CSV 再导回滴答清单官方客户端；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.24)
