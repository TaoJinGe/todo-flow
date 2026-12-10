**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.4/docs/releases/v0.2.4/README.ja.md)

# Todo Flow v0.2.4

去掉左侧图标栏的「今日」「收集箱」入口及其页面。任务数据不受影响，仍按清单分列显示在待办看板里。

## 新增功能

- 本版本无新增功能。

## 问题修复

- 本版本无 bug 修复。

## 优化改进

- **图标栏精简**：去掉「今日」「收集箱」两个图标，现为 待办看板 / 日历 / 四象限 / 专注 / 习惯 / 统计，底部仍是 已完成 / 回收站 / 设置（共 9 个）。
- **页面同步移除**：删除 `/today`、`/inbox` 两个路由；旧链接或历史记录指向这两个地址时自动回到待办看板；登录成功后跳转也改为待办看板。
- **配套清理**：托盘菜单去掉「今天」；全局快捷键去掉「打开收集箱」「打开今日」两个动作，设置页不再出现；「默认页面」选项去掉「今天 / 收集箱」。
- 看板里的 Inbox 列照常显示，任务与清单数据未做任何删除或迁移。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.4-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.4-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-0.2.4-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.4/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.4-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.4-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.3 及更早版本升级：直接覆盖安装，数据不受影响。
- 若此前把「默认页面」设为「今天」或「收集箱」，升级后会自动回落到待办看板，可在设置里重新选择。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测：图标栏 9 个按钮（待办/日历/四象限/专注/习惯/统计 + 已完成/回收站/设置）、`.sidebar` 不存在；手动访问 `#/today` 与 `#/inbox` 均自动跳回 `#/`。
- 设置页：默认页面选项为 全部任务/看板/日历/专注/上次页面，不再含「今天/收集箱」；快捷键页不再出现这两个动作。
- `go vet`、`go test ./app/...`、`vue-tsc --noEmit`、`vitest` 61 测试、生产构建全部通过；实机静默安装为 `0.2.4`，卸载后目录与注册表清空；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.4)
