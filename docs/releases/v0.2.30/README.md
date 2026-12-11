**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.30/docs/releases/v0.2.30/README.ja.md)

# Todo Flow v0.2.30

修掉「删除收集箱列弹出《收集箱不能删除》」这个死路：收集箱现在也能"删"——清空任务并从看板隐藏，另外任意列都能直接隐藏、还能一键恢复。

## 问题修复

- **删除收集箱列必然报错**：收集箱是内置清单，数据层不能真删，之前点「删除本列」只会弹出「收集箱不能删除」，什么也没发生。现在按你的预期处理：
  - 对收集箱点「删除本列」→ 确认框写明「将清空收集箱中的 N 条任务（进回收站）并从看板隐藏这一列。收集箱是内置清单，无法真正删除」→ 确认后任务进回收站，这一列从看板消失。
  - 普通清单仍然是真删除（任务一并进回收站）。
- **后端提示语**：`收集箱不能删除（可在看板上删除该列，效果是清空并隐藏）`，万一从别处触发也能看懂怎么办。

## 新增功能

- **隐藏本列**：任意清单列的右键菜单新增「隐藏本列」，不动任何数据，只把这一列从看板收起来。
- **一键恢复**：有列被隐藏时，看板末尾出现「已隐藏 N 列，点这里恢复」，点一下全部回来。隐藏状态存在本地（`localStorage`），重启后保持，不上传、不进同步。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.30-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.30-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-0.2.30-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.30/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.30-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.30-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.29 及更早版本升级：直接覆盖安装，数据不受影响。
- 隐藏状态只存在本机 `localStorage`，不写入数据库、不参与同步；换机后需要重新隐藏。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 收集箱「删除本列」确认框实测文案：「将清空收集箱中的 44 条任务（进回收站）并从看板隐藏这一列。收集箱是内置清单，无法真正删除。继续？」；点取消后列仍在（未对真实数据执行删除）。
- 「隐藏本列」实测：菜单项 `["编辑","清空本列","隐藏本列","删除本列"]`；点隐藏后列数 4 → 3，Inbox 列消失，看板末尾出现「已隐藏 1 列，点这里恢复」。
- 恢复实测：点恢复后列回到 `[Inbox, 项目看板4978, 导入清单, 导入日历]`，恢复按钮消失，`localStorage.tf.hiddenColumns` 归零为 `[]`。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实验证「删除收集箱」的破坏性路径（担心误删你的数据，只验证了确认框与取消）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.30)
