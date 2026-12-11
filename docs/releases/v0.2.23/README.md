**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.23/docs/releases/v0.2.23/README.ja.md)

# Todo Flow v0.2.23

适配滴答清单 CSV 备份（v7.2）：导入能完整读入，导出也写成滴答清单的原生格式，两边可以互导。

## 新增功能

- **滴答清单备份双向兼容**：
  - **导入**：设置 → 数据 → 导入，选中滴答清单导出的 `.csv` 即可。支持它的头部元信息（Date / Version / Status 三段）与 25 列官方表头。
  - **导出**：设置 → 数据 → 导出 CSV 产出的就是滴答清单 v7.2 格式（元信息 + 官方 `Folder Name … projectKind` 表头），滴答清单也能直接导入。

## 问题修复

- **列名一空就整份不导入**：解析器用「第一列非空」判断有效行，而滴答清单备份的 `Folder Name` 常常整列为空，导致一条都读不到。现在改为「本行任意字段非空且有标题」。
- **全天任务日期整体差一天**：滴答清单写的是 UTC 时间戳（`2026-12-10T16:00:00+0000` 配 `Asia/Shanghai`），原来直接按 UTC 取日期，全天任务会落到前一天。现在统一换算成本地时间再取日期。
- **已完成任务被当成待办**：滴答清单用 `Status` 列（0 正常 / 2 已完成 / -1 放弃），没有布尔勾选列。现在按 `Status` 判定完成。
- **看板列丢失**：滴答清单的 `Column Name` 是清单内的看板列，现在会按列重建为分组（section），任务进对应分组，看板布局和原来一致。
- **清单式任务没拆开**：`Kind=CHECKLIST` 的任务正文里用 `▫` 逐条列待办，且行分隔符是 `\r`。现在正确拆分为「备注 + 子任务」，实测 2 条清单式任务拆出 7 个子任务。
- **重复规则导入后失效**：库里存的是 `repeat.Rule` 的 JSON，原来把 `FREQ=DAILY` 原样塞进去会报「重复规则无效」。现在双向转换（导入转 JSON，导出转回 RRULE）。
- **日期面板里的「重复」设置存不进去**：下拉框写的是 `daily` 这种关键字，后端要求 JSON，保存必然失败。现在前端序列化为标准 JSON。

## 优化改进

- **导入文件选择框**增加了「滴答清单备份 / 所有文件」两个筛选项，不再只能选 `.json`。
- **判重按状态区分**：同样标题+日期的已完成与未完成不再被误判为同一条而丢掉完成状态。
- **开始日期、标签、RRULE 的 INTERVAL** 也一并映射。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.23-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.23-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-0.2.23-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.23/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.23-windows-amd64-setup.exe`。
2. 选择语言、确认安装目录（默认 `C:\Program Files (x86)\Todo Flow`）。
3. 完成页默认已勾选「立即运行 Todo Flow」。
4. 静默安装：`todoflow-0.2.23-windows-amd64-setup.exe /S`。

## 导入自己的滴答清单备份

1. 滴答清单里导出 CSV 备份。
2. 打开 Todo Flow → 设置 → 数据 → 导入 → 选择该 `.csv`。
3. 先看预览统计，确认无误后点应用。

已用一份真实的滴答清单备份（761 行）验证过：**753 条任务、38 个分组、2 个标签、0 条错误**。

## 更新说明

- 从 v0.2.22 及更早版本升级：直接覆盖安装，数据不受影响。
- 本版本只改 CSV 导入导出与重复规则序列化，任务数据结构与同步协议未变。
- **已知差异**：滴答清单的 `Reminder`（提醒）列未导入（提醒界面已移除）；`Created Time` / `Completed Time` 不保留原始时间，按导入时刻记录。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 真实备份导入（临时库，未动正式数据）：`tasks=753 sections=38 tags=2 skipped=15 errors=0`；完成状态 105 条（另 8 条属重复行被跳过）、全天任务 565 条、带分组 748 条、重复规则 9 条、子任务 9 条。
- 日期换算：`2026-12-10T16:00:00+0000`（Asia/Shanghai、全天）导入为本地 `2026-12-11`。
- 清单式任务：`翻译软件待办` 拆出 1 条子任务，`GEO项目流程` 拆出 6 条。
- 往返一致性：导出后用本导入器再导入，任务数与分组数完全一致（748 → 748，38 → 38）。
- 统计口径已用独立脚本核对：761 行 − 15 条完全重复 + 7 条清单子任务 = 753。
- `go vet`、`go test ./app/...`、`vue-tsc`、61 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：把导出的 CSV 再导回滴答清单官方客户端（本机没有滴答清单）；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.23)
