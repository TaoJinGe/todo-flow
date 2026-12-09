// Package settings 定义设置项的唯一权威清单（键、类型、默认值、作用域）。
// 前端通过 SettingsService.Schema() 获取，不在前端重复维护默认值。
package settings

// 作用域：local 仅本机保存且不参与同步；synced 随用户偏好跨设备同步。
const (
	ScopeLocal  = "local"
	ScopeSynced = "synced"
)

// 分类，与设置中心导航一一对应。
const (
	CategoryGeneral       = "general"
	CategoryLaunch        = "launch"
	CategoryWindow        = "window"
	CategoryShortcuts     = "shortcuts"
	CategoryAppearance    = "appearance"
	CategoryTasks         = "tasks"
	CategoryDateTime      = "datetime"
	CategoryNotifications = "notifications"
	CategoryFocus         = "focus"
	CategorySync          = "sync"
	CategoryData          = "data"
	CategoryUpdate        = "update"
)

// Item 描述单个设置项。
type Item struct {
	Key      string `json:"key"`
	Type     string `json:"type"`
	Default  string `json:"default"`
	Scope    string `json:"scope"`
	Category string `json:"category"`
	Restart  bool   `json:"restart"`
}

func s(key, typ, def, scope, category string) Item {
	return Item{Key: key, Type: typ, Default: def, Scope: scope, Category: category}
}

// restart 标记需要重启软件才能完全生效的设置项。
func restart(item Item) Item {
	item.Restart = true
	return item
}

// ShortcutActions 是可配置的全局快捷键动作。
var ShortcutActions = []string{
	"shortcuts.global.toggleMain",
	"shortcuts.global.quickAdd",
	"shortcuts.global.inbox",
	"shortcuts.global.today",
	"shortcuts.global.search",
	"shortcuts.global.settings",
}

// Items 是全部设置项的权威定义。
var Items = []Item{
	// 常规
	s("general.language", "string", "zh-CN", ScopeSynced, CategoryGeneral),
	s("general.startAtLogin", "boolean", "false", ScopeLocal, CategoryGeneral),
	restart(s("general.singleInstance", "boolean", "true", ScopeLocal, CategoryGeneral)),
	s("general.backgroundPersist", "boolean", "true", ScopeLocal, CategoryGeneral),
	s("general.defaultPage", "string", "board", ScopeSynced, CategoryGeneral),
	s("general.defaultListId", "string", "inbox", ScopeSynced, CategoryGeneral),
	s("general.defaultView", "string", "board", ScopeSynced, CategoryGeneral),
	s("general.restoreLastLocation", "boolean", "false", ScopeLocal, CategoryGeneral),
	s("general.restoreLastList", "boolean", "true", ScopeLocal, CategoryGeneral),
	s("general.checkUpdateOnStart", "boolean", "true", ScopeSynced, CategoryGeneral),

	// 启动方式
	restart(s("launch.mode", "string", "normal", ScopeLocal, CategoryLaunch)),

	// 窗口行为
	s("window.closeAction", "string", "tray", ScopeLocal, CategoryWindow),
	s("window.minimizeAction", "string", "taskbar", ScopeLocal, CategoryWindow),
	s("window.alwaysOnTop", "boolean", "false", ScopeLocal, CategoryWindow),
	s("window.activateOnShow", "boolean", "true", ScopeLocal, CategoryWindow),
	s("window.restoreLastState", "boolean", "true", ScopeLocal, CategoryWindow),
	s("window.rememberSize", "boolean", "true", ScopeLocal, CategoryWindow),
	s("window.rememberPosition", "boolean", "true", ScopeLocal, CategoryWindow),
	s("window.showOnCurrentMonitor", "boolean", "false", ScopeLocal, CategoryWindow),

	// 快捷键
	s("shortcuts.enabled", "boolean", "true", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.toggleMain", "string", "Ctrl+Shift+Space", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.quickAdd", "string", "Ctrl+Shift+A", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.inbox", "string", "Ctrl+Shift+I", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.today", "string", "Ctrl+Shift+T", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.search", "string", "Ctrl+Shift+F", ScopeLocal, CategoryShortcuts),
	s("shortcuts.global.settings", "string", "Ctrl+Shift+,", ScopeLocal, CategoryShortcuts),

	// 外观
	s("appearance.theme", "string", "system", ScopeSynced, CategoryAppearance),
	s("appearance.accent", "string", "#3b82f6", ScopeSynced, CategoryAppearance),
	s("appearance.fontSize", "number", "14", ScopeSynced, CategoryAppearance),
	s("appearance.zoom", "number", "1", ScopeSynced, CategoryAppearance),
	s("appearance.density", "string", "normal", ScopeSynced, CategoryAppearance),
	s("appearance.sidebarVisible", "boolean", "true", ScopeSynced, CategoryAppearance),
	s("appearance.detailVisible", "boolean", "true", ScopeSynced, CategoryAppearance),
	s("appearance.boardColumnWidth", "number", "282", ScopeSynced, CategoryAppearance),
	s("appearance.cardFields", "json", `["date","priority","tags","subtasks"]`, ScopeSynced, CategoryAppearance),
	s("appearance.showTaskCounts", "boolean", "true", ScopeSynced, CategoryAppearance),
	s("appearance.showCompleted", "boolean", "true", ScopeSynced, CategoryAppearance),
	s("appearance.animations", "boolean", "true", ScopeSynced, CategoryAppearance),

	// 任务偏好
	s("tasks.defaultListId", "string", "inbox", ScopeSynced, CategoryTasks),
	s("tasks.defaultPriority", "number", "0", ScopeSynced, CategoryTasks),
	s("tasks.defaultDue", "string", "none", ScopeSynced, CategoryTasks),
	s("tasks.defaultReminderMinutes", "number", "0", ScopeSynced, CategoryTasks),
	s("tasks.defaultSort", "string", "manual", ScopeSynced, CategoryTasks),
	s("tasks.defaultGroup", "string", "none", ScopeSynced, CategoryTasks),
	s("tasks.insertAtTop", "boolean", "true", ScopeSynced, CategoryTasks),
	s("tasks.hideCompleted", "boolean", "false", ScopeSynced, CategoryTasks),
	s("tasks.naturalLanguage", "boolean", "true", ScopeSynced, CategoryTasks),
	s("tasks.confirmComplete", "boolean", "false", ScopeSynced, CategoryTasks),
	s("tasks.confirmDelete", "boolean", "true", ScopeSynced, CategoryTasks),
	s("tasks.trashRetentionDays", "number", "30", ScopeLocal, CategoryTasks),

	// 日期时间
	s("datetime.dateFormat", "string", "YYYY-MM-DD", ScopeSynced, CategoryDateTime),
	s("datetime.timeFormat", "string", "24", ScopeSynced, CategoryDateTime),
	s("datetime.weekStart", "number", "1", ScopeSynced, CategoryDateTime),
	s("datetime.followSystemTimezone", "boolean", "true", ScopeSynced, CategoryDateTime),
	s("datetime.timezone", "string", "", ScopeSynced, CategoryDateTime),
	s("datetime.showLunar", "boolean", "false", ScopeSynced, CategoryDateTime),
	s("datetime.showHolidays", "boolean", "true", ScopeSynced, CategoryDateTime),
	s("datetime.workdays", "json", `[1,2,3,4,5]`, ScopeSynced, CategoryDateTime),
	s("datetime.workStart", "string", "09:00", ScopeSynced, CategoryDateTime),
	s("datetime.workEnd", "string", "18:00", ScopeSynced, CategoryDateTime),

	// 通知与提醒
	s("notifications.enabled", "boolean", "true", ScopeLocal, CategoryNotifications),
	s("notifications.sound", "boolean", "true", ScopeLocal, CategoryNotifications),
	s("notifications.soundName", "string", "default", ScopeLocal, CategoryNotifications),
	s("notifications.defaultLeadMinutes", "number", "0", ScopeSynced, CategoryNotifications),
	s("notifications.overdue", "boolean", "true", ScopeSynced, CategoryNotifications),
	s("notifications.dailyDigest", "boolean", "false", ScopeSynced, CategoryNotifications),
	s("notifications.dailyDigestTime", "string", "09:00", ScopeSynced, CategoryNotifications),
	s("notifications.habitReminder", "boolean", "true", ScopeSynced, CategoryNotifications),
	s("notifications.focusEnd", "boolean", "true", ScopeLocal, CategoryNotifications),
	s("notifications.dndEnabled", "boolean", "false", ScopeSynced, CategoryNotifications),
	s("notifications.dndStart", "string", "22:00", ScopeSynced, CategoryNotifications),
	s("notifications.dndEnd", "string", "08:00", ScopeSynced, CategoryNotifications),
	s("notifications.repeatIntervalMinutes", "number", "0", ScopeSynced, CategoryNotifications),
	s("notifications.snoozeMinutes", "number", "10", ScopeSynced, CategoryNotifications),
	s("notifications.hideContent", "boolean", "false", ScopeLocal, CategoryNotifications),

	// 专注
	s("focus.pomodoroMinutes", "number", "25", ScopeSynced, CategoryFocus),
	s("focus.shortBreakMinutes", "number", "5", ScopeSynced, CategoryFocus),
	s("focus.longBreakMinutes", "number", "15", ScopeSynced, CategoryFocus),
	s("focus.longBreakEvery", "number", "4", ScopeSynced, CategoryFocus),
	s("focus.autoNext", "boolean", "false", ScopeSynced, CategoryFocus),
	s("focus.sound", "boolean", "true", ScopeSynced, CategoryFocus),
	s("focus.floatingWindow", "boolean", "false", ScopeLocal, CategoryFocus),

	// 账号与同步
	s("sync.enabled", "boolean", "false", ScopeLocal, CategorySync),
	s("sync.serverURL", "string", "", ScopeLocal, CategorySync),
	s("sync.email", "string", "", ScopeLocal, CategorySync),
	s("sync.autoSync", "boolean", "true", ScopeLocal, CategorySync),
	s("sync.intervalSeconds", "number", "120", ScopeLocal, CategorySync),
	s("sync.deviceName", "string", "", ScopeLocal, CategorySync),

	// 数据
	s("data.backupDir", "string", "", ScopeLocal, CategoryData),
	s("data.autoBackup", "boolean", "true", ScopeLocal, CategoryData),
	s("data.backupIntervalHours", "number", "24", ScopeLocal, CategoryData),
	s("data.backupKeep", "number", "10", ScopeLocal, CategoryData),

	// 更新
	s("update.autoCheck", "boolean", "true", ScopeSynced, CategoryUpdate),
	s("update.autoDownload", "boolean", "false", ScopeLocal, CategoryUpdate),
}

// ByKey 建立键索引。
func ByKey() map[string]Item {
	m := make(map[string]Item, len(Items))
	for _, it := range Items {
		m[it.Key] = it
	}
	return m
}

// Defaults 返回键到默认值的映射。
func Defaults() map[string]string {
	m := make(map[string]string, len(Items))
	for _, it := range Items {
		m[it.Key] = it.Default
	}
	return m
}

// IsKnown 判断键是否合法。
func IsKnown(key string) bool {
	_, ok := ByKey()[key]
	return ok
}
