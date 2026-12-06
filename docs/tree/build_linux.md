# TREE_MAP · build/linux

> 覆盖 Linux 打包资源（AppImage、nfpm、桌面入口与安装脚本）。修改影响 Linux 分发。

build/linux/Taskfile.yml —— Linux 构建与 deb/rpm/AppImage 打包任务（影响 Linux 分发）
build/linux/desktop —— .desktop 桌面入口：名称、Exec、图标与分类（影响应用菜单）
build/linux/appimage/build.sh —— AppImage 打包脚本（影响 AppImage 产物）
build/linux/nfpm/nfpm.yaml —— nfpm 配置：包名、版本、依赖与脚本挂载（影响 deb/rpm 包）
build/linux/nfpm/scripts/preinstall.sh —— 安装前维护脚本（影响安装流程）
build/linux/nfpm/scripts/postinstall.sh —— 安装后维护脚本，如刷新桌面数据库（影响安装流程）
build/linux/nfpm/scripts/preremove.sh —— 卸载前维护脚本（影响卸载流程）
build/linux/nfpm/scripts/postremove.sh —— 卸载后清理脚本（影响卸载流程）