package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
)

// Delete 软删除任务及其所有子孙任务（进入回收站）。
func (s *TaskStore) Delete(id string) error {
	return s.DeleteMany([]string{id})
}

// DeleteMany 软删除一批任务及其子孙任务，并在同一事务内写入 outbox。
func (s *TaskStore) DeleteMany(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Tx(func(tx *sql.Tx) error {
		all, err := taskTreeIDs(tx, ids)
		if err != nil {
			return err
		}
		now := db.Now()
		for _, tid := range all {
			res, err := tx.Exec(`UPDATE tasks SET deleted_at=?, updated_at=?, version=version+1
				WHERE id=? AND deleted_at=''`, now, now, tid)
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				continue
			}
			t, err := getTaskAnyTx(tx, tid)
			if err != nil {
				return err
			}
			if err := s.recordTaskChange(tx, t); err != nil {
				return err
			}
		}
		return nil
	})
}

// Restore 从回收站恢复任务及其子孙任务。
func (s *TaskStore) Restore(id string) error {
	return s.RestoreMany([]string{id})
}

// RestoreMany 批量恢复任务及其子孙任务。
func (s *TaskStore) RestoreMany(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Tx(func(tx *sql.Tx) error {
		all, err := taskTreeIDs(tx, ids)
		if err != nil {
			return err
		}
		now := db.Now()
		for _, tid := range all {
			res, err := tx.Exec(`UPDATE tasks SET deleted_at='', updated_at=?, version=version+1 WHERE id=? AND deleted_at <> ''`, now, tid)
			if err != nil {
				return err
			}
			if affected, _ := res.RowsAffected(); affected == 0 {
				continue
			}
			t, err := getTaskAnyTx(tx, tid)
			if err != nil {
				return err
			}
			if err := s.recordTaskChange(tx, t); err != nil {
				return err
			}
		}
		return nil
	})
}

// EmptyTrash 永久删除回收站中的所有任务及其关联数据，返回删除数量。
func (s *TaskStore) EmptyTrash() (int, error) {
	return s.purgeWhere(`deleted_at <> ''`)
}

// PurgeTrashOlderThan 按保留天数清理回收站。
func (s *TaskStore) PurgeTrashOlderThan(days int) (int, error) {
	if days <= 0 {
		return 0, nil
	}
	cutoff := time.Now().AddDate(0, 0, -days).UTC().Format(time.RFC3339Nano)
	return s.purgeWhere(`deleted_at <> '' AND deleted_at < '` + cutoff + `'`)
}

func (s *TaskStore) purgeWhere(condition string) (int, error) {
	deleted := 0
	err := s.db.Tx(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT id FROM tasks WHERE ` + condition)
		if err != nil {
			return err
		}
		ids := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		ids, err = taskTreeIDs(tx, ids)
		if err != nil {
			return err
		}
		for _, id := range ids {
			t, err := getTaskAnyTx(tx, id)
			if err != nil {
				return err
			}
			t.DeletedAt = db.Now()
			t.UpdatedAt = t.DeletedAt
			t.Version++
			raw, err := hardDeletePayload(t)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "task", id, "delete", raw); err != nil {
				return err
			}
		}
		for _, id := range ids {
			if _, err := tx.Exec(`DELETE FROM task_tags WHERE task_id = ?`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM reminders WHERE task_id = ?`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM attachments WHERE task_id = ?`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM tasks WHERE id = ?`, id); err != nil {
				return err
			}
			deleted++
		}
		return nil
	})
	return deleted, err
}

// getTaskAnyTx 读取任务（包含已删除），用于回收站操作。
func getTaskAnyTx(tx *sql.Tx, id string) (model.Task, error) {
	t, err := scanTask(tx.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id))
	if err != nil {
		return model.Task{}, err
	}
	tags, err := taskTagIDs(tx, id)
	if err != nil {
		return model.Task{}, err
	}
	t.TagIDs = tags
	return t, nil
}

// TrashList 返回回收站任务（按删除时间倒序）。
func (s *TaskStore) TrashList() ([]model.Task, error) {
	return s.List(model.TaskQuery{Trash: true, Limit: 1000})
}

// PurgeTask 永久删除单个任务及其关联数据（不可恢复），并写入 hard 墓碑。
func (s *TaskStore) PurgeTask(id string) error {
	return s.db.Tx(func(tx *sql.Tx) error {
		ids, err := taskTreeIDs(tx, []string{id})
		if err != nil {
			return err
		}
		for _, taskID := range ids {
			t, err := getTaskAnyTx(tx, taskID)
			if err != nil {
				return err
			}
			t.DeletedAt = db.Now()
			t.UpdatedAt = t.DeletedAt
			t.Version++
			raw, err := hardDeletePayload(t)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "task", taskID, "delete", raw); err != nil {
				return err
			}
		}
		for _, taskID := range ids {
			if _, err := tx.Exec(`DELETE FROM task_tags WHERE task_id = ?`, taskID); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM reminders WHERE task_id = ?`, taskID); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM attachments WHERE task_id = ?`, taskID); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM tasks WHERE id = ?`, taskID); err != nil {
				return err
			}
		}
		return nil
	})
}

// hardDeletePayload 生成带 hard 标记的删除负载，供其他设备执行硬删除。
func hardDeletePayload(t model.Task) (string, error) {
	raw, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	payload["hard"] = true
	merged, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(merged), nil
}
