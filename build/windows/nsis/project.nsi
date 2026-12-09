Unicode true

####
## Todo Flow Windows 安装程序
##
## 与 Wails 默认模板的差异：
##   1. 五种语言（简中/繁中/英文/日文/西文），启动时先选语言，默认简体中文；
##   2. 自定义“选择目标位置”页面：路径编辑 + 盘符下拉 + 浏览按钮；
##   3. 默认安装到 %ProgramFiles(x86)%\Todo Flow，切换盘符时只替换盘符。
##
## 手动调试（先构建 bin/todoflow.exe）：
##   makensis -DARG_WAILS_AMD64_BINARY=..\..\..\bin\todoflow.exe project.nsi
####

# 让 wails_tools.nsh 使用本安装器的本地化文案（不定义则会回退为英文默认值）
!define WAILS_INSTALL_WEBVIEW_DETAILPRINT "$(TF_WEBVIEW2)"
!define WAILS_WIN10_REQUIRED "$(TF_WIN10_REQUIRED)"
!define WAILS_ARCHITECTURE_NOT_SUPPORTED "$(TF_ARCH_UNSUPPORTED)"

!include "wails_tools.nsh"

# 版本信息必须由四段组成
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

ManifestDPIAware true

!include "MUI.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!define MUI_ABORTWARNING
# 完成页提供“运行 Todo Flow”勾选框：默认不勾选，勾选则安装结束后直接启动
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "$(TF_FINISH_RUN)"
!define MUI_FINISHPAGE_RUN_NOTCHECKED

# 安装目录的相对路径：切换盘符时只替换盘符，其余部分保持不变
!if "${WAILS_INSTALL_SCOPE}" == "user"
    !define INSTALL_RELPATH "Programs\${INFO_PRODUCTNAME}"
!else
    !define INSTALL_RELPATH "Program Files (x86)\${INFO_PRODUCTNAME}"
!endif

# 首个页面：选择安装语言（全部本地化）
Page custom tfLangPageCreate tfLangPageLeave

!insertmacro MUI_PAGE_WELCOME
Page custom tfDirPageCreate tfDirPageLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_INSTFILES

# 第一个语言为默认语言（简体中文）
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "TradChinese"
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Japanese"
!insertmacro MUI_LANGUAGE "Spanish"

!include "lang_strings.nsh"
!include "install_lang_page.nsh"
!include "install_dir_page.nsh"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"

!if "${WAILS_INSTALL_SCOPE}" == "user"
    InstallDir "$LOCALAPPDATA\${INSTALL_RELPATH}"
!else
    InstallDir "$PROGRAMFILES32\${INFO_PRODUCTNAME}"
!endif

ShowInstDetails show

Function .onInit
    # 语言页选择后会用 /TF_LANG=<id> 重启安装器；在向导创建前设置语言才会生效
    ${GetParameters} $R0
    ClearErrors
    ${GetOptions} "$R0" "/TF_LANG=" $R1
    ${If} $R1 != ""
        StrCpy $LANGUAGE $R1
    ${EndIf}

    # 已安装过则沿用上次的安装位置
    ReadRegStr $0 HKLM "${UNINST_KEY}" "InstallLocation"
    ${If} $0 != ""
    ${AndIf} ${FileExists} "$0\uninstall.exe"
        StrCpy $INSTDIR "$0"
    ${EndIf}

    !insertmacro wails.checkArchitecture
FunctionEnd

Section
    !insertmacro wails.setShellContext

    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR

    !insertmacro wails.files

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    !insertmacro wails.writeUninstaller

    !if "${WAILS_INSTALL_SCOPE}" == "user"
        WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    !else
        WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    !endif
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    # 先把工作目录移出安装目录，否则卸载程序占用 $INSTDIR 会导致空目录残留
    SetOutPath $TEMP

    RMDir /r "$AppData\${PRODUCT_EXECUTABLE}"

    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    !insertmacro wails.deleteUninstaller
SectionEnd
