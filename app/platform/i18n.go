package platform

// 托盘、通知等系统级文本的本地化资源。必须与前端语言代码一致。
var systemStrings = map[string]map[string]string{
	"zh-CN": {
		"open":          "打开主界面",
		"hide":          "隐藏主界面",
		"quickAdd":      "快速添加任务",
		"today":         "打开今日待办",
		"settings":      "打开设置",
		"sync":          "手动同步",
		"checkUpdate":   "检查更新",
		"quit":          "退出 Todo Flow",
		"trayTooltip":   "Todo Flow 待办与时间管理",
		"syncError":     "同步异常",
		"syncOk":        "同步正常",
		"notifyTitle":   "Todo Flow",
		"reminderTitle": "任务提醒",
		"habitTitle":    "习惯提醒",
		"focusTitle":    "专注结束",
		"dailyTitle":    "今日待办",
		"quitConfirm":   "退出 Todo Flow？",
		"updateReady":   "发现新版本",
		"updateNone":    "当前已是最新版本",
	},
	"en": {
		"open":          "Open",
		"hide":          "Hide",
		"quickAdd":      "Quick add task",
		"today":         "Today",
		"settings":      "Settings",
		"sync":          "Sync now",
		"checkUpdate":   "Check for updates",
		"quit":          "Quit Todo Flow",
		"trayTooltip":   "Todo Flow tasks & time management",
		"syncError":     "Sync error",
		"syncOk":        "Sync OK",
		"notifyTitle":   "Todo Flow",
		"reminderTitle": "Task reminder",
		"habitTitle":    "Habit reminder",
		"focusTitle":    "Focus session finished",
		"dailyTitle":    "Today",
		"quitConfirm":   "Quit Todo Flow?",
		"updateReady":   "A new version is available",
		"updateNone":    "You are on the latest version",
	},
	"es": {
		"open":          "Abrir",
		"hide":          "Ocultar",
		"quickAdd":      "Añadir tarea rápida",
		"today":         "Hoy",
		"settings":      "Ajustes",
		"sync":          "Sincronizar ahora",
		"checkUpdate":   "Buscar actualizaciones",
		"quit":          "Salir de Todo Flow",
		"trayTooltip":   "Todo Flow: tareas y gestión del tiempo",
		"syncError":     "Error de sincronización",
		"syncOk":        "Sincronización correcta",
		"notifyTitle":   "Todo Flow",
		"reminderTitle": "Recordatorio de tarea",
		"habitTitle":    "Recordatorio de hábito",
		"focusTitle":    "Sesión de concentración finalizada",
		"dailyTitle":    "Hoy",
		"quitConfirm":   "¿Salir de Todo Flow?",
		"updateReady":   "Hay una nueva versión disponible",
		"updateNone":    "Ya tienes la última versión",
	},
	"zh-TW": {
		"open":          "開啟主介面",
		"hide":          "隱藏主介面",
		"quickAdd":      "快速新增任務",
		"today":         "開啟今日待辦",
		"settings":      "開啟設定",
		"sync":          "手動同步",
		"checkUpdate":   "檢查更新",
		"quit":          "退出 Todo Flow",
		"trayTooltip":   "Todo Flow 待辦與時間管理",
		"syncError":     "同步異常",
		"syncOk":        "同步正常",
		"notifyTitle":   "Todo Flow",
		"reminderTitle": "任務提醒",
		"habitTitle":    "習慣提醒",
		"focusTitle":    "專注結束",
		"dailyTitle":    "今日待辦",
		"quitConfirm":   "退出 Todo Flow？",
		"updateReady":   "發現新版本",
		"updateNone":    "目前已是最新版本",
	},
	"ja": {
		"open":          "メイン画面を開く",
		"hide":          "メイン画面を隠す",
		"quickAdd":      "タスクをすばやく追加",
		"today":         "今日のタスク",
		"settings":      "設定を開く",
		"sync":          "今すぐ同期",
		"checkUpdate":   "アップデートを確認",
		"quit":          "Todo Flow を終了",
		"trayTooltip":   "Todo Flow タスクと時間管理",
		"syncError":     "同期エラー",
		"syncOk":        "同期済み",
		"notifyTitle":   "Todo Flow",
		"reminderTitle": "タスクのリマインダー",
		"habitTitle":    "習慣のリマインダー",
		"focusTitle":    "集中セッション終了",
		"dailyTitle":    "今日",
		"quitConfirm":   "Todo Flow を終了しますか？",
		"updateReady":   "新しいバージョンがあります",
		"updateNone":    "最新バージョンです",
	},
}

// Tr 按语言取系统文本，缺失时回退简体中文（供服务层复用）。
func Tr(lang, key string) string {
	return tr(lang, key)
}

// tr 按语言取系统文本，缺失时回退简体中文。
func tr(lang, key string) string {
	if m, ok := systemStrings[lang]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	if v, ok := systemStrings["zh-CN"][key]; ok {
		return v
	}
	return key
}
