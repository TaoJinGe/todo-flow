package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// TagStore 负责标签。
type TagStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewTagStore 创建标签仓储。
func NewTagStore(d *db.DB, changes *ChangeStore) *TagStore {
	return &TagStore{db: d, changes: changes}
}

// List 返回全部标签，可附带任务数量。
func (s *TagStore) List(withCounts bool) ([]model.Tag, error) {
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if withCounts {
		counts, err := s.counts()
		if err != nil {
			return nil, err
		}
		for i := range out {
			out[i].Count = counts[out[i].ID]
		}
	}
	return out, nil
}

// Create 创建标签。
func (s *TagStore) Create(in model.TagInput) (model.Tag, error) {
	now := db.Now()
	t := model.Tag{ID: uuid.NewString(), Color: "#64748b", CreatedAt: now, UpdatedAt: now, Version: 1}
	applyTagInput(&t, in)
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return model.Tag{}, fmt.Errorf("标签名称不能为空")
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO tags(id, name, color, created_at, updated_at, version)
			VALUES(?, ?, ?, ?, ?, ?)`, t.ID, t.Name, t.Color, t.CreatedAt, t.UpdatedAt, t.Version); err != nil {
			return err
		}
		return s.record(tx, t)
	})
	return t, err
}

// Update 更新标签，标签改名会同步影响所有关联任务展示。
func (s *TagStore) Update(in model.TagInput) (model.Tag, error) {
	if in.ID == "" {
		return model.Tag{}, fmt.Errorf("缺少标签 ID")
	}
	var result model.Tag
	err := s.db.Tx(func(tx *sql.Tx) error {
		var t model.Tag
		err := tx.QueryRow(`SELECT id, name, color, created_at, updated_at, deleted_at, version
			FROM tags WHERE id = ? AND deleted_at = ''`, in.ID).
			Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt, &t.Version)
		if err != nil {
			return err
		}
		applyTagInput(&t, in)
		t.Name = strings.TrimSpace(t.Name)
		if t.Name == "" {
			return fmt.Errorf("标签名称不能为空")
		}
		t.UpdatedAt = db.Now()
		t.Version++
		if _, err := tx.Exec(`UPDATE tags SET name=?, color=?, updated_at=?, version=? WHERE id=?`,
			t.Name, t.Color, t.UpdatedAt, t.Version, t.ID); err != nil {
			return err
		}
		result = t
		return s.record(tx, t)
	})
	return result, err
}

// Delete 软删除标签并解除任务关联。
func (s *TagStore) Delete(id string) error {
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		var t model.Tag
		if err := tx.QueryRow(`SELECT id, name, color, created_at, updated_at, deleted_at, version
			FROM tags WHERE id = ?`, id).
			Scan(&t.ID, &t.Name, &t.Color, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt, &t.Version); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM task_tags WHERE tag_id = ?`, id); err != nil {
			return err
		}
		t.DeletedAt = now
		t.UpdatedAt = now
		t.Version++
		if _, err := tx.Exec(`UPDATE tags SET deleted_at=?, updated_at=?, version=? WHERE id=?`, t.DeletedAt, t.UpdatedAt, t.Version, id); err != nil {
			return err
		}
		return s.record(tx, t)
	})
}

func (s *TagStore) counts() (map[string]int, error) {
	rows, err := s.db.SQL.Query(`SELECT tt.tag_id, COUNT(*) FROM task_tags tt
		JOIN tasks t ON t.id = tt.task_id AND t.deleted_at = '' AND t.status = 'todo'
		GROUP BY tt.tag_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (s *TagStore) record(tx *sql.Tx, t model.Tag) error {
	raw, err := marshalJSON(t)
	if err != nil {
		return err
	}
	return s.changes.Add(tx, "tag", t.ID, "upsert", raw)
}

func applyTagInput(t *model.Tag, in model.TagInput) {
	if in.Name != nil {
		t.Name = *in.Name
	}
	if in.Color != nil {
		t.Color = *in.Color
	}
}
