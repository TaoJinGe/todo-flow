package store

import (
	"fmt"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// Groups 按分组维度返回任务分组，用于看板列与分组列表。
func (s *TaskStore) Groups(q model.TaskQuery) ([]model.TaskGroup, error) {
	q.Limit = 5000
	tasks, err := s.List(q)
	if err != nil {
		return nil, err
	}
	switch q.GroupBy {
	case "list":
		return s.groupByList(tasks)
	case "priority":
		return groupByPriority(tasks), nil
	case "due":
		return groupByDue(tasks), nil
	case "tag":
		return s.groupByTag(tasks)
	case "section":
		return s.groupBySection(q, tasks)
	default:
		return []model.TaskGroup{{Key: "all", Label: "all", Tasks: tasks, Count: len(tasks)}}, nil
	}
}

func (s *TaskStore) groupByList(tasks []model.Task) ([]model.TaskGroup, error) {
	rows, err := s.db.SQL.Query(`SELECT id, name, kind FROM lists WHERE deleted_at = '' AND archived = 0 ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	order := []string{}
	names := map[string]string{}
	for rows.Next() {
		var id, name, kind string
		if err := rows.Scan(&id, &name, &kind); err != nil {
			return nil, err
		}
		if kind != "list" {
			continue
		}
		order = append(order, id)
		names[id] = name
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildListGroups(order, names, tasks), nil
}

func buildListGroups(order []string, names map[string]string, tasks []model.Task) []model.TaskGroup {
	index := map[string]int{}
	groups := make([]model.TaskGroup, 0, len(order))
	for _, id := range order {
		index[id] = len(groups)
		groups = append(groups, model.TaskGroup{Key: id, Label: names[id], Tasks: []model.Task{}})
	}
	for _, t := range tasks {
		pos, ok := index[t.ListID]
		if !ok {
			pos = len(groups)
			index[t.ListID] = pos
			groups = append(groups, model.TaskGroup{Key: t.ListID, Label: t.ListID, Tasks: []model.Task{}})
		}
		groups[pos].Tasks = append(groups[pos].Tasks, t)
	}
	for i := range groups {
		groups[i].Count = len(groups[i].Tasks)
	}
	return groups
}

func groupByPriority(tasks []model.Task) []model.TaskGroup {
	defs := []struct {
		key   string
		value int
	}{{"5", 5}, {"3", 3}, {"1", 1}, {"0", 0}}
	groups := make([]model.TaskGroup, 0, len(defs))
	for _, d := range defs {
		groups = append(groups, model.TaskGroup{Key: d.key, Label: d.key, Tasks: []model.Task{}})
	}
	index := map[int]int{5: 0, 3: 1, 1: 2, 0: 3}
	for _, t := range tasks {
		pos, ok := index[t.Priority]
		if !ok {
			pos = 3
		}
		groups[pos].Tasks = append(groups[pos].Tasks, t)
	}
	for i := range groups {
		groups[i].Count = len(groups[i].Tasks)
	}
	return groups
}

func groupByDue(tasks []model.Task) []model.TaskGroup {
	keys := []string{"overdue", "today", "tomorrow", "next7", "later", "none"}
	groups := make([]model.TaskGroup, len(keys))
	for i, k := range keys {
		groups[i] = model.TaskGroup{Key: k, Label: k, Tasks: []model.Task{}}
	}
	today := util.Today()
	tomorrow := util.Tomorrow()
	weekEnd := util.AddDays(today, 6)
	for _, t := range tasks {
		pos := 5
		switch {
		case t.DueDate == "":
			pos = 5
		case t.DueDate < today:
			pos = 0
		case t.DueDate == today:
			pos = 1
		case t.DueDate == tomorrow:
			pos = 2
		case t.DueDate <= weekEnd:
			pos = 3
		default:
			pos = 4
		}
		groups[pos].Tasks = append(groups[pos].Tasks, t)
	}
	for i := range groups {
		groups[i].Count = len(groups[i].Tasks)
	}
	return groups
}

func (s *TaskStore) groupByTag(tasks []model.Task) ([]model.TaskGroup, error) {
	rows, err := s.db.SQL.Query(`SELECT id, name FROM tags WHERE deleted_at = '' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []model.TaskGroup{}
	index := map[string]int{}
	noneIndex := -1
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		index[id] = len(groups)
		groups = append(groups, model.TaskGroup{Key: id, Label: name, Tasks: []model.Task{}})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	noneIndex = len(groups)
	groups = append(groups, model.TaskGroup{Key: "none", Label: "none", Tasks: []model.Task{}})
	for _, t := range tasks {
		matched := false
		seen := map[string]bool{}
		for _, tag := range t.Tags {
			if seen[tag.ID] {
				continue
			}
			seen[tag.ID] = true
			if pos, ok := index[tag.ID]; ok {
				groups[pos].Tasks = append(groups[pos].Tasks, t)
				matched = true
			}
		}
		if !matched {
			groups[noneIndex].Tasks = append(groups[noneIndex].Tasks, t)
		}
	}
	for i := range groups {
		groups[i].Count = len(groups[i].Tasks)
	}
	return groups, nil
}

// Counts 返回侧栏各视图的任务数量。
func (s *TaskStore) Counts() (map[string]int, error) {
	counts := map[string]int{}
	queries := map[string]string{
		"inbox":     `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND list_id='inbox'`,
		"today":     `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND due_date<>'' AND due_date <= ?`,
		"tomorrow":  `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND due_date = ?`,
		"next7":     `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND due_date<>'' AND due_date >= ? AND due_date <= ?`,
		"all":       `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo'`,
		"completed": `SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='done'`,
		"trash":     `SELECT COUNT(*) FROM tasks WHERE deleted_at<>'' AND parent_id=''`,
	}
	args := map[string][]any{
		"today":    {util.Today()},
		"tomorrow": {util.Tomorrow()},
		"next7":    {util.Today(), util.AddDays(util.Today(), 6)},
	}
	for key, q := range queries {
		var n int
		if err := s.db.SQL.QueryRow(q, args[key]...).Scan(&n); err != nil {
			return nil, fmt.Errorf("统计 %s 失败: %w", key, err)
		}
		counts[key] = n
	}
	return counts, nil
}

func (s *TaskStore) groupBySection(q model.TaskQuery, tasks []model.Task) ([]model.TaskGroup, error) {
	rows, err := s.db.SQL.Query(`SELECT id, name FROM task_sections WHERE list_id = ? AND deleted_at = '' ORDER BY sort_order, created_at`, q.ListID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ordered := []model.TaskGroup{{Key: "ungrouped", Label: "ungrouped", Tasks: []model.Task{}}}
	index := map[string]int{"": 0}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		index[id] = len(ordered)
		ordered = append(ordered, model.TaskGroup{Key: id, Label: name, Tasks: []model.Task{}})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, task := range tasks {
		position, ok := index[task.SectionID]
		if !ok {
			position = 0
		}
		ordered[position].Tasks = append(ordered[position].Tasks, task)
	}
	for i := range ordered {
		ordered[i].Count = len(ordered[i].Tasks)
	}
	return ordered, nil
}
