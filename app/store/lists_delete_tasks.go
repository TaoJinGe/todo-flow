package store

import (
	"database/sql"
	"fmt"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
)

// DeleteWithTasks 删除清单并把清单内的任务一起删除（进回收站，可恢复）。
// 与 Delete 的区别：Delete 把任务挪到收集箱，这里连任务一起删。
// 返回被删除的任务数量。
func (s *ListStore) DeleteWithTasks(id string) (int, error) {
	if id == model.ListInbox {
		return 0, fmt.Errorf("收集箱不能删除")
	}
	now := db.Now()
	deleted := []string{}
	err := s.db.Tx(func(tx *sql.Tx) error {
		cur, err := scanList(tx.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ?`, id))
		if err != nil {
			return err
		}
		rows, err := tx.Query(`SELECT id FROM tasks WHERE list_id = ? AND deleted_at = ''`, id)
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
		if _, err := tx.Exec(`UPDATE task_sections SET deleted_at = ?, updated_at = ?, version = version + 1
			WHERE list_id = ? AND deleted_at = ''`, now, now, id); err != nil {
			return err
		}
		cur.DeletedAt = now
		cur.UpdatedAt = now
		cur.Version++
		if _, err := tx.Exec(`UPDATE lists SET deleted_at=?, updated_at=?, version=? WHERE id=?`,
			cur.DeletedAt, cur.UpdatedAt, cur.Version, id); err != nil {
			return err
		}
		return s.record(tx, cur)
	})
	return len(deleted), err
}
