# 发布说明目录

每个正式版本对应一个目录：`docs/releases/vX.Y.Z/`，包含五份语言一致的发布说明：

| 文件 | 语言 |
| --- | --- |
| `README.md` | 简体中文（默认及内容基准） |
| `README.en.md` | English |
| `README.es.md` | Español |
| `README.zh-TW.md` | 繁體中文 |
| `README.ja.md` | 日本語 |

发布说明顶部必须有五语言导航，并链接到同一标签下的对应文件；每份说明末尾提供返回 Release 的链接。

## 已发布版本

| 版本 | 日期 | 说明 |
| --- | --- | --- |
| v0.1.0 | 2026-12-07 | 首个正式版本：Windows x64 安装版/绿色版、服务端 Windows/Linux 二进制、SHA-256 校验清单；说明见 `docs/releases/v0.1.0/` |

## 约定

- 发布说明只写真实功能、真实修复与真实下载附件。
- 不虚构平台支持、安装包、校验和或测试结果。
- 版本目录在打标签前提交，标签推送后由 `.github/workflows/release.yml` 校验文件完整性。