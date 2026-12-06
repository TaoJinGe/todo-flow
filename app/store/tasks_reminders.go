package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// ListReminders 返回任务的全部提醒。
func (s *TaskStore) ListReminders(taskID string) ([]model.Reminder, error) {
	rows, err := s.db.SQL.Query(`SELECT id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, deleted_at, version
		FROM reminders WHERE task_id = ? AND deleted_at = '' ORDER BY remind_at`, taskID)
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

func scanReminder(sc interface{ Scan(dest ...any) error }) (model.Reminder, error) {
	var r model.Reminder
	var sent int
	err := sc.Scan(&r.ID, &r.TaskID, &r.RemindAt, &r.OffsetMinutes, &sent, &r.CreatedAt, &r.UpdatedAt, &r.DeletedAt, &r.Version)
	r.Sent = sent == 1
	return r, err
}

// AddReminder 为任务添加提醒。offsetMinutes >= 0 表示相对到期时间。
func (s *TaskStore) AddReminder(taskID string, offsetMinutes int, absolute string) (model.Reminder, error) {
	t, err := s.GetTask(taskID)
	if err != nil {
		return model.Reminder{}, err
	}
	now := db.Now()
	r := model.Reminder{
		ID:            uuid.NewString(),
		TaskID:        taskID,
		OffsetMinutes: offsetMinutes,
		CreatedAt:     now,
		UpdatedAt:     now,
		Version:       1,
	}
	if absolute != "" {
		r.OffsetMinutes = -1
		r.RemindAt = absolute
	} else if offsetMinutes >= 0 {
		r.RemindAt = util.RemindAtFrom(t.DueDate, t.DueTime, offsetMinutes)
		if r.RemindAt == "" {
			return model.Reminder{}, fmt.Errorf("请先设置任务截止时间")
		}
	}
	if _, err := time.Parse(time.RFC3339, r.RemindAt); err != nil {
		return model.Reminder{}, fmt.Errorf("提醒时间格式无效")
	}
	err = s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO reminders(id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, version)
			VALUES(?, ?, ?, ?, 0, ?, ?, ?)`, r.ID, r.TaskID, r.RemindAt, r.OffsetMinutes, r.CreatedAt, r.UpdatedAt, r.Version); err != nil {
			return err
		}
		raw, err := marshalJSON(r)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "reminder", r.ID, "upsert", raw)
	})
	return r, err
}

// DeleteReminder 删除提醒。
func (s *TaskStore) DeleteReminder(id string) error {
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE reminders SET deleted_at=?, updated_at=?, version=version+1 WHERE id=?`, now, now, id); err != nil {
			return err
		}
		r, err := scanReminder(tx.QueryRow(`SELECT id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, deleted_at, version
			FROM reminders WHERE id = ?`, id))
		if err != nil {
			return err
		}
		raw, err := marshalJSON(r)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "reminder", id, "upsert", raw)
	})
}

// ListAttachments 返回任务附件。
func (s *TaskStore) ListAttachments(taskID string) ([]model.Attachment, error) {
	rows, err := s.db.SQL.Query(`SELECT id, task_id, name, path, size, mime, created_at, updated_at, deleted_at, version
		FROM attachments WHERE task_id = ? AND deleted_at = '' ORDER BY created_at`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Attachment{}
	for rows.Next() {
		var a model.Attachment
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Name, &a.Path, &a.Size, &a.Mime, &a.CreatedAt, &a.UpdatedAt, &a.DeletedAt, &a.Version); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddAttachment 记录附件元数据。
func (s *TaskStore) AddAttachment(taskID, name, path, mime string, size int64) (model.Attachment, error) {
	now := db.Now()
	a := model.Attachment{
		ID: uuid.NewString(), TaskID: taskID, Name: name, Path: path,
		Size: size, Mime: mime, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO attachments(id, task_id, name, path, size, mime, created_at, updated_at, version)
			VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`, a.ID, a.TaskID, a.Name, a.Path, a.Size, a.Mime, a.CreatedAt, a.UpdatedAt, a.Version); err != nil {
			return err
		}
		raw, err := marshalJSON(a)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "attachment", a.ID, "upsert", raw)
	})
	return a, err
}

// DeleteAttachment 软删除附件记录，并记录同步变更。
func (s *TaskStore) DeleteAttachment(id string) error {
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		var a model.Attachment
		if err := tx.QueryRow(`SELECT id, task_id, name, path, size, mime, created_at, updated_at, deleted_at, version
			FROM attachments WHERE id = ?`, id).Scan(&a.ID, &a.TaskID, &a.Name, &a.Path, &a.Size, &a.Mime,
			&a.CreatedAt, &a.UpdatedAt, &a.DeletedAt, &a.Version); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE attachments SET deleted_at=?, updated_at=?, version=version+1 WHERE id=?`, now, now, id); err != nil {
			return err
		}
		a.DeletedAt = now
		a.UpdatedAt = now
		a.Version++
		raw, err := marshalJSON(a)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "attachment", id, "upsert", raw)
	})
}

// GetAttachment 读取单个附件。
func (s *TaskStore) GetAttachment(id string) (model.Attachment, error) {
	var a model.Attachment
	err := s.db.SQL.QueryRow(`SELECT id, task_id, name, path, size, mime, created_at, updated_at, deleted_at, version
		FROM attachments WHERE id = ? AND deleted_at = ''`, id).
		Scan(&a.ID, &a.TaskID, &a.Name, &a.Path, &a.Size, &a.Mime, &a.CreatedAt, &a.UpdatedAt, &a.DeletedAt, &a.Version)
	return a, err
}

// SyncedTagsForSync 返回所有标签（同步使用）。
func (s *TaskStore) SyncedTagsForSync() ([]string, error) {
	rows, err := s.db.SQL.Query(`SELECT id FROM tags WHERE deleted_at = ''`)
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

// KeywordSearch 在标题与备注中搜索，返回最多 200 条。
func (s *TaskStore) KeywordSearch(keyword string) ([]model.Task, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []model.Task{}, nil
	}
	return s.List(model.TaskQuery{Keyword: keyword, View: "all", IncludeCompleted: true, Limit: 200})
}
