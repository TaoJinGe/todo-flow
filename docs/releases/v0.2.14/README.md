**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.14/docs/releases/v0.2.14/README.ja.md)

# Todo Flow v0.2.14

新增任务右键菜单（含删除），「添加分组」移到列标题那一行，点击任意列标题即可就地改名。

## 新增功能

- **任务右键菜单**：在任务卡片或列表行上右键，弹出操作菜单。参考滴答清单的常用项，只保留本项目真实支持的能力：
  - **优先级**：一排旗标，高 / 中 / 低 / 无，当前值高亮
  - **今天 / 明天**：一键改到期日
  - **清除日期**：仅在任务已有日期时出现
  - **移动到清单**：展开内联清单列表，点击即移动
  - **完成 / 取消完成**
  - **复制任务**：生成一份副本
  - **任务详情**：打开右侧详情面板
  - **删除**：红色危险项，带「可在回收站恢复」的二次确认
  - 支持 Esc 关闭、点击菜单外关闭、贴边自动向内收避免被窗口裁掉
- **点击列标题改名**：列标题悬停有手型与「编辑」提示，点击就地变成输入框，回车保存、Esc 取消。按清单分组时改的是清单名，按分组时改的是分组名。

## 问题修复

- **「添加分组」位置错**：原来落在「添加任务」那一行，与列标题不在同一水平线。现在与各列标题同高同排（实测两者 `y=92, h=30`）。
- **列标题点不动**：按清单分组时列标题是清单名，但改名能力只在「按分组」模式下启用，点上去没有任何反应。现在两种模式都能编辑。

## 优化改进

- 右键菜单为全局单例渲染（挂在 `body` 上），不随卡片滚动被裁切，也不会把菜单状态一层层传给各个列表/看板组件。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.14-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.14-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-0.2.14-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.14/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.14-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.14-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.13 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本新增右键菜单与改名能力，任务数据结构、同步协议与设置项均未变化。
- 菜单文案全部复用已有翻译键，五种语言的显示与原来一致。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 右键任务卡片：菜单正常弹出，实测菜单项为「今天 / 明天 / 清除日期 / 移动到清单 / 完成 / 复制任务 / 任务详情 / 删除」。
- 真机改值验证：通过菜单把某任务的优先级设为「高」，卡片出现红色旗标；再通过菜单设回「无」，旗标消失（测试任务已恢复原状）。
- Esc 关闭：菜单打开时按 Esc，`task-menu` 元素从 DOM 消失。
- 列标题：`Inbox` 标题带 `editable` 类，点击后出现 `input.rename-input` 且已聚焦，值等于当前名称，Esc 后恢复原样、未误改数据。
- 位置：添加分组条 `y=92 h=30`，列头 `y=92 h=30`，两者同一行。
- `vue-tsc`、61 个 vitest 用例、前端生产构建、`go vet` 全部通过；云端 CI 五个 job 全绿。
- 实机静默安装为 `0.2.14`，卸载后目录与注册表清空。
- **未验证**：代码签名、Docker 容器实跑、macOS/Linux/ARM64 实机运行。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.14)
