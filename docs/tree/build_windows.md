# TREE_MAP · build/windows

> 覆盖 Windows 构建与打包资源（图标、版本信息、manifest、NSIS、MSIX）。修改影响 Windows 安装包。
> 注意：`build/windows/nsis/*.nsi` 与 `*.nsh` 为 Unicode 安装器源码，必须保存为 **带 BOM 的 UTF-8**，否则 makensis 报 “Bad text encoding”。

build/windows/Taskfile.yml —— Windows 构建、NSIS/MSIX 打包与签名任务（影响 Windows 分发）
build/windows/icon.ico —— Windows 应用与托盘图标，被 main.go 嵌入（影响图标显示）
build/windows/info.json —— 可执行文件版本信息资源（影响文件属性）
build/windows/wails.exe.manifest —— Windows 应用 manifest：DPI 感知与通用控件（影响窗口渲染）
build/windows/msix/app_manifest.xml —— MSIX 应用清单（影响 MSIX 包）
build/windows/msix/template.xml —— MSIX 清单模板，由任务填充（影响 MSIX 包）
build/windows/nsis/project.nsi —— NSIS 安装器主脚本：五语言、语言页与目录页、完成页「立即运行」勾选、默认安装到 `%ProgramFiles(x86)%\Todo Flow`、写 InstallLocation、卸载前切换工作目录（影响安装包）
build/windows/nsis/lang_strings.nsh —— 安装器五语言自定义文案（语言页、目录页、WebView2 明细、平台与架构提示）
build/windows/nsis/install_lang_page.nsh —— “选择安装语言”页面：五语言下拉与“确定”按钮；切换语言时以 `/TF_LANG=<id>` 重启安装器使语言在向导创建前生效（影响首屏语言）
build/windows/nsis/install_dir_page.nsh —— “选择目标位置”页面：路径编辑、盘符下拉（固定/可移动磁盘）、浏览按钮、目标盘可用空间提示；切换盘符只替换盘符（影响安装落点）
build/windows/nsis/wails_tools.nsh —— NSIS 辅助宏：架构、WebView2 与注册表（影响安装器）
