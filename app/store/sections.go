package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// SectionStore manages custom task groups (board columns / list sections).
type SectionStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewSectionStore creates a section store.
func NewSectionStore(d *db.DB, changes *ChangeStore) *SectionStore {
	return &SectionStore{db: d, changes: changes}
}

// List returns active sections for a list ordered by sort_order.
func (s *SectionStore) List(listID string) ([]model.TaskSection, error) {
	rows, err := s.db.SQL.Query(`SELECT id, list_id, name, sort_order, created_at, updated_at, deleted_at, version
		FROM task_sections WHERE list_id = ? AND deleted_at = '' ORDER BY sort_order, created_at`, listID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.TaskSection{}
	for rows.Next() {
		var item model.TaskSection
		if err := rows.Scan(&item.ID, &item.ListID, &item.Name, &item.SortOrder,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt, &item.Version); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Create adds a section to a list.
func (s *SectionStore) Create(listID, name string) (model.TaskSection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.TaskSection{}, fmt.Errorf("分组名称不能为空")
	}
	if listID == "" {
		listID = model.ListInbox
	}
	var exists int
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM lists WHERE id = ? AND deleted_at = ''`, listID).Scan(&exists); err != nil {
		return model.TaskSection{}, err
	}
	if exists == 0 {
		return model.TaskSection{}, fmt.Errorf("清单不存在")
	}
	now := db.Now()
	item := model.TaskSection{ID: uuid.NewString(), ListID: listID, Name: name, CreatedAt: now, UpdatedAt: now, Version: 1}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if err := tx.QueryRow(`SELECT COALESCE(MAX(sort_order), 0) + 1 FROM task_sections WHERE list_id = ?`, listID).Scan(&item.SortOrder); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO task_sections(id, list_id, name, sort_order, created_at, updated_at, deleted_at, version)
			VALUES(?,?,?,?,?,?,?,?)`,
			item.ID, item.ListID, item.Name, item.SortOrder, item.CreatedAt, item.UpdatedAt, "", item.Version); err != nil {
			return err
		}
		return s.recordChange(tx, item)
	})
	return item, err
}

// Rename updates a section name.
func (s *SectionStore) Rename(id, name string) (model.TaskSection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.TaskSection{}, fmt.Errorf("分组名称不能为空")
	}
	var item model.TaskSection
	err := s.db.Tx(func(tx *sql.Tx) error {
		if err := tx.QueryRow(`SELECT id, list_id, name, sort_order, created_at, updated_at, deleted_at, version
			FROM task_sections WHERE id = ? AND deleted_at = ''`, id).Scan(&item.ID, &item.ListID, &item.Name,
			&item.SortOrder, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt, &item.Version); err != nil {
			return err
		}
		item.Name = name
		item.UpdatedAt = db.Now()
		item.Version++
		if _, err := tx.Exec(`UPDATE task_sections SET name=?, updated_at=?, version=? WHERE id=?`,
			item.Name, item.UpdatedAt, item.Version, item.ID); err != nil {
			return err
		}
		return s.recordChange(tx, item)
	})
	return item, err
}

// Delete soft-deletes a section and moves its tasks back to ungrouped.
func (s *SectionStore) Delete(id string) error {
	return s.db.Tx(func(tx *sql.Tx) error {
		var item model.TaskSection
		if err := tx.QueryRow(`SELECT id, list_id, name, sort_order, created_at, updated_at, deleted_at, version
			FROM task_sections WHERE id = ? AND deleted_at = ''`, id).Scan(&item.ID, &item.ListID, &item.Name,
			&item.SortOrder, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt, &item.Version); err != nil {
			return err
		}
		now := db.Now()
		rows, err := tx.Query(`SELECT id FROM tasks WHERE section_id = ? AND deleted_at = ''`, id)
		if err != nil {
			return err
		}
		ids := []string{}
		for rows.Next() {
			var taskID string
			if err := rows.Scan(&taskID); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, taskID)
		}
		rows.Close()
		for _, taskID := range ids {
			if _, err := tx.Exec(`UPDATE tasks SET section_id='', updated_at=?, version=version+1 WHERE id=?`, now, taskID); err != nil {
				return err
			}
			t, err := getTaskAnyTx(tx, taskID)
			if err != nil {
				return err
			}
			raw, err := json.Marshal(t)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "task", taskID, "upsert", string(raw)); err != nil {
				return err
			}
		}
		item.DeletedAt = now
		item.UpdatedAt = now
		item.Version++
		if _, err := tx.Exec(`UPDATE task_sections SET deleted_at=?, updated_at=?, version=? WHERE id=?`,
			item.DeletedAt, item.UpdatedAt, item.Version, item.ID); err != nil {
			return err
		}
		return s.recordChange(tx, item)
	})
}

// Reorder updates section order by the provided IDs.
func (s *SectionStore) Reorder(ids []string) error {
	return s.db.Tx(func(tx *sql.Tx) error {
		for index, id := range ids {
			var item model.TaskSection
			if err := tx.QueryRow(`SELECT id, list_id, name, sort_order, created_at, updated_at, deleted_at, version
				FROM task_sections WHERE id = ? AND deleted_at = ''`, id).Scan(&item.ID, &item.ListID, &item.Name,
				&item.SortOrder, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt, &item.Version); err != nil {
				return err
			}
			item.SortOrder = float64(index + 1)
			item.UpdatedAt = db.Now()
			item.Version++
			if _, err := tx.Exec(`UPDATE task_sections SET sort_order=?, updated_at=?, version=? WHERE id=?`,
				item.SortOrder, item.UpdatedAt, item.Version, item.ID); err != nil {
				return err
			}
			if err := s.recordChange(tx, item); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *SectionStore) recordChange(tx *sql.Tx, item model.TaskSection) error {
	raw, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return s.changes.Add(tx, "task_section", item.ID, "upsert", string(raw))
}
