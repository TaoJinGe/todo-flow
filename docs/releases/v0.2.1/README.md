**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.1/docs/releases/v0.2.1/README.ja.md)

# Todo Flow v0.2.1

修复 v0.2.0 的误删：只应移除展开式侧栏，不应连带删掉最左侧图标栏的图标。本版本恢复图标栏入口，并让启动默认落在待办看板。

## 新增功能

- 本版本无新增功能，只做回档与启动行为修正。

## 问题修复

- **恢复最左侧图标栏**：v0.2.0 只保留了「待办」一个图标，本版本恢复为 logo + 待办看板 + 今天 / 收集箱 / 日历 / 四象限 / 专注 / 习惯 / 统计，底部仍是 已完成 / 回收站 / 设置（共 11 个按钮）。
- **启动默认落在待办看板**：`general.defaultPage` 默认值改为「看板」（指向 `/`），`general.restoreLastLocation` 默认改为关闭；两项仍可在设置中修改。
- 同步恢复上述视图的路由（今天/收集箱/日历/四象限/专注/习惯/统计/清单详情），未知路径仍兜底回 `/`；托盘菜单恢复「今天」入口。

## 优化改进

- 展开式侧栏（新建任务 / 待办 / 清单树 / 同步状态）保持移除状态，首页仍是「一列一清单」的看板。
- 图标栏按钮的选中态与悬停态沿用原有样式。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.1-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.1-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-0.2.1-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.1/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.1-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页可按需勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.1-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.0 升级：直接覆盖安装即可，数据不受影响；升级后图标栏会恢复。
- 从 v0.1.x 升级：界面为「单页看板 + 图标栏」，展开侧栏不再存在。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- CDP 实测：`route=#/`、图标栏 11 个按钮、`.sidebar` 不存在、看板 4 列；点击图标栏第 2 个进入 `/today`（46 张卡片）正常。
- 安装包实机静默安装为 `0.2.1`，卸载后目录与注册表清空；云端 CI 五个 job 全绿。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.1)
