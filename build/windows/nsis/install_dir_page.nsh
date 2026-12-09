# 自定义“选择目标位置”页面
#
# 职责：只负责目录选择页的界面与输入校验（路径编辑、盘符下拉、浏览按钮、可用空间提示）。
# 依赖：project.nsi 提供 INSTALL_RELPATH；lang_strings.nsh 提供 $(TF_*) 文案。
# 影响：安装落点。切换盘符时仅替换盘符，保留 "\Program Files (x86)\Todo Flow" 相对路径。

!include "nsDialogs.nsh"
!include "LogicLib.nsh"

Var tfDirEdit
Var tfDirCombo
Var tfDirBrowse
Var tfDirSpace

# 创建页面控件
Function tfDirPageCreate
    !insertmacro MUI_HEADER_TEXT "$(TF_DIR_TITLE)" "$(TF_DIR_SUBTITLE)"

    nsDialogs::Create 1018
    Pop $0
    ${If} $0 == error
        Abort
    ${EndIf}

    ${NSD_CreateLabel} 0 0 100% 22u "$(TF_DIR_INFO)"
    Pop $0
    ${NSD_CreateLabel} 0 20u 100% 12u "$(TF_DIR_HINT)"
    Pop $0

    ${NSD_CreateText} 0 36u -100u 13u "$INSTDIR"
    Pop $tfDirEdit

    # 盘符选择用“只能从列表选”的下拉框（CBS_DROPDOWNLIST）：
    # 文本不可编辑、不会被划选变蓝，点击后从列表里点一下就切换
    nsDialogs::CreateControl "COMBOBOX" \
        "${DEFAULT_STYLES}|${WS_TABSTOP}|${WS_VSCROLL}|${CBS_DROPDOWNLIST}|${CBS_HASSTRINGS}" \
        "${WS_EX_CLIENTEDGE}" -98u 36u 56u 90u ""
    Pop $tfDirCombo

    ${NSD_CreateButton} -38u 36u 38u 13u "$(TF_DIR_BROWSE)"
    Pop $tfDirBrowse
    ${NSD_OnClick} $tfDirBrowse tfDirBrowseClick

    ${NSD_CreateLabel} 0 54u 100% 12u ""
    Pop $tfDirSpace

    ${NSD_OnChange} $tfDirCombo tfDirDriveChange

    Call tfDirFillDrives
    Call tfDirUpdateSpace

    nsDialogs::Show
FunctionEnd

# 离开页面时把编辑框内容写回 $INSTDIR
Function tfDirPageLeave
    ${NSD_GetText} $tfDirEdit $INSTDIR
    ${If} $INSTDIR == ""
        MessageBox MB_OK|MB_ICONEXCLAMATION "$(TF_DIR_EMPTY)"
        Abort
    ${EndIf}
FunctionEnd

# 枚举本机可安装的盘符（固定磁盘 3 与可移动磁盘 2），填入下拉框
Function tfDirFillDrives
    StrCpy $0 "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    StrCpy $1 0

    tf.drives_loop:
        StrCpy $2 $0 1 $1
        ${If} $2 == ""
            Goto tf.drives_done
        ${EndIf}
        StrCpy $3 "$2:\"
        System::Call 'kernel32::GetDriveType(t "$3") i .r4'
        ${If} $4 == 3
        ${OrIf} $4 == 2
            ${NSD_CB_AddString} $tfDirCombo "$2:"
        ${EndIf}
        IntOp $1 $1 + 1
        Goto tf.drives_loop

    tf.drives_done:
    StrCpy $0 $INSTDIR 2
    ${NSD_CB_SelectString} $tfDirCombo "$0"
FunctionEnd

# 切换盘符：只替换盘符，保留后面的相对路径。
# 注意：CBN_SELCHANGE 触发时编辑区文本可能尚未更新，不能用 WM_GETTEXT 取盘符，
# 改为读取选中索引后按同样的枚举规则还原盘符。
Function tfDirDriveChange
    StrCpy $0 $tfDirCombo
    System::Call 'user32::SendMessage(p r0, i 0x0147, p 0, p 0) i .r0'  # CB_GETCURSEL

    StrCpy $1 "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    StrCpy $2 0
    StrCpy $3 -1
    StrCpy $7 ""

    tf.dc_loop:
        StrCpy $4 $1 1 $2
        ${If} $4 == ""
            Goto tf.dc_apply
        ${EndIf}
        StrCpy $5 "$4:\"
        System::Call 'kernel32::GetDriveType(t "$5") i .r6'
        ${If} $6 == 3
        ${OrIf} $6 == 2
            IntOp $3 $3 + 1
            ${If} $3 == $0
                StrCpy $7 "$4:"
                Goto tf.dc_apply
            ${EndIf}
        ${EndIf}
        IntOp $2 $2 + 1
        Goto tf.dc_loop

    tf.dc_apply:
    ${If} $7 == ""
        Return
    ${EndIf}

    ${NSD_GetText} $tfDirEdit $1
    StrCpy $2 $1 1 1
    ${If} $2 == ":"
        StrCpy $3 $1 "" 2
        StrCpy $1 "$7$3"
    ${Else}
        StrCpy $1 "$7\${INSTALL_RELPATH}"
    ${EndIf}
    ${NSD_SetText} $tfDirEdit "$1"
    StrCpy $INSTDIR "$1"
    Call tfDirUpdateSpace
FunctionEnd

# 浏览按钮：选择任意文件夹，并同步盘符下拉
Function tfDirBrowseClick
    ${NSD_GetText} $tfDirEdit $0
    nsDialogs::SelectFolderDialog "$(TF_DIR_FOLDER)" "$0"
    Pop $1
    ${If} $1 != error
    ${AndIf} $1 != ""
        ${NSD_SetText} $tfDirEdit "$1"
        StrCpy $2 $1 2
        ${NSD_CB_SelectString} $tfDirCombo "$2"
        StrCpy $INSTDIR "$1"
        Call tfDirUpdateSpace
    ${EndIf}
FunctionEnd

# 显示目标磁盘真实可用空间
Function tfDirUpdateSpace
    StrCpy $0 $INSTDIR 2
    ${DriveSpace} "$0\" "/D=F /S=M" $1
    ${NSD_SetText} $tfDirSpace "$(TF_SPACE_PREFIX)$1$(TF_SPACE_SUFFIX)"
FunctionEnd
