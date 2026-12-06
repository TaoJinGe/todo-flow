package model

// Habit 习惯。
type Habit struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Icon         string  `json:"icon"`
	Color        string  `json:"color"`
	Frequency    string  `json:"frequency"` // JSON: {"type":"daily"|"weekly"|"interval","days":[1..7],"interval":2}
	Goal         int     `json:"goal"`
	ReminderTime string  `json:"reminderTime"`
	Archived     bool    `json:"archived"`
	SortOrder    float64 `json:"sortOrder"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
	DeletedAt    string  `json:"deletedAt"`
	Version      int64   `json:"version"`

	TodayCount     int     `json:"todayCount"`
	Streak         int     `json:"streak"`
	TotalDone      int     `json:"totalDone"`
	CompletionRate float64 `json:"completionRate"`
}

// HabitLog 习惯打卡记录，Date 为 YYYY-MM-DD。
type HabitLog struct {
	ID        string `json:"id"`
	HabitID   string `json:"habitId"`
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	DeletedAt string `json:"deletedAt"`
	Version   int64  `json:"version"`
}

// FocusSession 专注会话。
type FocusSession struct {
	ID             string `json:"id"`
	TaskID         string `json:"taskId"`
	Mode           string `json:"mode"` // pomodoro | stopwatch | countdown
	PlannedSeconds int    `json:"plannedSeconds"`
	ActualSeconds  int    `json:"actualSeconds"`
	StartedAt      string `json:"startedAt"`
	EndedAt        string `json:"endedAt"`
	Completed      bool   `json:"completed"`
	Note           string `json:"note"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
	DeletedAt      string `json:"deletedAt"`
	Version        int64  `json:"version"`
}

// SettingItem 描述一个设置的元信息。
type SettingItem struct {
	Key      string `json:"key"`
	Type     string `json:"type"` // string | number | boolean | json
	Default  string `json:"default"`
	Scope    string `json:"scope"` // local | synced
	Category string `json:"category"`
	Restart  bool   `json:"restart"`
}

// Change 是本地写操作日志，供同步推送使用。
type Change struct {
	ID        int64  `json:"id"`
	Entity    string `json:"entity"`
	EntityID  string `json:"entityId"`
	Op        string `json:"op"`
	Payload   string `json:"payload"`
	CreatedAt string `json:"createdAt"`
	Synced    bool   `json:"synced"`
}

// StatsOverview 统计概览。
type StatsOverview struct {
	CompletedToday     int     `json:"completedToday"`
	CompletedThisWeek  int     `json:"completedThisWeek"`
	CompletedThisMonth int     `json:"completedThisMonth"`
	CreatedToday       int     `json:"createdToday"`
	Overdue            int     `json:"overdue"`
	Active             int     `json:"active"`
	CompletionRate     float64 `json:"completionRate"`
	FocusMinutesToday  int     `json:"focusMinutesToday"`
	FocusMinutesWeek   int     `json:"focusMinutesWeek"`
	HabitRate          float64 `json:"habitRate"`
	StreakDays         int     `json:"streakDays"`
}

// TrendPoint 用于趋势图。
type TrendPoint struct {
	Date   string `json:"date"`
	Done   int    `json:"done"`
	Focus  int    `json:"focus"`
	Habits int    `json:"habits"`
}

// SyncStatus 同步状态。
type SyncStatus struct {
	Enabled        bool   `json:"enabled"`
	LoggedIn       bool   `json:"loggedIn"`
	ServerURL      string `json:"serverUrl"`
	Account        string `json:"account"`
	DeviceName     string `json:"deviceName"`
	LastSyncAt     string `json:"lastSyncAt"`
	PendingChanges int    `json:"pendingChanges"`
	State          string `json:"state"` // idle | syncing | error | offline
	LastError      string `json:"lastError"`
}
