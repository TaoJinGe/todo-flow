package store

import (
	"database/sql"

	"github.com/TaoJinGe/todo-flow/app/db"
)

// ClearTasks 清空清单元内的全部任务（进回收站），清单本身保留。
// 收集箱不能删除，但可以清空，返回被删除的任务数。
func (s *ListStore) ClearTasks(listID string) (int, error) {
	now := db.Now()
	deleted := []string{}
	err := s.db.Tx(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT id FROM tasks WHERE list_id = ? AND deleted_at = ''`, listID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var tid string
			if err := rows.Scan(&tid); err != nil {
				rows.Close()
				return err
			}
			deleted = append(deleted, tid)
		}
		rows.Close()
		for _, tid := range deleted {
			if _, err := tx.Exec(`UPDATE tasks SET deleted_at = ?, updated_at = ?, version = version + 1
				WHERE id = ?`, now, now, tid); err != nil {
				return err
			}
			task, err := getTaskAnyTx(tx, tid)
			if err != nil {
				return err
			}
			raw, err := marshalJSON(task)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "task", tid, "upsert", raw); err != nil {
				return err
			}
		}
		return nil
	})
	return len(deleted), err
}
