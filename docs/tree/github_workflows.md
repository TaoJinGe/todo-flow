# TREE_MAP · .github/workflows

> 覆盖 GitHub Actions。修改影响 CI 门禁与发布流程。仓库已公开，云端 Actions 免费额度可用，`bf24a81` 上五项 job 全绿。

.github/workflows/ci.yml —— CI：Go 静态检查与测试（`windows-latest`，含前端构建以满足 `go:embed`）、服务端测试、前端类型检查/测试/构建、跨平台交叉编译、Windows 桌面端构建与绑定一致性校验（影响合并门禁）
.github/workflows/release.yml —— 标签触发发布：五语说明校验、多平台构建、SHA256SUMS 与上传（影响正式发布；`v0.1.0` 因当时 Actions 不可用按补充指南 14.2.1 走本地等价构建后手工发布）
