package backup

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/settings"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// Importer 负责导入数据。apply=false 时只做预览统计。
type Importer struct {
	db       *db.DB
	changes  *store.ChangeStore
	settings *store.SettingsStore
}

// NewImporter 创建导入器。
func NewImporter(d *db.DB, changes *store.ChangeStore, st *store.SettingsStore) *Importer {
	return &Importer{db: d, changes: changes, settings: st}
}

// ParseJSON 读取并校验导出文件。
func ParseJSON(path string) (ExportData, error) {
	var data ExportData
	raw, err := os.ReadFile(path)
	if err != nil {
		return data, fmt.Errorf("无法读取文件: %w", err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return data, fmt.Errorf("JSON 格式无效: %w", err)
	}
	if data.Version > ExportVersion {
		return data, fmt.Errorf("导出文件版本 %d 高于当前支持的 %d", data.Version, ExportVersion)
	}
	return data, nil
}

// FromJSON 导入全量 JSON。
func (im *Importer) FromJSON(path string, apply bool) (ImportResult, error) {
	data, err := ParseJSON(path)
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{Source: "json", Preview: 0}
	result.Lists = len(data.Lists)
	result.Tags = len(data.Tags)
	result.Tasks = len(data.Tasks)
	result.Habits = len(data.Habits)
	result.Logs = len(data.HabitLogs)
	if !apply {
		return result, nil
	}
	imported := ImportResult{Source: "json"}
	err = im.db.Tx(func(tx *sql.Tx) error {
		for _, l := range data.Lists {
			ok, err := insertList(tx, l)
			if err != nil {
				return err
			}
			if ok {
				imported.Lists++
				if err := recordEntity(tx, im.changes, "list", l.ID, l); err != nil {
					return err
				}
			} else {
				imported.Skipped++
			}
		}
		for _, t := range data.Tags {
			ok, err := insertTag(tx, t)
			if err != nil {
				return err
			}
			if ok {
				imported.Tags++
				if err := recordEntity(tx, im.changes, "tag", t.ID, t); err != nil {
					return err
				}
			} else {
				imported.Skipped++
			}
		}
		for _, t := range data.Tasks {
			ok, err := insertTaskRow(tx, t)
			if err != nil {
				return fmt.Errorf("任务「%s」导入失败: %w", t.Title, err)
			}
			if !ok {
				imported.Skipped++
				continue
			}
			imported.Tasks++
			if err := recordEntity(tx, im.changes, "task", t.ID, t); err != nil {
				return err
			}
			for _, tagID := range t.TagIDs {
				_, _ = tx.Exec(`INSERT OR IGNORE INTO task_tags(task_id, tag_id) VALUES(?, ?)`, t.ID, tagID)
			}
		}
		for _, r := range data.Reminders {
			if !entityExists(tx, "tasks", r.TaskID) {
				imported.Skipped++
				continue
			}
			res, err := tx.Exec(`INSERT OR IGNORE INTO reminders(id, task_id, remind_at, offset_minutes, sent,
				created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?)`,
				r.ID, r.TaskID, r.RemindAt, r.OffsetMinutes, boolToInt(r.Sent), r.CreatedAt, r.UpdatedAt, "", maxInt64(r.Version))
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				imported.Skipped++
				continue
			}
			if err := recordEntity(tx, im.changes, "reminder", r.ID, r); err != nil {
				return err
			}
		}
		for _, a := range data.Attachments {
			if !entityExists(tx, "tasks", a.TaskID) {
				imported.Skipped++
				continue
			}
			res, err := tx.Exec(`INSERT OR IGNORE INTO attachments(id, task_id, name, path, size, mime,
				created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?,?)`,
				a.ID, a.TaskID, a.Name, a.Path, a.Size, a.Mime, a.CreatedAt, a.UpdatedAt, "", maxInt64(a.Version))
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				imported.Skipped++
				continue
			}
			if err := recordEntity(tx, im.changes, "attachment", a.ID, a); err != nil {
				return err
			}
		}
		for _, h := range data.Habits {
			res, err := tx.Exec(`INSERT OR IGNORE INTO habits(id, name, icon, color, frequency, goal,
				reminder_time, archived, sort_order, created_at, updated_at, deleted_at, version)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, h.ID, h.Name, h.Icon, h.Color, h.Frequency, h.Goal,
				h.ReminderTime, boolToInt(h.Archived), h.SortOrder, h.CreatedAt, h.UpdatedAt, "", maxInt64(h.Version))
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				imported.Skipped++
				continue
			}
			if err := recordEntity(tx, im.changes, "habit", h.ID, h); err != nil {
				return err
			}
			imported.Habits++
		}
		for _, l := range data.HabitLogs {
			if !entityExists(tx, "habits", l.HabitID) {
				imported.Skipped++
				continue
			}
			res, err := tx.Exec(`INSERT OR IGNORE INTO habit_logs(id, habit_id, date, count, note,
				created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?)`,
				l.ID, l.HabitID, l.Date, l.Count, l.Note, l.CreatedAt, l.UpdatedAt, "", maxInt64(l.Version))
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				imported.Skipped++
				continue
			}
			if err := recordEntity(tx, im.changes, "habit_log", l.ID, l); err != nil {
				return err
			}
			imported.Logs++
		}
		for _, f := range data.Focus {
			res, err := tx.Exec(`INSERT OR IGNORE INTO focus_sessions(id, task_id, mode, planned_seconds,
				actual_seconds, started_at, ended_at, completed, note, created_at, updated_at, deleted_at, version)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, f.ID, f.TaskID, f.Mode, f.PlannedSeconds, f.ActualSeconds,
				f.StartedAt, f.EndedAt, boolToInt(f.Completed), f.Note, f.CreatedAt, f.UpdatedAt, "", maxInt64(f.Version))
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				imported.Skipped++
				continue
			}
			if err := recordEntity(tx, im.changes, "focus_session", f.ID, f); err != nil {
				return err
			}
		}
		return im.importSettings(tx, data.Settings)
	})
	if err != nil {
		return imported, err
	}
	return imported, nil
}

func (im *Importer) importSettings(tx *sql.Tx, values map[string]string) error {
	items := settings.ByKey()
	for key, value := range values {
		item, ok := items[key]
		if !ok || item.Scope != settings.ScopeSynced {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			key, value, db.Now()); err != nil {
			return err
		}
		raw, err := json.Marshal(map[string]string{"key": key, "value": value, "updatedAt": db.Now()})
		if err != nil {
			return err
		}
		if err := im.changes.Add(tx, "setting", key, "upsert", string(raw)); err != nil {
			return err
		}
	}
	return nil
}

func entityExists(tx *sql.Tx, table, id string) bool {
	if id == "" {
		return false
	}
	var one int
	return tx.QueryRow(`SELECT 1 FROM `+table+` WHERE id = ?`, id).Scan(&one) == nil
}

func recordEntity(tx *sql.Tx, changes *store.ChangeStore, entity, id string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return changes.Add(tx, entity, id, "upsert", string(raw))
}

func insertList(tx *sql.Tx, l model.List) (bool, error) {
	res, err := tx.Exec(`INSERT OR IGNORE INTO lists(id, name, color, icon, kind, folder_id, sort_order,
		view_mode, sort_by, group_by, archived, rule_json, created_at, updated_at, deleted_at, version)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, l.ID, l.Name, l.Color, l.Icon, l.Kind, l.FolderID,
		l.SortOrder, l.ViewMode, l.SortBy, l.GroupBy, boolToInt(l.Archived), l.RuleJSON, l.CreatedAt,
		l.UpdatedAt, "", maxInt64(l.Version))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func insertTag(tx *sql.Tx, t model.Tag) (bool, error) {
	res, err := tx.Exec(`INSERT OR IGNORE INTO tags(id, name, color, created_at, updated_at, deleted_at, version)
		VALUES(?,?,?,?,?,?,?)`, t.ID, t.Name, t.Color, t.CreatedAt, t.UpdatedAt, "", maxInt64(t.Version))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func insertTaskRow(tx *sql.Tx, t model.Task) (bool, error) {
	res, err := tx.Exec(`INSERT OR IGNORE INTO tasks(id, list_id, parent_id, title, notes, status, priority,
		due_date, due_time, all_day, start_date, start_time, repeat_rule, repeat_until, completed_at,
		sort_order, pinned, quadrant_override, created_at, updated_at, deleted_at, version, section_id)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.ID, orDefault(t.ListID, "inbox"), t.ParentID,
		t.Title, t.Notes, orDefault(t.Status, "todo"), t.Priority, t.DueDate, t.DueTime, boolToInt(t.AllDay),
		t.StartDate, t.StartTime, t.RepeatRule, t.RepeatUntil, t.CompletedAt, t.SortOrder,
		boolToInt(t.Pinned), t.QuadrantOverride, t.CreatedAt, t.UpdatedAt, "", maxInt64(t.Version), t.SectionID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func maxInt64(v int64) int64 {
	if v <= 0 {
		return 1
	}
	return v
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
