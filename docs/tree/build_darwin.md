# TREE_MAP · build/darwin

> 覆盖 macOS 打包资源与任务。修改影响 macOS 分发（当前未在 macOS 实测）。

build/darwin/Taskfile.yml —— macOS 构建/打包/签名/公证任务（影响 macOS 分发流程）
build/darwin/Info.plist —— 正式包 Bundle 元数据：标识、版本、可执行文件名（影响 macOS 应用信息）
build/darwin/Info.dev.plist —— 开发包 Bundle 元数据（影响 macOS 开发运行）
build/darwin/icons.icns —— macOS 应用图标（影响应用图标）
build/darwin/Assets.car —— 编译后的 macOS 图标资产目录（影响图标外观）
build/darwin/dmg-background.png —— DMG 安装界面背景图（影响安装体验）
build/darwin/dmg-file-icon.icns —— DMG 卷图标（影响安装体验）
build/darwin/dmg-file-icon.png —— DMG 卷图标位图源（影响安装体验）