**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.27/docs/releases/v0.2.27/README.ja.md)

# Todo Flow v0.2.27

看板列的滚动条改为「默认不显示、悬停或滚动时才出现」，并重做成现代的圆角细条。

## 优化改进

- **滚动条默认隐藏**：列内不再常驻一条灰条。鼠标移到某一列、或在该列里滚动时，滑块才淡入显示；滚完约 0.9 秒自动隐去。
- **滚动条样式现代化**：宽度 10px、圆角 999px、无上下箭头，滑块用 `rgba(150,158,170,0.55)` 半透明灰，悬停加深到 `0.85`；轨道完全透明，靠 3px 透明边框做出「悬浮细条」的观感。
- **不再挤动布局**：用 `scrollbar-gutter: stable` 预留槽位，滚动条出现/消失时卡片不会左右跳。
- **全应用滚动条统一**：原来 `.scroll` 上有一句 `scrollbar-width: thin`，它会让 Chromium **忽略** `::-webkit-scrollbar` 自定义样式（这也是之前原生箭头滚动条一直没被样式覆盖的原因）。移除后，全局统一使用圆角半透明滑块。

## 问题修复

- **原生滚动条带箭头、样式无法自定义**：根因是标准属性 `scrollbar-width` 与 `::-webkit-scrollbar` 互斥，设置前者会让后者失效。现在只使用 `::-webkit-scrollbar` 系列伪元素。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.27-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.27-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-0.2.27-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.27/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.27-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.27-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.26 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改样式，任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 计算样式实测：`::-webkit-scrollbar` 宽度 10px、滑块 `border-radius: 999px`、`scrollbar-gutter: stable`、预留槽位 10px（`offsetWidth - clientWidth`）。
- 三种状态截图核对（按设备像素比 1.25 换算坐标）：鼠标移开时该列**无滚动条**；鼠标悬停时出现圆角细条；滚轮滚动时同样显示（`col-body.scrolling`）。
- 滚动仍正常：CDP 真实滚轮输入后列体 `scrollTop 0 → 200`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.27)
