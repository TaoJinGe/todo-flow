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

客户端支持分离式 Ed25519 签名：构建时注入公钥后，只信任经过验签的 `SHA256SUMS.txt`，再按清单校验安装包哈希。

配置步骤（需要仓库管理员添加 Secrets）：

1. 本地生成 Ed25519 私钥（32 字节种子），立即备份，不提交、不写入日志。
2. 仓库 Secrets：
   - `UPDATE_SIGNING_KEY`：base64 编码的 32 字节私钥种子；
   - `UPDATE_PUBLIC_KEY`：base64 编码的公钥（同时用于构建客户端）。
3. 提交并推送 `vX.Y.Z` 标签。发布工作流在生成 `SHA256SUMS.txt` 后自动执行：
   `go run ./tools/sign-update -in bin/SHA256SUMS.txt -out bin/SHA256SUMS.txt.sig`
   并把 `.sig` 随 Release 上传；构建客户端时通过 `-X .../app/update.PublicKeyBase64=<公钥>` 注入。
4. 客户端下载更新时：若配置了公钥，必须先成功验签，否则拒绝安装；未配置公钥时只校验 SHA256，并在设置中心如实显示“未配置签名公钥”。

本地手动签名与验签：

```bash
UPDATE_SIGNING_KEY=<base64 seed> go run ./tools/sign-update -in bin/SHA256SUMS.txt -out bin/SHA256SUMS.txt.sig
go test ./app/update/ -run 'TestVerify' -v
```

在完成上述步骤前，不得对外宣称“已签名”或“签名已验证”。