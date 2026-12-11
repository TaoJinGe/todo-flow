**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.16/docs/releases/v0.2.16/README.ja.md)

# Todo Flow v0.2.16

「添加任务」条与下方任务区之间补上可见分割线，空列里也不再糊成一片。

## 新增功能

- 本版本无新增功能。

## 问题修复

- **添加任务与任务区之间没有分隔**：上一版把「添加任务」条的底色改成了 `#fafafa`，而空分组列的底色是 `#f7f7f7`，两者几乎同色，条与下方区域完全糊在一起，看不出边界。现在「添加任务」块带一条下边线，与任务列表明确分开；空列里的分割线再用深一档的颜色，保证在浅灰底上也能看清。
- **添加任务条变窄**：上一版把它包进容器后，按钮退化成按内容宽度显示（约 100px），和下方卡片（266px）对不齐。现在容器是纵向 flex，条与卡片、输入框宽度都回到 266px、左边缘同为 68px。

## 优化改进

- 「添加任务」条的描边由 65% 透明提升为完整 `--border`，在浅灰与纯白两种列底上都能看出这是一条可点的条。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.16-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.16-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-0.2.16-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.16/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.16-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.16-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.15 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改列表布局与配色，任务数据、同步协议与设置项均未变化。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 分割线：`.add-block` 计算样式为 `border-bottom: 1px solid rgb(236,236,236)`；模拟空列（`#f7f7f7` 底）后为 `rgb(217,217,217)`，肉眼可辨。
- 宽度：添加条 `x=68 w=266`、卡片 `x=68 w=266`、容器 `x=68 w=266`，三者完全对齐。
- 截图核对：条与下方第一张卡片之间有一条明确的分隔线，空列浅灰底上同样能看见。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.16`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.16)
