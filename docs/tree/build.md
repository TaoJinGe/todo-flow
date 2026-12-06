# TREE_MAP · build（根）

> 覆盖 `build/` 根文件与 `build/appicon.icon/` 子目录。路径均为 Wails 构建资产。

build/config.yml —— Wails 项目配置：应用信息、版本与 dev 启动（影响构建元数据）
build/Taskfile.yml —— 构建公共任务：依赖、绑定、图标与 Docker（影响构建流程，模板豁免）
build/appicon.png —— 应用图标源图，供 `wails3 generate icons` 使用（影响应用图标）
build/appicon.icon/icon.json —— macOS Icon Composer 图层定义（影响 macOS 图标）
build/appicon.icon/Assets/wails_icon_vector.svg —— 图标矢量图层资源（影响 macOS 图标渲染）