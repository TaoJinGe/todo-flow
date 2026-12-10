**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.12/docs/releases/v0.2.12/README.ja.md)

# Todo Flow v0.2.12

左侧图标栏的 9 个图标全部重新绘制：统一 24 栅格线性风格，图形贴合各自功能，尺寸从 19px 提升到 21px。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **图标与功能不符**：此前部分图标是借用通用图标（如「待办」用看板方块、「四象限」用通用网格、「已完成」用普通对勾），辨识度低且风格不统一。现在每个图标都按功能重新设计。

## 优化改进

- **九个图标全部重绘**，统一 24 栅格、1.6 描边、圆头圆角：待办为「清单 + 勾选」、日历为「带装订耳与表头」、四象限为「四个方格」、专注为「同心圆靶心」、习惯为「循环箭头」、统计为「基线 + 三根递增柱」、已完成为「圆圈打勾」、回收站为「带盖垃圾桶」、设置为「齿轮 + 中心孔」。
- **图标放大**：尺寸由 19px 调整为 21px，视觉上更清楚，仍与 50px 图标栏留白协调。
- **互不重复**：九个图标形状各自独立，此前「习惯 / 统计」都像柱状图、「已完成 / 待办」都像对勾的问题一并解决。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.12-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.12-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-0.2.12-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.12/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.12-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.12-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.11 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改图标外观，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 实测图标栏 9 个 SVG 全部渲染，宽度属性为 `21`，每个图标由 2–7 条路径组成（图形复杂度的直观反映）。
- 逐张放大截图核对：形状与含义对应正确，九个互不重复，深浅与描边一致。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.12`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.12)
