package store

import (
	"database/sql"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// Reorder 按给定顺序重排任务，order 为任务 ID 数组。
func (s *TaskStore) Reorder(listID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		now := db.Now()
		for i, id := range ids {
			var t model.Task
			row := tx.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ? AND deleted_at = ''`, id)
			t, err := scanTask(row)
			if err != nil {
				if err == sql.ErrNoRows {
					continue
				}
				return err
			}
			tags, err := taskTagIDs(tx, t.ID)
			if err != nil {
				return err
			}
			t.TagIDs = tags
			t.SortOrder = float64(i+1) * 1000
			t.UpdatedAt = now
			t.Version++
			if _, err := tx.Exec(`UPDATE tasks SET sort_order=?, updated_at=?, version=? WHERE id=?`,
				t.SortOrder, t.UpdatedAt, t.Version, t.ID); err != nil {
				return err
			}
			if err := s.recordTaskChange(tx, t); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// MoveToList 把任务（含子孙任务）移动到目标清单。
func (s *TaskStore) MoveToList(id, listID string) error {
	return s.db.Tx(func(tx *sql.Tx) error {
		target, err := s.ensureList(tx, listID)
		if err != nil {
			return err
		}
		ids, err := descendantIDs(tx, id)
		if err != nil {
			return err
		}
		now := db.Now()
		for _, tid := range ids {
			if _, err := tx.Exec(`UPDATE tasks SET list_id=?, updated_at=?, version=version+1 WHERE id=?`,
				target, now, tid); err != nil {
				return err
			}
			t, err := getTaskTx(tx, tid)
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

// Duplicate 复制任务及其子任务、标签与相对提醒。
func (s *TaskStore) Duplicate(id string) (model.Task, error) {
	var newID string
	err := s.db.Tx(func(tx *sql.Tx) error {
		src, err := getTaskTx(tx, id)
		if err != nil {
			return err
		}
		now := db.Now()
		newID = uuid.NewString()
		clone := src
		clone.ID = newID
		clone.Title = src.Title + " (副本)"
		clone.CompletedAt = ""
		clone.Status = model.StatusTodo
		clone.CreatedAt = now
		clone.UpdatedAt = now
		clone.Version = 1
		clone.CreatedAt = now
		if err := insertTask(tx, clone); err != nil {
			return err
		}
		tags, err := taskTagIDs(tx, id)
		if err != nil {
			return err
		}
		if err := setTaskTags(tx, newID, tags); err != nil {
			return err
		}
		clone.TagIDs = tags
		if err := s.copyReminders(tx, id, newID); err != nil {
			return err
		}
		if err := s.copySubtasks(tx, id, newID, now); err != nil {
			return err
		}
		return s.recordTaskChange(tx, clone)
	})
	if err != nil {
		return model.Task{}, err
	}
	return s.GetTask(newID)
}
