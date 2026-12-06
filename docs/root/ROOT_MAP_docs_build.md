# ROOT_MAP · docs、build、docker、.github 与根目录文件

> 覆盖文档、构建、容器、CI 与仓库根文件。每条：路径 —— 职责（影响范围）。
> 忽略项见 `ROOT_MAP_app.md`（`.git/`、`node_modules/`、`frontend/dist/`、`frontend/bindings/`、`bin/`、`dist/`）。
> `docs/flow-root/`、`docs/flow-tree/` 为功能链路索引，由独立流程维护，不在本索引收录。

## 一、docs/

docs/ —— 项目规则、架构、契约与索引根目录（影响全部文档导航）
docs/AI_SYSTEM_RULES.md —— 唯一规则文件，定义索引、拆分与执行流程（影响所有 AI 改动）
docs/AI项目开发补充指南.md —— 项目属性与专项规则，含发布、国际化与 TODO 管理（影响专项判断）
docs/architecture.md —— 技术架构与模块划分（影响架构认知）
docs/frontend-contract.md —— 前端共享接口与文件归属契约（影响前端并行开发）
docs/sync-protocol.md —— 同步协议事实来源（影响两端字段）
docs/server-deployment.md —— 服务端部署与验证状态（影响上线）
docs/release-guide.md —— 发布流程与五语言发布说明要求（影响正式发布）
docs/releases/ —— 各版本多语言发布说明目录（影响发布文档）
docs/root/ —— 一级目录索引 ROOT_MAP_*.md（影响索引入口）
docs/tree/ —— 二级文件索引 TREE_MAP（影响文件定位）
docs/flow-root/ —— 功能域总览索引，由功能链路流程维护（影响功能定位）
docs/flow-tree/ —— 功能链路明细索引，由功能链路流程维护（影响功能定位）
docs/todo/ —— 开发任务清单，完成件归入 completed/（影响进度管理）

## 二、build/

build/ —— Wails 构建资产与各平台打包配置（影响桌面构建/打包）
build/config.yml —— Wails 项目配置：应用名、标识、版本与 dev 模式（改动影响构建产物元数据与开发启动）
build/Taskfile.yml —— 构建公共任务：依赖安装、绑定生成、图标生成与 Docker 构建（影响构建流程）
build/appicon.png —— 应用图标源图，供图标生成任务使用（影响应用图标）
build/appicon.icon/ —— macOS Icon Composer 图标源（影响 macOS 图标资源）
build/appicon.icon/Assets/ —— 图标矢量图层资源（影响 macOS 图标渲染）
build/darwin/ —— macOS 打包资源与签名/公证任务（影响 macOS 分发）
build/docker/ —— Wails 模板 Dockerfile：服务模式镜像与交叉编译镜像（影响镜像构建）
build/linux/ —— Linux 打包资源：AppImage、nfpm、桌面入口与安装脚本（影响 Linux 分发）
build/linux/appimage/ —— AppImage 打包脚本目录（影响 AppImage 产物）
build/linux/nfpm/ —— nfpm 打包配置与维护脚本（影响 deb/rpm 包）
build/linux/nfpm/scripts/ —— deb/rpm 安装与卸载维护脚本（影响安装流程）
build/windows/ —— Windows 打包资源：图标、版本信息、manifest、NSIS 与 MSIX（影响 Windows 分发）
build/windows/msix/ —— MSIX 应用清单与模板（影响 MSIX 包）
build/windows/nsis/ —— NSIS 安装器脚本（影响安装包）

## 三、docker/ 与 .github/

.github/ —— GitHub 仓库配置目录（影响 CI 与协作）
.github/workflows/ —— GitHub Actions 工作流（影响 CI 与发布）
docker/ —— 自托管同步服务端容器化文件（影响服务端部署）
docker/docker-compose.yml —— server + PostgreSQL 编排：健康检查、只读根文件系统与网络隔离（影响部署拓扑）
docker/Dockerfile.server —— 服务端多阶段镜像：alpine 构建、distroless 非 root 运行（影响镜像）
docker/.env.example —— 环境变量模板，无真实密钥（影响部署配置）
docker/README.md —— Docker 部署、反代、备份与安全清单（影响运维）
.github/workflows/ci.yml —— CI：Go 测试/格式、服务端测试、前端类型检查与构建、Windows 桌面构建（影响合并与发布门禁）
.github/workflows/release.yml —— 标签触发的发布流水线：多平台构建、SHA256SUMS 与 Release 上传（影响正式发布）

## 四、仓库根文件

README.md —— 仓库说明入口（简体中文基准），含安装、使用与安全说明（影响外部认知）
README.en.md —— 英文版仓库说明，内容须与简体中文一致（影响英文读者）
README.es.md —— 西班牙语版仓库说明，内容须与简体中文一致（影响西语读者）
README.zh-TW.md —— 繁体中文版仓库说明，内容须与简体中文一致（影响繁体读者）
README.ja.md —— 日语版仓库说明，内容须与简体中文一致（影响日语读者）
LICENSE —— MIT 许可证（影响授权）
.gitignore —— 忽略构建产物、用户数据与密钥（影响提交范围）
Taskfile.yml —— 根任务编排：构建、测试、打包、校验和与清理（影响本地与 CI 命令）
AGENTS.md —— 索引协议触发器，规定必读顺序与回改要求（影响 AI 协作）
scripts/ —— 验收与运维脚本目录：ui-smoke.mjs（CDP 界面冒烟）与 sync-e2e（双设备同步验证），影响发布前验证流程
tools/ —— 构建期工具：gen-web-schema 生成 Web 设置镜像、sign-update 签名发布校验文件（影响设置一致性与发布安全）
