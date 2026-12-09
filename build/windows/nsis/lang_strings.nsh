# 安装程序自定义文案（五语言）
#
# 职责：集中维护本安装器自有界面的多语言字符串，不包含 MUI 自带页面文案。
# 使用方：project.nsi（MUI 语言声明之后）、install_dir_page.nsh（页面函数）。
# 修改影响：安装界面可见文字；不改变安装行为。

!macro TF_LANG_STRING NAME SC TC EN JA ES
    LangString ${NAME} ${LANG_SIMPCHINESE} "${SC}"
    LangString ${NAME} ${LANG_TRADCHINESE} "${TC}"
    LangString ${NAME} ${LANG_ENGLISH}    "${EN}"
    LangString ${NAME} ${LANG_JAPANESE}   "${JA}"
    LangString ${NAME} ${LANG_SPANISH}    "${ES}"
!macroend

# 语言选择对话框（MUI 默认使用英文常量，必须显式本地化）
!insertmacro TF_LANG_STRING TF_LANGDLG_TITLE \
    "选择安装语言" \
    "選擇安裝語言" \
    "Choose Setup Language" \
    "セットアップ言語の選択" \
    "Elegir idioma de instalación"

!insertmacro TF_LANG_STRING TF_LANGDLG_INFO \
    "选择安装时使用的语言。" \
    "選擇安裝時使用的語言。" \
    "Select the language to use during installation." \
    "インストール時に使用する言語を選択してください。" \
    "Seleccione el idioma que se usará durante la instalación."

!insertmacro TF_LANG_STRING TF_LANGDLG_OK \
    "确定" \
    "確定" \
    "OK" \
    "OK" \
    "Aceptar"

# 目录页标题与说明
!insertmacro TF_LANG_STRING TF_DIR_TITLE \
    "选择目标位置" \
    "選擇目標位置" \
    "Choose Install Location" \
    "インストール先の選択" \
    "Elegir ubicación de instalación"

!insertmacro TF_LANG_STRING TF_DIR_SUBTITLE \
    "您想将 $(^NameDA) 安装在哪里？" \
    "您想將 $(^NameDA) 安裝在哪裡？" \
    "Where should $(^NameDA) be installed?" \
    "$(^NameDA) をインストールする場所を選択してください。" \
    "¿Dónde desea instalar $(^NameDA)?"

!insertmacro TF_LANG_STRING TF_DIR_INFO \
    "安装程序会将 $(^NameDA) 安装到下面的文件夹中。" \
    "安裝程式會將 $(^NameDA) 安裝到下面的資料夾中。" \
    "Setup will install $(^NameDA) into the following folder." \
    "セットアップは $(^NameDA) を次のフォルダーにインストールします。" \
    "El instalador colocará $(^NameDA) en la siguiente carpeta."

!insertmacro TF_LANG_STRING TF_DIR_HINT \
    "点击“下一步”继续。如需选择其他文件夹，请点击“浏览”。" \
    "點擊「下一步」繼續。如需選擇其他資料夾，請點擊「瀏覽」。" \
    "Click Next to continue. To select a different folder, click Browse." \
    "［次へ］をクリックすると続行します。別のフォルダーを選ぶには［参照］をクリックしてください。" \
    "Pulse Siguiente para continuar. Para elegir otra carpeta, pulse Examinar."

# 目录页控件
!insertmacro TF_LANG_STRING TF_DIR_BROWSE \
    "浏览(&R)..." \
    "瀏覽(&R)..." \
    "&Browse..." \
    "参照(&R)..." \
    "E&xaminar..."

!insertmacro TF_LANG_STRING TF_DIR_FOLDER \
    "选择安装文件夹" \
    "選擇安裝資料夾" \
    "Select Install Folder" \
    "インストール先フォルダーの選択" \
    "Seleccionar carpeta de instalación"

!insertmacro TF_LANG_STRING TF_DIR_EMPTY \
    "请选择一个安装位置。" \
    "請選擇一個安裝位置。" \
    "Please choose an install location." \
    "インストール先を指定してください。" \
    "Elija una ubicación de instalación."

# 可用空间提示（前缀 + 数值 + 后缀）
!insertmacro TF_LANG_STRING TF_SPACE_PREFIX \
    "目标磁盘可用空间：" \
    "目標磁碟可用空間：" \
    "Free space on the target drive: " \
    "対象ドライブの空き容量: " \
    "Espacio libre en la unidad de destino: "

!insertmacro TF_LANG_STRING TF_SPACE_SUFFIX \
    " MB" \
    " MB" \
    " MB" \
    " MB" \
    " MB"

# 完成页“运行程序”勾选框文案
!insertmacro TF_LANG_STRING TF_FINISH_RUN \
    "立即运行 Todo Flow" \
    "立即執行 Todo Flow" \
    "Run Todo Flow now" \
    "Todo Flow を今すぐ実行する" \
    "Ejecutar Todo Flow ahora"

# 运行时安装 WebView2 的明细文案
!insertmacro TF_LANG_STRING TF_WEBVIEW2 \
    "正在安装 WebView2 运行时" \
    "正在安裝 WebView2 執行階段" \
    "Installing WebView2 Runtime" \
    "WebView2 ランタイムをインストールしています" \
    "Instalando WebView2 Runtime"

# 平台与架构校验文案
!insertmacro TF_LANG_STRING TF_WIN10_REQUIRED \
    "本程序仅支持 Windows 10（Server 2016）及更高版本。" \
    "本程式僅支援 Windows 10（Server 2016）及更新版本。" \
    "This product requires Windows 10 (Server 2016) or later." \
    "この製品は Windows 10 (Server 2016) 以降が必要です。" \
    "Este producto requiere Windows 10 (Server 2016) o posterior."

!insertmacro TF_LANG_STRING TF_ARCH_UNSUPPORTED \
    "当前 Windows 架构不受支持，本安装包支持的架构：${ARCH}" \
    "目前 Windows 架構不受支援，本安裝包支援的架構：${ARCH}" \
    "This Windows architecture is not supported. Supported: ${ARCH}" \
    "現在の Windows アーキテクチャには対応していません。対応: ${ARCH}" \
    "Esta arquitectura de Windows no es compatible. Compatible: ${ARCH}"
