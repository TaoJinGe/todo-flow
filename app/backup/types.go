// Package backup 实现导出、导入、备份与恢复。
package backup

import (
	"github.com/TaoJinGe/todo-flow/app/model"
)

// ExportVersion 是导出文件结构版本，导入时据此兼容。
const ExportVersion = 1

// ExportData 是全量导出结构。
type ExportData struct {
	Version     int                  `json:"version"`
	App         string               `json:"app"`
	ExportedAt  string               `json:"exportedAt"`
	Lists       []model.List         `json:"lists"`
	Tags        []model.Tag          `json:"tags"`
	Tasks       []model.Task         `json:"tasks"`
	Sections    []model.TaskSection  `json:"sections"`
	Reminders   []model.Reminder     `json:"reminders"`
	Attachments []model.Attachment   `json:"attachments"`
	Habits      []model.Habit        `json:"habits"`
	HabitLogs   []model.HabitLog     `json:"habitLogs"`
	Focus       []model.FocusSession `json:"focusSessions"`
	Settings    map[string]string    `json:"settings"`
}

// BackupFile 描述一个备份文件。
type BackupFile struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"createdAt"`
}

// ImportResult 是导入统计。
type ImportResult struct {
	Lists      int      `json:"lists"`
	Sections   int      `json:"sections"`
	Tags       int      `json:"tags"`
	Tasks      int      `json:"tasks"`
	Habits     int      `json:"habits"`
	Logs       int      `json:"logs"`
	Skipped    int      `json:"skipped"`
	Errors     []string `json:"errors"`
	Source     string   `json:"source"`
	Preview    int      `json:"preview"` // 预览阶段仅统计，不写库
	RolledBack bool     `json:"rolledBack"`
}
