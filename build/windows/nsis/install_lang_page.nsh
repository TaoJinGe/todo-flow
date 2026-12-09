# “选择安装语言”页面
#
# 职责：只负责收集安装语言。界面完全本地化（含“确定/取消”按钮）。
# 说明：NSIS 的语言表在向导创建时即固定，页面里改 $LANGUAGE 不会重绘已有界面，
#       因此当用户选择的语言与当前语言不同时，用 /LANG=<id> 重启一次安装器，
#       新进程在 .onInit 前就按该语言加载界面；重启后本页面自动跳过。
#       若选择与当前语言一致（中文系统上的默认情况），不重启、直接继续。

!include "nsDialogs.nsh"
!include "LogicLib.nsh"
!include "WinMessages.nsh"
!include "FileFunc.nsh"

Var tfLangCombo

# 命令行里是否已带 /TF_LANG=<id>（由本页重启而来）
Function tfLangAlreadyChosen
    ${GetParameters} $R0
    ClearErrors
    ${GetOptions} "$R0" "/TF_LANG=" $R1
    ${If} $R1 == ""
        StrCpy $R2 0
    ${Else}
        StrCpy $R2 1
    ${EndIf}
FunctionEnd

Function tfLangPageCreate
    Call tfLangAlreadyChosen
    ${If} $R2 == 1
        Abort
    ${EndIf}

    !insertmacro MUI_HEADER_TEXT "$(TF_LANGDLG_TITLE)" ""

    nsDialogs::Create 1018
    Pop $0
    ${If} $0 == error
        Abort
    ${EndIf}

    ${NSD_CreateLabel} 0 0 100% 24u "$(TF_LANGDLG_INFO)"
    Pop $0

    ${NSD_CreateComboBox} 0 26u 100% 70u ""
    Pop $tfLangCombo
    ${NSD_CB_AddString} $tfLangCombo "简体中文"
    ${NSD_CB_AddString} $tfLangCombo "English"
    ${NSD_CB_AddString} $tfLangCombo "繁體中文"
    ${NSD_CB_AddString} $tfLangCombo "日本語"
    ${NSD_CB_AddString} $tfLangCombo "Español"

    Call tfLangPreselect

    # 把向导的“下一步”按钮改为“确定”，使其成为语言确认按钮
    GetDlgItem $2 $HWNDPARENT 1
    SendMessage $2 ${WM_SETTEXT} 0 "STR:$(TF_LANGDLG_OK)"

    nsDialogs::Show
FunctionEnd

# 按当前语言预选下拉项
Function tfLangPreselect
    StrCpy $0 0
    ${If} $LANGUAGE == 1033
        StrCpy $0 1
    ${ElseIf} $LANGUAGE == 1028
        StrCpy $0 2
    ${ElseIf} $LANGUAGE == 1041
        StrCpy $0 3
    ${ElseIf} $LANGUAGE == 3082
        StrCpy $0 4
    ${EndIf}
    ${NSD_CB_SetSelectionIndex} $tfLangCombo $0
FunctionEnd

# 选择的语言与当前语言不同则以该语言重启安装器
Function tfLangPageLeave
    ${NSD_CB_GetSelectionIndex} $tfLangCombo $0
    ${If} $0 == 1
        StrCpy $1 1033
    ${ElseIf} $0 == 2
        StrCpy $1 1028
    ${ElseIf} $0 == 3
        StrCpy $1 1041
    ${ElseIf} $0 == 4
        StrCpy $1 3082
    ${Else}
        StrCpy $1 2052
    ${EndIf}

    ${If} $1 != $LANGUAGE
        Exec '"$EXEPATH" /TF_LANG=$1'
        Quit
    ${EndIf}
FunctionEnd
