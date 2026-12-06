# TREE_MAP · build/windows

> 覆盖 Windows 构建与打包资源（图标、版本信息、manifest、NSIS、MSIX）。修改影响 Windows 安装包。

build/windows/Taskfile.yml —— Windows 构建、NSIS/MSIX 打包与签名任务（影响 Windows 分发）
build/windows/icon.ico —— Windows 应用与托盘图标，被 main.go 嵌入（影响图标显示）
build/windows/info.json —— 可执行文件版本信息资源（影响文件属性）
build/windows/wails.exe.manifest —— Windows 应用 manifest：DPI 感知与通用控件（影响窗口渲染）
build/windows/msix/app_manifest.xml —— MSIX 应用清单（影响 MSIX 包）
build/windows/msix/template.xml —— MSIX 清单模板，由任务填充（影响 MSIX 包）
build/windows/nsis/project.nsi —— NSIS 安装器脚本：安装目录、快捷方式与卸载（影响安装包）
build/windows/nsis/wails_tools.nsh —— NSIS 辅助宏：架构、WebView2 与注册表（影响安装器）