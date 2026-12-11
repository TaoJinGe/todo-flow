**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.33/docs/releases/v0.2.33/README.ja.md)

# Todo Flow v0.2.33

列拖拽换了实现：抓起来的整列会**浮起跟手**，其它列**实时让位**，松手就插进去。

## 优化改进

- **整列浮起**：按下列标题拖动时，这一列脱离文档流浮在指针下方——放大 1.02、轻微倾斜 0.6°、加深投影，看起来像被拎起来的一张卡片，内容（任务卡片）都跟着走。
- **其余列实时让位**：被拖列原来的位置留一个虚线空位，指针越过别的列中点时，这一列立刻挤到旁边，空位与目标位置实时交换，松手前就能看到最终结果。
- **命中判断更稳**：落点只跟"其它列"的中点比较，被拖列本身不参与计算，避免指针在自身附近抖动导致的反复横跳。
- **指针事件替代原生拖拽**：原生 HTML5 拖拽做不出这种跟手效果（拖影是系统绘制的半透明截图），现在改为 pointerdown/pointermove/pointerup，拖动全程可用；按在按钮、输入框或列菜单上不会误触发拖拽。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.33-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.33-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-0.2.33-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.33/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.33-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.33-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.32 及更早版本升级：直接覆盖安装，数据不受影响。
- 列排序仍按原方式落库（清单走 `lists.reorder`，分组走 `sections.reorder`），任务数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 合成指针事件实测：`pointerdown` 后 `.column.floating` 与 `.column-slot` 各出现 1 个；指针右移 330px 时空位仍在原位，移到 640px 时顺序实时变为 `[项目看板4978, Inbox, 导入清单, 导入日历]`（即空位向左挤开），`pointerup` 后落库并清空浮起状态。
- 视觉核对：浮起列放大 + 阴影 + 轻微倾斜，原位置显示整列高的虚线空位，其它列已让开。
- 测试结束后已把列顺序还原为 `[Inbox, 项目看板4978, 导入清单, 导入日历]`，浮起/空位状态均已清除。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：WebView2 下真实鼠标长按拖动的体感（逻辑路径已用合成事件覆盖）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.33)
