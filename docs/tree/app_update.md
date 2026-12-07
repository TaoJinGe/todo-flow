# TREE_MAP · app/update

> 覆盖 `app/update/`：基于 GitHub Releases 的更新检查与安全下载。修改影响自动更新。

app/update/updater.go —— 版本检查、资产选择、版本比较与安装包下载（影响更新流程）（关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_DOWNLOAD_001、UPDATE_INSTALL_001）
app/update/checksum.go —— SHA256SUMS 解析与安装包完整性校验（影响更新包可信性）（关联 FLOW_ID：UPDATE_DOWNLOAD_001）
app/update/signature.go —— Ed25519 分离签名校验与公钥注入（影响更新安全）
app/update/signature_test.go —— 签名验签单元测试（影响更新安全回归）
app/update/download_test.go —— 更新下载校验清单/主机白名单测试（影响更新安全回归）
app/update/install_path.go —— 更新安装路径限制在 updates 目录（影响更新安全）
