package store

import (
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
)

// DumpStore 负责全量导出与恢复所需的原始读取，不属于日常业务查询。
type DumpStore struct {
	db *db.DB
}

// NewDumpStore 创建导出仓储。
func NewDumpStore(d *db.DB) *DumpStore {
	return &DumpStore{db: d}
}

// Tasks 返回包含已完成任务的数据（默认排除回收站）。
func (s *DumpStore) Tasks(includeTrash bool) ([]model.Task, error) {
	where := `deleted_at = ''`
	if includeTrash {
		where = `1 = 1`
	}
	rows, err := s.db.SQL.Query(`SELECT ` + taskColumns + ` FROM tasks WHERE ` + where + ` ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		tags, err := s.taskTags(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].TagIDs = tags
	}
	return out, nil
}

func (s *DumpStore) taskTags(taskID string) ([]string, error) {
	rows, err := s.db.SQL.Query(`SELECT tag_id FROM task_tags WHERE task_id = ?`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Lists 返回全部清单与文件夹。
func (s *DumpStore) Lists() ([]model.List, error) {
	rows, err := s.db.SQL.Query(`SELECT ` + listColumns + ` FROM lists WHERE deleted_at = '' ORDER BY sort_order`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.List{}
	for rows.Next() {
		l, err := scanList(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Tags 返回全部标签。
func (s *DumpStore) Tags() ([]model.Tag, error) {
	rows, err := s.db.SQL.Query(`SELECT id, name, color, created_at, updated_at, deleted_at, version
		FROM tags WHERE deleted_at = '' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Tag{}
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt, &t.Version); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Reminders 返回全部提醒。
func (s *DumpStore) Reminders() ([]model.Reminder, error) {
	rows, err := s.db.SQL.Query(`SELECT id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, deleted_at, version
		FROM reminders WHERE deleted_at = '' ORDER BY remind_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Reminder{}
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Attachments 返回全部附件元数据。
func (s *DumpStore) Attachments() ([]model.Attachment, error) {
	rows, err := s.db.SQL.Query(`SELECT id, task_id, name, path, size, mime, created_at, updated_at, deleted_at, version
		FROM attachments WHERE deleted_at = ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Attachment{}
	for rows.Next() {
		var a model.Attachment
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Name, &a.Path, &a.Size, &a.Mime, &a.CreatedAt,
			&a.UpdatedAt, &a.DeletedAt, &a.Version); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Habits 返回全部习惯。
func (s *DumpStore) Habits() ([]model.Habit, error) {
	rows, err := s.db.SQL.Query(`SELECT id, name, icon, color, frequency, goal, reminder_time,
		archived, sort_order, created_at, updated_at, deleted_at, version
		FROM habits WHERE deleted_at = ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Habit{}
	for rows.Next() {
		var h model.Habit
		var archived int
		if err := rows.Scan(&h.ID, &h.Name, &h.Icon, &h.Color, &h.Frequency, &h.Goal, &h.ReminderTime,
			&archived, &h.SortOrder, &h.CreatedAt, &h.UpdatedAt, &h.DeletedAt, &h.Version); err != nil {
			return nil, err
		}
		h.Archived = archived == 1
		out = append(out, h)
	}
	return out, rows.Err()
}

// HabitLogs 返回全部打卡记录。
func (s *DumpStore) HabitLogs() ([]model.HabitLog, error) {
	rows, err := s.db.SQL.Query(`SELECT id, habit_id, date, count, note, created_at, updated_at, deleted_at, version
		FROM habit_logs WHERE deleted_at = '' ORDER BY date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.HabitLog{}
	for rows.Next() {
		var l model.HabitLog
		if err := rows.Scan(&l.ID, &l.HabitID, &l.Date, &l.Count, &l.Note, &l.CreatedAt, &l.UpdatedAt,
			&l.DeletedAt, &l.Version); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// FocusSessions 返回全部专注记录。
func (s *DumpStore) FocusSessions() ([]model.FocusSession, error) {
	rows, err := s.db.SQL.Query(`SELECT id, task_id, mode, planned_seconds, actual_seconds, started_at, ended_at,
		completed, note, created_at, updated_at, deleted_at, version FROM focus_sessions WHERE deleted_at = ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.FocusSession{}
	for rows.Next() {
		var f model.FocusSession
		var completed int
		if err := rows.Scan(&f.ID, &f.TaskID, &f.Mode, &f.PlannedSeconds, &f.ActualSeconds, &f.StartedAt,
			&f.EndedAt, &completed, &f.Note, &f.CreatedAt, &f.UpdatedAt, &f.DeletedAt, &f.Version); err != nil {
			return nil, err
		}
		f.Completed = completed == 1
		out = append(out, f)
	}
	return out, rows.Err()
}

// Sections 返回全部未删除的分组（看板列），供 CSV/JSON 导出使用。
func (s *DumpStore) Sections() ([]model.TaskSection, error) {
	rows, err := s.db.SQL.Query(`SELECT id, list_id, name, sort_order, created_at, updated_at, deleted_at, version
		FROM task_sections WHERE deleted_at = '' ORDER BY list_id, sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TaskSection{}
	for rows.Next() {
		var item model.TaskSection
		if err := rows.Scan(&item.ID, &item.ListID, &item.Name, &item.SortOrder,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt, &item.Version); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
