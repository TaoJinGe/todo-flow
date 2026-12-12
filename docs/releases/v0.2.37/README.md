**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.37/docs/releases/v0.2.37/README.ja.md)

# Todo Flow v0.2.37

拖动分组时，指针移到看板左右边缘会**自动横向滚动**，后面的分组现在可以一路拖到最前面。

## 新增功能

- **拖到边缘自动滚动**：拖动列时指针进入看板左/右边缘 **80px** 敏感区，看板会持续朝那个方向滚动；指针停着不动也会继续滚，直到列被带到可见区域。
- **越靠边越快**：速度在 **2～14px/帧** 之间随指针深入边缘线性增加，离开敏感区立刻停下。
- **落点实时跟随**：滚动过程中落点仍按"其它列中点"重算，虚位会同步挪到最前/最后，松手即落位。
- **双向支持、到端自停**：左右都可滚，滚到两端会自然停住；松手、按 `Esc`、指针移出都会立即停止自动滚动。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.37-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.37-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-0.2.37-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.37/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.37-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.37-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.36 及更早版本升级：直接覆盖安装，数据不受影响。
- 列排序仍按原方式落库（`lists.reorder` / `sections.reorder`），数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 把最右一列（导入日历）拖到左边缘并悬停 1.2 秒：`scrollLeft` 由 `173.6` 自动滚到 `0`，虚拟空位同步变成第 1 位，松手后顺序落库为 `[导入日历, Inbox, 项目看板4978, 导入清单]`。
- 反向验证：把该列拖到右边缘，`scrollLeft` 自动滚到最大值 `173.6`；松手后 600ms 再测 `scrollLeft` 不变，确认自动滚动已停止。
- 测试结束后列顺序已还原为 `[Inbox, 项目看板4978, 导入清单, 导入日历]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标在 WebView2 下的手感（逻辑用合成事件覆盖）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.37)
