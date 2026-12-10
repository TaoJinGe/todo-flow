**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.6/docs/releases/v0.2.6/README.ja.md)

# Todo Flow v0.2.6

任务详情改成极简风格，日期常驻标题下方并可点击展开统一的日期选择器；列表行和看板卡片左下角的日期也点得开同一个选择器。

## 新增功能

- **统一日期选择器**：日期 / 时间段 两个页签；今天、明天、下周、选择日期 四个快捷入口；月历（今天高亮、选中填充）；时间行与重复行；底部「确定 / 清除」。
- **日期随时可点**：列表行与看板卡片左下角的日期、详情页标题下方的常驻日期，点击都会在当前位置弹出同一个选择器。

## 问题修复

- 修复图标被压扁：图标作为 flex 子项时宽度会塌陷（日期选择器的左右翻页箭头实测只有 4.4px，几乎看不见），统一加 `flex: none` 后恢复 16px。

## 优化改进

- **详情页极简重排**：标题 → 日期 → 备注 → 子任务 → 提醒 → 附件 → 属性（移动到清单 / 优先级 / 四象限 / 标签）。
- 日期、时间与重复规则从详情内联控件收敛到一个选择器里，减少页面上的散落控件。
- 选择器用 Teleport + 固定定位渲染，不会被看板列或列表的滚动容器裁切，靠近屏幕底部时自动向上翻转。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.6-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.6-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-0.2.6-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.6/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.6-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.6-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.5 及更早版本升级：直接覆盖安装，数据不受影响。
- 日期、时间与重复规则的数据结构未变，历史数据无需迁移。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 看板渲染 47 个可点击日期胶囊；点击后浮层 `304×452`，页签 `日期/时间段`、快捷 `今天/明天/下周/选择日期`、星期 `周日…周六`、35 个日格、行 `时间/重复`、按钮 `确定/清除`。
- 写回：选「明天」→ 确定，胶囊文案变 `明天` 且浮层关闭（测试后已把该任务日期还原并核对无残留）。
- 详情：存在常驻日期行，正文顺序 `标题 → 日期 → 备注 → 子任务 → 提醒 → 附件 → 属性`；点击常驻日期可打开同一浮层。
- 图标：翻页箭头宽度 `4.4px → 16px`。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、61 个 vitest 用例、生产构建全部通过；实机静默安装为 `0.2.6`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.6)
