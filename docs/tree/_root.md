# TREE_MAP · 仓库根目录

> 覆盖仓库根目录直接存放的文件（无子目录）。路径相对仓库根目录。

main.go —— 桌面端唯一入口，装配数据库、服务、窗口与调度（影响启动链路）
cli.go —— 无界面维护命令分发，供自动化与运维使用（影响命令行行为）
app_options.go —— Wails 应用选项与单实例配置（影响进程生命周期）
shortcuts_guard.go —— 启动时校验全局快捷键注册，全部失败则回退默认组合并通知（影响快捷键可用性，关联 FLOW_ID：SHORTCUT_REGISTER_001）
go.mod —— 桌面端 Go module 定义与依赖（影响构建）
go.sum —— 桌面端依赖校验和（影响依赖可复现）
AGENTS.md —— 项目级索引协议触发器，规定必读顺序与改码流程（影响 AI 协作流程）
README.md —— 仓库说明入口（简体中文基准），含安装/使用/安全说明（影响外部认知与发布说明）
README.en.md —— 英文版仓库说明，须与简体中文内容保持一致（影响英文读者）
README.es.md —— 西班牙语版仓库说明，须与简体中文内容保持一致（影响西语读者）
README.zh-TW.md —— 繁体中文版仓库说明，须与简体中文内容保持一致（影响繁体读者）
README.ja.md —— 日语版仓库说明，须与简体中文内容保持一致（影响日语读者）
LICENSE —— MIT 许可证文本（影响授权与分发）
.gitignore —— 忽略构建产物、用户数据、密钥与 IDE 文件（影响提交范围）
.gitattributes —— 换行与二进制归一化策略，强制源码 LF 以让 gofmt、绑定一致性校验在 Windows 检出后仍成立（影响 CI 与跨平台一致性）
Taskfile.yml —— 根任务编排：构建、测试、打包、校验和与清理（影响本地与 CI 命令）

scripts/ui-smoke.mjs —— WebView2 CDP 界面冒烟测试，覆盖路由/语言/主题/任务闭环（影响发布前 UI 验收）

scripts/sync-e2e/main.go —— 双设备同步端到端验证脚本，覆盖注册/推送/拉取/墓碑/幂等（影响同步发布验收）
scripts/checksums.ps1 —— 发布产物 SHA256 校验生成脚本（影响发布校验）
tools/gen-web-schema/main.go —— 从 Go 设置 schema 生成 Web 设置镜像 JSON（影响两端设置一致性）
tools/sign-update/main.go —— 发布校验清单 Ed25519 签名工具（影响发布安全）
main_test.go —— 时区应用单元测试（影响设置生效回归）
