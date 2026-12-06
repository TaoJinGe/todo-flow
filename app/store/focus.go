package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// FocusStore 负责专注会话记录。
type FocusStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewFocusStore 创建专注仓储。
func NewFocusStore(d *db.DB, changes *ChangeStore) *FocusStore {
	return &FocusStore{db: d, changes: changes}
}

// Save 保存一次专注会话。mode 为 pomodoro/stopwatch/countdown。
func (s *FocusStore) Save(in model.FocusSession) (model.FocusSession, error) {
	switch in.Mode {
	case "pomodoro", "stopwatch", "countdown":
	default:
		return model.FocusSession{}, fmt.Errorf("专注模式无效")
	}
	if in.StartedAt == "" {
		in.StartedAt = db.Now()
	}
	if in.ActualSeconds < 0 {
		return model.FocusSession{}, fmt.Errorf("专注时长无效")
	}
	now := db.Now()
	in.ID = uuid.NewString()
	in.CreatedAt, in.UpdatedAt, in.Version = now, now, 1
	if in.EndedAt == "" {
		in.EndedAt = now
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO focus_sessions(id, task_id, mode, planned_seconds, actual_seconds,
			started_at, ended_at, completed, note, created_at, updated_at, version)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, in.ID, in.TaskID, in.Mode, in.PlannedSeconds,
			in.ActualSeconds, in.StartedAt, in.EndedAt, boolInt(in.Completed), in.Note,
			in.CreatedAt, in.UpdatedAt, in.Version); err != nil {
			return err
		}
		raw, err := marshalJSON(in)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "focus_session", in.ID, "upsert", raw)
	})
	return in, err
}

// List 返回日期范围内的专注会话（按开始时间倒序）。
func (s *FocusStore) List(from, to string) ([]model.FocusSession, error) {
	query := `SELECT id, task_id, mode, planned_seconds, actual_seconds, started_at, ended_at,
		completed, note, created_at, updated_at, deleted_at, version FROM focus_sessions
		WHERE deleted_at = ''`
	args := []any{}
	if from != "" {
		query += ` AND started_at >= ?`
		args = append(args, localStartUTC(from))
	}
	if to != "" {
		query += ` AND started_at < ?`
		args = append(args, localEndUTC(to))
	}
	query += ` ORDER BY started_at DESC LIMIT 2000`
	rows, err := s.db.SQL.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.FocusSession{}
	for rows.Next() {
		var f model.FocusSession
		var completed int
		if err := rows.Scan(&f.ID, &f.TaskID, &f.Mode, &f.PlannedSeconds, &f.ActualSeconds,
			&f.StartedAt, &f.EndedAt, &completed, &f.Note, &f.CreatedAt, &f.UpdatedAt,
			&f.DeletedAt, &f.Version); err != nil {
			return nil, err
		}
		f.Completed = completed == 1
		out = append(out, f)
	}
	return out, rows.Err()
}

// Delete 软删除专注记录并记录同步变更。
func (s *FocusStore) Delete(id string) error {
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		var f model.FocusSession
		var completed int
		if err := tx.QueryRow(`SELECT id, task_id, mode, planned_seconds, actual_seconds, started_at, ended_at,
			completed, note, created_at, updated_at, deleted_at, version FROM focus_sessions WHERE id = ?`, id).
			Scan(&f.ID, &f.TaskID, &f.Mode, &f.PlannedSeconds, &f.ActualSeconds, &f.StartedAt, &f.EndedAt,
				&completed, &f.Note, &f.CreatedAt, &f.UpdatedAt, &f.DeletedAt, &f.Version); err != nil {
			return err
		}
		f.Completed = completed == 1
		if _, err := tx.Exec(`UPDATE focus_sessions SET deleted_at=?, updated_at=?, version=version+1 WHERE id=?`, now, now, id); err != nil {
			return err
		}
		f.DeletedAt = now
		f.UpdatedAt = now
		f.Version++
		raw, err := marshalJSON(f)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "focus_session", id, "upsert", raw)
	})
}

func localStartUTC(date string) string {
	t, err := time.ParseInLocation(util.DateLayout, date, time.Local)
	if err != nil {
		return date
	}
	return t.UTC().Format(time.RFC3339)
}

func localEndUTC(date string) string {
	t, err := time.ParseInLocation(util.DateLayout, date, time.Local)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, 1).UTC().Format(time.RFC3339)
}
