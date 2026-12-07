package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// Create 创建任务。insertAtTop 控制新任务插入顶部或底部。
func (s *TaskStore) Create(in model.TaskInput, insertAtTop bool) (model.Task, error) {
	now := db.Now()
	t := model.Task{
		ID:        uuid.NewString(),
		ListID:    model.ListInbox,
		Title:     "",
		Status:    model.StatusTodo,
		Priority:  model.PriorityNone,
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
		Tags:      []model.Tag{},
		TagIDs:    []string{},
	}
	applyInput(&t, in)
	t.Title = strings.TrimSpace(t.Title)
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if err := validateTask(t); err != nil {
		return model.Task{}, err
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		listID, err := s.ensureList(tx, t.ListID)
		if err != nil {
			return err
		}
		t.ListID = listID
		if in.SortOrder == nil {
			order, err := s.nextSortOrder(tx, t.ListID, t.ParentID, insertAtTop)
			if err != nil {
				return err
			}
			t.SortOrder = order
		}
		if err := insertTask(tx, t); err != nil {
			return err
		}
		if in.TagIDs != nil {
			if err := setTaskTags(tx, t.ID, *in.TagIDs); err != nil {
				return err
			}
			t.TagIDs = *in.TagIDs
		}
		return s.recordTaskChange(tx, t)
	})
	if err != nil {
		return model.Task{}, err
	}
	return s.GetTask(t.ID)
}

// Update 更新任务并返回最新数据。
func (s *TaskStore) Update(in model.TaskInput) (model.Task, error) {
	if strings.TrimSpace(in.ID) == "" {
		return model.Task{}, fmt.Errorf("缺少任务 ID")
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		cur, err := getTaskTx(tx, in.ID)
		if err != nil {
			return err
		}
		return s.updateTx(tx, cur, in)
	})
	if err != nil {
		return model.Task{}, err
	}
	return s.GetTask(in.ID)
}

// updateTx 在一个事务内完成字段更新、状态迁移与重复任务生成。
func (s *TaskStore) updateTx(tx *sql.Tx, cur model.Task, in model.TaskInput) error {
	prevStatus := cur.Status
	prevDueDate, prevDueTime := cur.DueDate, cur.DueTime
	applyInput(&cur, in)
	cur.Title = strings.TrimSpace(cur.Title)
	if cur.Status == model.StatusDone && prevStatus != model.StatusDone {
		cur.CompletedAt = db.Now()
	}
	if cur.Status == model.StatusTodo {
		cur.CompletedAt = ""
	}
	if in.ListID != nil {
		listID, err := s.ensureList(tx, cur.ListID)
		if err != nil {
			return err
		}
		cur.ListID = listID
	}
	if err := validateTask(cur); err != nil {
		return err
	}
	tagIDs, err := taskTagIDs(tx, cur.ID)
	if err != nil {
		return err
	}
	cur.TagIDs = tagIDs
	cur.UpdatedAt = db.Now()
	cur.Version++
	if _, err := tx.Exec(`UPDATE tasks SET list_id=?, parent_id=?, title=?, notes=?, status=?, priority=?,
		due_date=?, due_time=?, all_day=?, start_date=?, start_time=?, repeat_rule=?, repeat_until=?,
		completed_at=?, sort_order=?, pinned=?, quadrant_override=?, updated_at=?, version=?, section_id=?
		WHERE id=?`,
		cur.ListID, cur.ParentID, cur.Title, cur.Notes, cur.Status, cur.Priority, cur.DueDate,
		cur.DueTime, boolInt(cur.AllDay), cur.StartDate, cur.StartTime, cur.RepeatRule, cur.RepeatUntil,
		cur.CompletedAt, cur.SortOrder, boolInt(cur.Pinned), cur.QuadrantOverride, cur.UpdatedAt,
		cur.Version, cur.SectionID, cur.ID); err != nil {
		return err
	}
	if in.TagIDs != nil {
		if err := setTaskTags(tx, cur.ID, *in.TagIDs); err != nil {
			return err
		}
		cur.TagIDs = *in.TagIDs
	}
	if cur.DueDate != prevDueDate || cur.DueTime != prevDueTime || cur.Status != prevStatus {
		if err := s.applyDueReminders(tx, cur); err != nil {
			return err
		}
	}
	if cur.Status == model.StatusDone && prevStatus != model.StatusDone && cur.ParentID == "" {
		if err := s.generateNextOccurrence(tx, cur); err != nil {
			return err
		}
	}
	return s.recordTaskChange(tx, cur)
}

// SetStatus 完成或取消完成任务。
func (s *TaskStore) SetStatus(id string, done bool) (model.Task, error) {
	status := model.StatusTodo
	if done {
		status = model.StatusDone
	}
	return s.Update(model.TaskInput{ID: id, Status: &status})
}

// BulkUpdate 对多个任务应用同一组字段。批量操作在一个事务中完成。
func (s *TaskStore) BulkUpdate(ids []string, in model.TaskInput) (int, error) {
	if len(ids) == 0 {
		return 0, fmt.Errorf("未选择任务")
	}
	updated := 0
	err := s.db.Tx(func(tx *sql.Tx) error {
		for _, id := range ids {
			cur, err := getTaskTx(tx, id)
			if err != nil {
				if err == sql.ErrNoRows {
					continue
				}
				return err
			}
			single := in
			single.ID = id
			if err := s.updateTx(tx, cur, single); err != nil {
				return err
			}
			updated++
		}
		return nil
	})
	return updated, err
}

func insertTask(tx *sql.Tx, t model.Task) error {
	_, err := tx.Exec(`INSERT INTO tasks(`+taskColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.ID, t.ListID, t.ParentID, t.Title, t.Notes, t.Status, t.Priority, t.DueDate, t.DueTime,
		boolInt(t.AllDay), t.StartDate, t.StartTime, t.RepeatRule, t.RepeatUntil, t.CompletedAt,
		t.SortOrder, boolInt(t.Pinned), t.QuadrantOverride, t.CreatedAt, t.UpdatedAt, t.DeletedAt, t.Version, t.SectionID)
	return err
}

func getTaskTx(tx *sql.Tx, id string) (model.Task, error) {
	t, err := scanTask(tx.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ? AND deleted_at = ''`, id))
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

// applyInput 把非空指针字段写入任务。
func applyInput(t *model.Task, in model.TaskInput) {
	if in.ID != "" {
		t.ID = in.ID
	}
	if in.ListID != nil {
		t.ListID = *in.ListID
	}
	if in.ParentID != nil {
		t.ParentID = *in.ParentID
	}
	if in.Title != nil {
		t.Title = *in.Title
	}
	if in.Notes != nil {
		t.Notes = *in.Notes
	}
	if in.Status != nil {
		t.Status = *in.Status
	}
	if in.Priority != nil {
		t.Priority = *in.Priority
	}
	if in.DueDate != nil {
		t.DueDate = *in.DueDate
	}
	if in.DueTime != nil {
		t.DueTime = *in.DueTime
	}
	if in.AllDay != nil {
		t.AllDay = *in.AllDay
	}
	if in.StartDate != nil {
		t.StartDate = *in.StartDate
	}
	if in.StartTime != nil {
		t.StartTime = *in.StartTime
	}
	if in.RepeatRule != nil {
		t.RepeatRule = *in.RepeatRule
	}
	if in.RepeatUntil != nil {
		t.RepeatUntil = *in.RepeatUntil
	}
	if in.SortOrder != nil {
		t.SortOrder = *in.SortOrder
	}
	if in.Pinned != nil {
		t.Pinned = *in.Pinned
	}
	if in.QuadrantOverride != nil {
		t.QuadrantOverride = *in.QuadrantOverride
	}
	if in.SectionID != nil {
		t.SectionID = *in.SectionID
	}
	if in.TagIDs != nil {
		t.TagIDs = *in.TagIDs
	}
}

func descendantIDs(tx *sql.Tx, id string) ([]string, error) {
	rows, err := tx.Query(`WITH RECURSIVE sub(id) AS (
		SELECT id FROM tasks WHERE id = ?
		UNION ALL
		SELECT t.id FROM tasks t JOIN sub s ON t.parent_id = s.id
	) SELECT id FROM sub`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		ids = append(ids, v)
	}
	return ids, rows.Err()
}
