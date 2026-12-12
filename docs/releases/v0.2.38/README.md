**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.38/docs/releases/v0.2.38/README.ja.md)

# Todo Flow v0.2.38

「设置 → 外观 → 字体大小」现在真的能改整个界面的字号了，主页面也会同步变化。

## 问题修复

- **字体大小设置对主页面几乎无效**：之前这个设置只改了 `body` 的 `font-size`，而界面里 **258 处字号是写死的 px**（12px / 11px / 13px …），所以看板卡片标题、列名、日期、按钮文字全都纹丝不动。
  - 现在所有写死的字号统一改成 `font-size: calc(Xpx * var(--fs-scale, 1))`；
  - `--fs-scale` 由设置推导：`字号 / 14`，例如选 18px 时整体放大 1.286 倍；
  - 基准值仍是 14px，选 14 时与之前完全一致，不会突然变形。
- **改完不立即生效**：`setMany()` 现在保存后立刻套用视觉设置，不必等后端广播 `settings:changed` 事件或重启。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.38-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.38-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-0.2.38-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.38/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.38-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.38-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.37 及更早版本升级：直接覆盖安装，数据不受影响。
- 字号设置范围仍是 12～20px，默认 14px；设置项键名与存储格式未变，旧值继续生效。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 缩放实测：把 `--fs-scale` 设为 `18/14`，看板卡片标题、列标题由 `14px` 变为 `18px`，日期、按钮等小字号同步放大；恢复为 `1` 后回到 `14px`。
- 共替换 **78 个文件、258 处** `font-size: Npx` 为 `calc(Npx * var(--fs-scale, 1))`，基准 1 时计算值与原值完全相等（已逐项核对 `11px`、`12px`、`14px` 等）。
- 视觉核对：14px 与 18px 两版截图对比，卡片、列名、日期、添加任务按钮全部等比放大，卡片高度自适应、无截断。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：20px 最大值下极窄窗口的换行表现；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.38)
