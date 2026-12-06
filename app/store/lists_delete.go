package store

import (
	"database/sql"
	"fmt"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
)

// Delete 删除清单：任务移动到收集箱，清单软删除；文件夹删除后其子项回到根级。
func (s *ListStore) Delete(id string) error {
	if id == model.ListInbox {
		return fmt.Errorf("收集箱不能删除")
	}
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		cur, err := scanList(tx.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ?`, id))
		if err != nil {
			return err
		}
		movedTasks := []string{}
		movedLists := []string{}
		if cur.Kind != "folder" {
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
				movedTasks = append(movedTasks, tid)
			}
			rows.Close()
			if _, err := tx.Exec(`UPDATE tasks SET list_id = ?, updated_at = ?, version = version + 1
				WHERE list_id = ? AND deleted_at = ''`, model.ListInbox, now, id); err != nil {
				return err
			}
		} else {
			rows, err := tx.Query(`SELECT id FROM lists WHERE folder_id = ? AND deleted_at = ''`, id)
			if err != nil {
				return err
			}
			for rows.Next() {
				var lid string
				if err := rows.Scan(&lid); err != nil {
					rows.Close()
					return err
				}
				movedLists = append(movedLists, lid)
			}
			rows.Close()
			if _, err := tx.Exec(`UPDATE lists SET folder_id = '', updated_at = ?, version = version + 1
				WHERE folder_id = ? AND deleted_at = ''`, now, id); err != nil {
				return err
			}
		}
		cur.DeletedAt = now
		cur.UpdatedAt = now
		cur.Version++
		if _, err := tx.Exec(`UPDATE lists SET deleted_at=?, updated_at=?, version=? WHERE id=?`, cur.DeletedAt, cur.UpdatedAt, cur.Version, id); err != nil {
			return err
		}
		for _, tid := range movedTasks {
			t, err := getTaskAnyTx(tx, tid)
			if err != nil {
				return err
			}
			raw, err := marshalJSON(t)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "task", tid, "upsert", raw); err != nil {
				return err
			}
		}
		for _, lid := range movedLists {
			l, err := scanList(tx.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ?`, lid))
			if err != nil {
				return err
			}
			if err := s.record(tx, l); err != nil {
				return err
			}
		}
		return s.record(tx, cur)
	})
}
