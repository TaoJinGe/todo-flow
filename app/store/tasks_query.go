package store

import (
	"strings"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// buildTaskWhere 根据查询参数构造 WHERE 子句。
func buildTaskWhere(q model.TaskQuery) (string, []any) {
	clauses := []string{}
	args := []any{}
	if q.Trash {
		clauses = append(clauses, "deleted_at <> ''")
	} else {
		clauses = append(clauses, "deleted_at = ''")
	}
	if !q.IncludeSubtasks {
		clauses = append(clauses, "parent_id = ''")
	}
	view := q.View
	switch view {
	case "completed":
		clauses = append(clauses, "status = 'done'")
	case "all":
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	case "inbox":
		clauses = append(clauses, "list_id = ?")
		args = append(args, model.ListInbox)
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	case "today":
		clauses = append(clauses, "due_date <> ''", "due_date <= ?")
		args = append(args, util.Today())
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	case "tomorrow":
		clauses = append(clauses, "due_date = ?")
		args = append(args, util.Tomorrow())
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	case "next7":
		clauses = append(clauses, "due_date <> ''", "due_date >= ?", "due_date <= ?")
		args = append(args, util.Today(), util.AddDays(util.Today(), 6))
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	case "list":
		clauses = append(clauses, "list_id = ?")
		args = append(args, q.ListID)
		if !q.IncludeCompleted {
			clauses = append(clauses, "status = 'todo'")
		}
	default:
		if q.CompletedOnly {
			clauses = append(clauses, "status = 'done'")
		} else if !q.IncludeCompleted && !q.Trash {
			clauses = append(clauses, "status = 'todo'")
		}
	}
	if q.ListID != "" && view != "list" && view != "inbox" {
		clauses = append(clauses, "list_id = ?")
		args = append(args, q.ListID)
	}
	if q.Keyword != "" {
		like := "%" + q.Keyword + "%"
		clauses = append(clauses, "(title LIKE ? OR notes LIKE ?)")
		args = append(args, like, like)
	}
	if len(q.TagIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(q.TagIDs)), ",")
		clauses = append(clauses, "EXISTS (SELECT 1 FROM task_tags tt WHERE tt.task_id = tasks.id AND tt.tag_id IN ("+ph+"))")
		for _, id := range q.TagIDs {
			args = append(args, id)
		}
	}
	if len(q.Priorities) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(q.Priorities)), ",")
		clauses = append(clauses, "priority IN ("+ph+")")
		for _, p := range q.Priorities {
			args = append(args, p)
		}
	}
	if q.DateFrom != "" {
		clauses = append(clauses, "due_date >= ?")
		args = append(args, q.DateFrom)
	}
	if q.DateTo != "" {
		clauses = append(clauses, "due_date <= ?")
		args = append(args, q.DateTo)
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func buildTaskOrder(q model.TaskQuery) string {
	dir := "ASC"
	if q.SortDesc {
		dir = "DESC"
	}
	switch q.SortBy {
	case "due":
		return "ORDER BY pinned DESC, CASE WHEN due_date = '' THEN 1 ELSE 0 END ASC, due_date " + dir + ", due_time ASC, sort_order ASC"
	case "priority":
		return "ORDER BY pinned DESC, priority " + dir + ", CASE WHEN due_date = '' THEN 1 ELSE 0 END ASC, due_date ASC"
	case "created":
		return "ORDER BY pinned DESC, created_at " + dir
	case "title":
		return "ORDER BY pinned DESC, title COLLATE NOCASE " + dir
	case "completed":
		return "ORDER BY completed_at " + dir
	default:
		return "ORDER BY pinned DESC, sort_order " + dir + ", created_at ASC"
	}
}

// List 查询任务列表。
// ExistsByTitleDueInList 判断指定清单内是否存在同标题且同截止日期的未删除任务，用于导入去重。
func (s *TaskStore) ExistsByTitleDueInList(listID, title, dueDate string) (bool, error) {
	return s.ExistsByTitleDueInListStatus(listID, title, dueDate, "")
}

// ExistsByTitleDueInListStatus 额外按状态判重，导入时避免把「已完成」误判成重复而丢掉完成状态。
func (s *TaskStore) ExistsByTitleDueInListStatus(listID, title, dueDate, status string) (bool, error) {
	var count int
	if status == "" {
		err := s.db.SQL.QueryRow(
			`SELECT COUNT(*) FROM tasks WHERE deleted_at = '' AND list_id = ? AND title = ? AND due_date = ?`,
			listID, title, dueDate,
		).Scan(&count)
		return count > 0, err
	}
	err := s.db.SQL.QueryRow(
		`SELECT COUNT(*) FROM tasks WHERE deleted_at = '' AND list_id = ? AND title = ? AND due_date = ? AND status = ?`,
		listID, title, dueDate, status,
	).Scan(&count)
	return count > 0, err
}

func (s *TaskStore) List(q model.TaskQuery) ([]model.Task, error) {
	where, args := buildTaskWhere(q)
	query := `SELECT ` + taskColumns + ` FROM tasks ` + where + ` ` + buildTaskOrder(q)
	limit := q.Limit
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}
	query += ` LIMIT ? OFFSET ?`
	args = append(args, limit, q.Offset)
	rows, err := s.db.SQL.Query(query, args...)
	if err != nil {
		return nil, err
	}
	tasks := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		tasks = append(tasks, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.decorate(tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}
