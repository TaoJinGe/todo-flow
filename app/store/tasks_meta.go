package store

import (
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/google/uuid"
)

// taskTagIDs 返回任务关联的标签 ID。
func taskTagIDs(tx *sql.Tx, taskID string) ([]string, error) {
	rows, err := tx.Query(`SELECT tag_id FROM task_tags WHERE task_id = ?`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// setTaskTags 替换任务的标签集合。
func setTaskTags(tx *sql.Tx, taskID string, tagIDs []string) error {
	if _, err := tx.Exec(`DELETE FROM task_tags WHERE task_id = ?`, taskID); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, tagID := range tagIDs {
		if tagID == "" || seen[tagID] {
			continue
		}
		seen[tagID] = true
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM tags WHERE id = ? AND deleted_at = ''`, tagID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO task_tags(task_id, tag_id) VALUES(?, ?)`, taskID, tagID); err != nil {
			return err
		}
	}
	return nil
}

// loadTagsForTasks 批量加载标签，避免 N+1 查询。
func (s *TaskStore) loadTagsForTasks(ids []string) (map[string][]model.Tag, map[string][]string, error) {
	tagMap := map[string][]model.Tag{}
	idMap := map[string][]string{}
	if len(ids) == 0 {
		return tagMap, idMap, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.SQL.Query(`SELECT tt.task_id, t.id, t.name, t.color
		FROM task_tags tt JOIN tags t ON t.id = tt.tag_id
		WHERE tt.task_id IN (`+placeholders+`) AND t.deleted_at = ''
		ORDER BY t.name`, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var taskID string
		var tag model.Tag
		if err := rows.Scan(&taskID, &tag.ID, &tag.Name, &tag.Color); err != nil {
			return nil, nil, err
		}
		tagMap[taskID] = append(tagMap[taskID], tag)
		idMap[taskID] = append(idMap[taskID], tag.ID)
	}
	return tagMap, idMap, rows.Err()
}

// loadSubtaskCounts 批量统计子任务数量与已完成数量。
func (s *TaskStore) loadSubtaskCounts(ids []string) (map[string][2]int, error) {
	out := map[string][2]int{}
	if len(ids) == 0 {
		return out, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.SQL.Query(`SELECT parent_id, COUNT(*), SUM(CASE WHEN status='done' THEN 1 ELSE 0 END)
		FROM tasks WHERE parent_id IN (`+placeholders+`) AND deleted_at = '' GROUP BY parent_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var parentID string
		var total, done sql.NullInt64
		if err := rows.Scan(&parentID, &total, &done); err != nil {
			return nil, err
		}
		out[parentID] = [2]int{int(total.Int64), int(done.Int64)}
	}
	return out, rows.Err()
}

// decorate 为任务批量填充标签与子任务计数。
func (s *TaskStore) decorate(tasks []model.Task) error {
	ids := make([]string, len(tasks))
	for i := range tasks {
		ids[i] = tasks[i].ID
	}
	tags, tagIDs, err := s.loadTagsForTasks(ids)
	if err != nil {
		return err
	}
	counts, err := s.loadSubtaskCounts(ids)
	if err != nil {
		return err
	}
	for i := range tasks {
		if v, ok := tags[tasks[i].ID]; ok {
			tasks[i].Tags = v
		} else {
			tasks[i].Tags = []model.Tag{}
		}
		if v, ok := tagIDs[tasks[i].ID]; ok {
			tasks[i].TagIDs = v
		} else {
			tasks[i].TagIDs = []string{}
		}
		if v, ok := counts[tasks[i].ID]; ok {
			tasks[i].SubtaskTotal = v[0]
			tasks[i].SubtaskDone = v[1]
		}
	}
	return nil
}

// GetTask 读取单个任务（含标签与子任务计数）。
func (s *TaskStore) GetTask(id string) (model.Task, error) {
	t, err := scanTask(s.db.SQL.QueryRow(`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id))
	if err != nil {
		return model.Task{}, err
	}
	tasks := []model.Task{t}
	if err := s.decorate(tasks); err != nil {
		return model.Task{}, err
	}
	return tasks[0], nil
}

// GetDetail 读取任务详情：子任务、提醒、附件。
func (s *TaskStore) GetDetail(id string) (model.TaskDetail, error) {
	t, err := s.GetTask(id)
	if err != nil {
		return model.TaskDetail{}, err
	}
	rows, err := s.db.SQL.Query(`SELECT `+taskColumns+` FROM tasks
		WHERE parent_id = ? AND deleted_at = '' ORDER BY sort_order, created_at`, id)
	if err != nil {
		return model.TaskDetail{}, err
	}
	subtasks := []model.Task{}
	for rows.Next() {
		st, err := scanTask(rows)
		if err != nil {
			rows.Close()
			return model.TaskDetail{}, err
		}
		subtasks = append(subtasks, st)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return model.TaskDetail{}, err
	}
	if err := s.decorate(subtasks); err != nil {
		return model.TaskDetail{}, err
	}
	reminders, err := s.ListReminders(id)
	if err != nil {
		return model.TaskDetail{}, err
	}
	attachments, err := s.ListAttachments(id)
	if err != nil {
		return model.TaskDetail{}, err
	}
	return model.TaskDetail{Task: t, Subtasks: subtasks, Reminders: reminders, Attachments: attachments}, nil
}

// copyReminders 复制任务的提醒（用于复制/重复任务）。
func (s *TaskStore) copyReminders(tx *sql.Tx, srcID, dstID string) error {
	rows, err := tx.Query(`SELECT offset_minutes, remind_at FROM reminders WHERE task_id = ? AND deleted_at = ''`, srcID)
	if err != nil {
		return err
	}
	type rem struct {
		offset int
		at     string
	}
	items := []rem{}
	for rows.Next() {
		var r rem
		if err := rows.Scan(&r.offset, &r.at); err != nil {
			rows.Close()
			return err
		}
		items = append(items, r)
	}
	rows.Close()
	now := db.Now()
	for _, r := range items {
		id := uuid.NewString()
		if _, err := tx.Exec(`INSERT INTO reminders(id, task_id, remind_at, offset_minutes, sent, created_at, updated_at)
			VALUES(?, ?, ?, ?, 0, ?, ?)`, id, dstID, r.at, r.offset, now, now); err != nil {
			return err
		}
		raw, err := json.Marshal(model.Reminder{
			ID: id, TaskID: dstID, RemindAt: r.at, OffsetMinutes: r.offset,
			CreatedAt: now, UpdatedAt: now, Version: 1,
		})
		if err != nil {
			return err
		}
		if err := s.changes.Add(tx, "reminder", id, "upsert", string(raw)); err != nil {
			return err
		}
	}
	return nil
}

// copySubtasks 递归复制子任务（仅一层复制，多级由递归承担）。
func (s *TaskStore) copySubtasks(tx *sql.Tx, srcParent, dstParent, now string) error {
	rows, err := tx.Query(`SELECT `+taskColumns+` FROM tasks WHERE parent_id = ? AND deleted_at = '' ORDER BY sort_order`, srcParent)
	if err != nil {
		return err
	}
	children := []model.Task{}
	for rows.Next() {
		child, err := scanTask(rows)
		if err != nil {
			rows.Close()
			return err
		}
		children = append(children, child)
	}
	rows.Close()
	for _, child := range children {
		srcID := child.ID
		child.ID = uuid.NewString()
		child.ParentID = dstParent
		child.Status = model.StatusTodo
		child.CompletedAt = ""
		child.CreatedAt = now
		child.UpdatedAt = now
		child.Version = 1
		child.Tags = []model.Tag{}
		child.TagIDs = []string{}
		if err := insertTask(tx, child); err != nil {
			return err
		}
		tags, err := taskTagIDs(tx, srcID)
		if err != nil {
			return err
		}
		if err := setTaskTags(tx, child.ID, tags); err != nil {
			return err
		}
		child.TagIDs = tags
		if err := s.recordTaskChange(tx, child); err != nil {
			return err
		}
		if err := s.copyReminders(tx, srcID, child.ID); err != nil {
			return err
		}
		if err := s.copySubtasks(tx, srcID, child.ID, now); err != nil {
			return err
		}
	}
	return nil
}
