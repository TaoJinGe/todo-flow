package store

import (
	"database/sql"
	"errors"

	"github.com/TaoJinGe/todo-flow/app/db"
)

// ICSImported 判断某个日历 UID 是否已导入过。
func (s *TaskStore) ICSImported(uid string) (bool, error) {
	if uid == "" {
		return false, nil
	}
	var count int
	err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM ics_imports WHERE uid = ?`, uid).Scan(&count)
	return count > 0, err
}

// RecordICSImport 记录已导入的日历 UID 与生成的任务 ID。
func (s *TaskStore) RecordICSImport(uid, taskID string) error {
	if uid == "" {
		return nil
	}
	_, err := s.db.SQL.Exec(`INSERT INTO ics_imports(uid, task_id, imported_at) VALUES(?, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET task_id=excluded.task_id, imported_at=excluded.imported_at`,
		uid, taskID, db.Now())
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}
