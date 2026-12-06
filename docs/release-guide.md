# 发布流程

> 普通代码提交不等于发布授权。正式版本必须由用户明确确认后，手动创建并推送 `vX.Y.Z` 标签。

## 1. 发布前准备

1. 确认 `main` 分支测试与构建全部通过（CI 绿灯）。
2. 更新版本号：`build/config.yml` 的 `info.version`、必要时 `package.json` 版本。
3. 在 `docs/releases/vX.Y.Z/` 下准备五份发布说明（缺一不可，发布工作流会校验）：
   - `README.md`（简体中文，内容基准）
   - `README.en.md`
   - `README.es.md`
   - `README.zh-TW.md`
   - `README.ja.md`
4. 每份发布说明包含：顶部语言导航、新增功能、问题修复、优化改进、下载地址、安装说明、更新说明、安全提示。下载链接直接指向当前版本真实附件。
5. Windows ARM64 绿色版为交叉编译产物，发布说明必须标注“未在 ARM64 实机验证”；macOS/Linux 当前不发布安装包。
6. 更新 `docs/releases/README.md` 的版本列表。

## 2. 打标签与自动构建

```bash
git tag -a v0.1.0 -m "Todo Flow v0.1.0"
git push origin v0.1.0
```

标签推送后 `.github/workflows/release.yml` 依次执行：

1. 校验五语言发布说明与 Go/服务端测试；
2. Windows 构建、绿色版 zip、NSIS 安装包；
3. Linux/Windows 服务端二进制与 Docker 镜像构建校验；
4. 生成 `SHA256SUMS.txt`；
5. 创建 GitHub Release 并上传附件。

## 3. 发布后核对

- [ ] Release 中的附件名与发布说明中的下载链接一致；
- [ ] `SHA256SUMS.txt` 可下载且校验值匹配；
- [ ] 五语言说明链接指向同一标签下的文件；
- [ ] Linux 服务端二进制可在 Docker 外部运行、镜像可启动；
- [ ] 桌面端从安装包安装后可启动、升级不丢数据。

## 4. 更新签名

当前仓库未配置发布签名密钥，客户端只校验 SHA256 完整性，并在设置中心如实显示“未配置签名公钥”。

引入签名时：

1. 在本地生成 Ed25519 密钥对（私钥不提交、不写入日志）；
2. 公钥通过构建参数注入客户端；
3. CI 使用仓库 Secret 对 `SHA256SUMS.txt` 生成签名文件并随 Release 上传；
4. 客户端下载后先校验 SHA256，再校验签名，失败时保留旧版本。

在完成上述步骤前，不得对外宣称“已签名”或“签名已验证”。