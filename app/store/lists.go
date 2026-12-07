package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// ListStore 负责清单与清单文件夹。
type ListStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewListStore 创建清单仓储。
func NewListStore(d *db.DB, changes *ChangeStore) *ListStore {
	return &ListStore{db: d, changes: changes}
}

const listColumns = `id, name, color, icon, kind, folder_id, sort_order, view_mode, sort_by, group_by,
	archived, rule_json, created_at, updated_at, deleted_at, version`

func scanList(sc interface{ Scan(dest ...any) error }) (model.List, error) {
	var l model.List
	var archived int
	err := sc.Scan(&l.ID, &l.Name, &l.Color, &l.Icon, &l.Kind, &l.FolderID, &l.SortOrder,
		&l.ViewMode, &l.SortBy, &l.GroupBy, &archived, &l.RuleJSON, &l.CreatedAt, &l.UpdatedAt,
		&l.DeletedAt, &l.Version)
	l.Archived = archived == 1
	return l, err
}

// EnsureBuiltins 首次启动时创建收集箱，重复执行安全。
func (s *ListStore) EnsureBuiltins() error {
	now := db.Now()
	_, err := s.db.SQL.Exec(`INSERT INTO lists(id, name, color, icon, kind, folder_id, sort_order,
		view_mode, sort_by, group_by, archived, rule_json, created_at, updated_at, deleted_at, version)
		VALUES('inbox', 'Inbox', '#3b82f6', 'inbox', 'list', '', 0, 'board', 'manual', 'none', 0, '', ?, ?, '', 1)
		ON CONFLICT(id) DO NOTHING`, now, now)
	return err
}

// List 返回清单与文件夹（含未删除项）；withCounts 时统计未完成任务数。
func (s *ListStore) List(includeArchived, withCounts bool) ([]model.List, error) {
	where := `deleted_at = ''`
	if !includeArchived {
		where += ` AND archived = 0`
	}
	rows, err := s.db.SQL.Query(`SELECT ` + listColumns + ` FROM lists WHERE ` + where + ` ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.List{}
	for rows.Next() {
		l, err := scanList(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if withCounts {
		counts, err := s.taskCounts()
		if err != nil {
			return nil, err
		}
		for i := range out {
			out[i].Count = counts[out[i].ID]
		}
	}
	return out, nil
}

// Get 读取单个清单。
func (s *ListStore) Get(id string) (model.List, error) {
	l, err := scanList(s.db.SQL.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ?`, id))
	return l, err
}

// Create 创建清单或文件夹。
func (s *ListStore) Create(in model.ListInput) (model.List, error) {
	now := db.Now()
	l := model.List{
		ID:        uuid.NewString(),
		Name:      "未命名清单",
		Color:     "#3b82f6",
		Icon:      "list",
		Kind:      "list",
		ViewMode:  model.ViewBoard,
		SortBy:    "manual",
		GroupBy:   "section",
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}
	applyListInput(&l, in)
	if strings.TrimSpace(l.Name) == "" {
		return model.List{}, fmt.Errorf("清单名称不能为空")
	}
	if l.Kind != "list" && l.Kind != "folder" && l.Kind != "smart" {
		return model.List{}, fmt.Errorf("清单类型无效")
	}
	if l.Kind == "folder" {
		l.FolderID = ""
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if in.SortOrder == nil {
			var maxV sql.NullFloat64
			if err := tx.QueryRow(`SELECT MAX(sort_order) FROM lists WHERE kind = ? AND deleted_at = ''`, l.Kind).Scan(&maxV); err != nil {
				return err
			}
			if maxV.Valid {
				l.SortOrder = maxV.Float64 + 1000
			} else {
				l.SortOrder = 1000
			}
		}
		if _, err := tx.Exec(`INSERT INTO lists(`+listColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			l.ID, l.Name, l.Color, l.Icon, l.Kind, l.FolderID, l.SortOrder, l.ViewMode, l.SortBy,
			l.GroupBy, boolInt(l.Archived), l.RuleJSON, l.CreatedAt, l.UpdatedAt, l.DeletedAt, l.Version); err != nil {
			return err
		}
		return s.record(tx, l)
	})
	if err != nil {
		return model.List{}, err
	}
	return l, nil
}

// Update 更新清单或文件夹。
func (s *ListStore) Update(in model.ListInput) (model.List, error) {
	if in.ID == "" {
		return model.List{}, fmt.Errorf("缺少清单 ID")
	}
	var result model.List
	err := s.db.Tx(func(tx *sql.Tx) error {
		cur, err := scanList(tx.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ? AND deleted_at = ''`, in.ID))
		if err != nil {
			return err
		}
		applyListInput(&cur, in)
		if strings.TrimSpace(cur.Name) == "" {
			return fmt.Errorf("清单名称不能为空")
		}
		cur.UpdatedAt = db.Now()
		cur.Version++
		if _, err := tx.Exec(`UPDATE lists SET name=?, color=?, icon=?, kind=?, folder_id=?, sort_order=?,
			view_mode=?, sort_by=?, group_by=?, archived=?, rule_json=?, updated_at=?, version=? WHERE id=?`,
			cur.Name, cur.Color, cur.Icon, cur.Kind, cur.FolderID, cur.SortOrder, cur.ViewMode,
			cur.SortBy, cur.GroupBy, boolInt(cur.Archived), cur.RuleJSON, cur.UpdatedAt, cur.Version, cur.ID); err != nil {
			return err
		}
		result = cur
		return s.record(tx, cur)
	})
	if err != nil {
		return model.List{}, err
	}
	return result, nil
}

// Reorder 按给定顺序重排清单。
func (s *ListStore) Reorder(ids []string) error {
	return s.db.Tx(func(tx *sql.Tx) error {
		for i, id := range ids {
			cur, err := scanList(tx.QueryRow(`SELECT `+listColumns+` FROM lists WHERE id = ?`, id))
			if err != nil {
				if err == sql.ErrNoRows {
					continue
				}
				return err
			}
			cur.SortOrder = float64(i+1) * 1000
			cur.UpdatedAt = db.Now()
			cur.Version++
			if _, err := tx.Exec(`UPDATE lists SET sort_order=?, updated_at=?, version=? WHERE id=?`, cur.SortOrder, cur.UpdatedAt, cur.Version, id); err != nil {
				return err
			}
			if err := s.record(tx, cur); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *ListStore) record(tx *sql.Tx, l model.List) error {
	raw, err := marshalJSON(l)
	if err != nil {
		return err
	}
	return s.changes.Add(tx, "list", l.ID, "upsert", raw)
}

func (s *ListStore) taskCounts() (map[string]int, error) {
	rows, err := s.db.SQL.Query(`SELECT list_id, COUNT(*) FROM tasks
		WHERE deleted_at = '' AND parent_id = '' AND status = 'todo' GROUP BY list_id`)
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

func applyListInput(l *model.List, in model.ListInput) {
	if in.Name != nil {
		l.Name = *in.Name
	}
	if in.Color != nil {
		l.Color = *in.Color
	}
	if in.Icon != nil {
		l.Icon = *in.Icon
	}
	if in.Kind != nil {
		l.Kind = *in.Kind
	}
	if in.FolderID != nil {
		l.FolderID = *in.FolderID
	}
	if in.SortOrder != nil {
		l.SortOrder = *in.SortOrder
	}
	if in.ViewMode != nil {
		l.ViewMode = *in.ViewMode
	}
	if in.SortBy != nil {
		l.SortBy = *in.SortBy
	}
	if in.GroupBy != nil {
		l.GroupBy = *in.GroupBy
	}
	if in.Archived != nil {
		l.Archived = *in.Archived
	}
	if in.RuleJSON != nil {
		l.RuleJSON = *in.RuleJSON
	}
}
