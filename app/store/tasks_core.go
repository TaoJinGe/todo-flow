package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/repeat"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// TaskStore 负责任务的读写、排序与重复规则。
type TaskStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewTaskStore 创建任务仓储。
func NewTaskStore(d *db.DB, changes *ChangeStore) *TaskStore {
	return &TaskStore{db: d, changes: changes}
}

const taskColumns = `id, list_id, parent_id, title, notes, status, priority, due_date, due_time,
	all_day, start_date, start_time, repeat_rule, repeat_until, completed_at, sort_order,
	pinned, quadrant_override, created_at, updated_at, deleted_at, version, section_id`

func scanTask(sc interface{ Scan(dest ...any) error }) (model.Task, error) {
	var t model.Task
	var allDay, pinned int
	err := sc.Scan(&t.ID, &t.ListID, &t.ParentID, &t.Title, &t.Notes, &t.Status, &t.Priority,
		&t.DueDate, &t.DueTime, &allDay, &t.StartDate, &t.StartTime, &t.RepeatRule, &t.RepeatUntil,
		&t.CompletedAt, &t.SortOrder, &pinned, &t.QuadrantOverride, &t.CreatedAt, &t.UpdatedAt,
		&t.DeletedAt, &t.Version, &t.SectionID)
	t.AllDay = allDay == 1
	t.Pinned = pinned == 1
	if t.Tags == nil {
		t.Tags = []model.Tag{}
	}
	if t.TagIDs == nil {
		t.TagIDs = []string{}
	}
	return t, err
}

// recordTaskChange 记录任务变更（事务内）。
func (s *TaskStore) recordTaskChange(tx *sql.Tx, t model.Task) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return s.changes.Add(tx, "task", t.ID, "upsert", string(raw))
}

// validateTask 校验任务字段格式。
func validateTask(t model.Task) error {
	if strings.TrimSpace(t.Title) == "" {
		return fmt.Errorf("任务标题不能为空")
	}
	if t.Status != model.StatusTodo && t.Status != model.StatusDone {
		return fmt.Errorf("任务状态无效: %s", t.Status)
	}
	switch t.Priority {
	case model.PriorityNone, model.PriorityLow, model.PriorityMedium, model.PriorityHigh:
	default:
		return fmt.Errorf("优先级无效: %d", t.Priority)
	}
	if t.DueDate != "" && !util.IsValidDate(t.DueDate) {
		return fmt.Errorf("截止日期格式应为 YYYY-MM-DD")
	}
	if t.StartDate != "" && !util.IsValidDate(t.StartDate) {
		return fmt.Errorf("开始日期格式应为 YYYY-MM-DD")
	}
	if t.DueTime != "" && !util.IsValidTime(t.DueTime) {
		return fmt.Errorf("截止时间格式应为 HH:mm")
	}
	if t.StartTime != "" && !util.IsValidTime(t.StartTime) {
		return fmt.Errorf("开始时间格式应为 HH:mm")
	}
	if _, err := repeat.Parse(t.RepeatRule); err != nil {
		return fmt.Errorf("重复规则无效: %w", err)
	}
	if t.QuadrantOverride < 0 || t.QuadrantOverride > 4 {
		return fmt.Errorf("象限值无效")
	}
	return nil
}

// Quadrant 计算任务所属象限：1 重要且紧急，2 重要不紧急，3 紧急不重要，4 都不。
func Quadrant(t model.Task) int {
	if t.QuadrantOverride >= 1 && t.QuadrantOverride <= 4 {
		return t.QuadrantOverride
	}
	urgent := t.DueDate != "" && t.DueDate <= util.Today()
	important := t.Priority >= model.PriorityMedium
	switch {
	case important && urgent:
		return 1
	case important:
		return 2
	case urgent:
		return 3
	default:
		return 4
	}
}

// ensureList 确认清单存在，否则回退到收集箱。
func (s *TaskStore) ensureList(tx *sql.Tx, listID string) (string, error) {
	if listID == "" {
		return model.ListInbox, nil
	}
	var exists int
	err := tx.QueryRow(`SELECT COUNT(*) FROM lists WHERE id = ? AND kind = 'list' AND deleted_at = ''`, listID).Scan(&exists)
	if err != nil {
		return "", err
	}
	if exists == 0 {
		return model.ListInbox, nil
	}
	return listID, nil
}

// nextSortOrder 计算新任务的排序值。
func (s *TaskStore) nextSortOrder(tx *sql.Tx, listID, parentID string, insertAtTop bool) (float64, error) {
	var minV, maxV sql.NullFloat64
	err := tx.QueryRow(`SELECT MIN(sort_order), MAX(sort_order) FROM tasks
		WHERE list_id = ? AND parent_id = ? AND deleted_at = ''`, listID, parentID).Scan(&minV, &maxV)
	if err != nil {
		return 0, err
	}
	if !minV.Valid {
		return 1000, nil
	}
	if insertAtTop {
		return minV.Float64 - 1000, nil
	}
	return maxV.Float64 + 1000, nil
}

// applyDueReminders 在截止时间变化后重算相对提醒时间。
func (s *TaskStore) applyDueReminders(tx *sql.Tx, t model.Task) error {
	rows, err := tx.Query(`SELECT id, offset_minutes FROM reminders WHERE task_id = ? AND deleted_at = ''`, t.ID)
	if err != nil {
		return err
	}
	type item struct {
		id     string
		offset int
	}
	items := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.offset); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, it := range items {
		if it.offset < 0 {
			continue
		}
		at := util.RemindAtFrom(t.DueDate, t.DueTime, it.offset)
		if at == "" {
			continue
		}
		if _, err := tx.Exec(`UPDATE reminders SET remind_at = ?, sent = 0, updated_at = ?, version = version + 1 WHERE id = ?`,
			at, db.Now(), it.id); err != nil {
			return err
		}
	}
	return nil
}

// generateNextOccurrence 为完成的重复任务创建下一次实例。
func (s *TaskStore) generateNextOccurrence(tx *sql.Tx, t model.Task) error {
	rule, err := repeat.Parse(t.RepeatRule)
	if err != nil || rule == nil {
		return nil
	}
	next := repeat.Next(rule, t.DueDate)
	if next == "" {
		return nil
	}
	// 幂等：同一父任务、同一日期已存在未删除的实例则跳过。
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM tasks WHERE parent_id = '' AND list_id = ? AND title = ? AND due_date = ? AND repeat_rule = ? AND deleted_at = ''`,
		t.ListID, t.Title, next, t.RepeatRule).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := db.Now()
	clone := t
	clone.ID = uuid.NewString()
	clone.Status = model.StatusTodo
	clone.CompletedAt = ""
	clone.DueDate = next
	clone.CreatedAt = now
	clone.UpdatedAt = now
	clone.Version = 1
	clone.SortOrder = t.SortOrder
	clone.Tags = nil
	clone.TagIDs = []string{}
	clone.SubtaskTotal = 0
	clone.SubtaskDone = 0
	if _, err := tx.Exec(`INSERT INTO tasks(`+taskColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		clone.ID, clone.ListID, clone.ParentID, clone.Title, clone.Notes, clone.Status, clone.Priority,
		clone.DueDate, clone.DueTime, boolInt(clone.AllDay), clone.StartDate, clone.StartTime,
		clone.RepeatRule, clone.RepeatUntil, clone.CompletedAt, clone.SortOrder, boolInt(clone.Pinned),
		clone.QuadrantOverride, clone.CreatedAt, clone.UpdatedAt, "", clone.Version, clone.SectionID); err != nil {
		return err
	}
	for _, tagID := range t.TagIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO task_tags(task_id, tag_id) VALUES(?, ?)`, clone.ID, tagID); err != nil {
			return err
		}
	}
	// 复制相对提醒。
	rows, err := tx.Query(`SELECT offset_minutes FROM reminders WHERE task_id = ? AND deleted_at = '' AND offset_minutes >= 0`, t.ID)
	if err != nil {
		return err
	}
	offsets := []int{}
	for rows.Next() {
		var off int
		if err := rows.Scan(&off); err != nil {
			rows.Close()
			return err
		}
		offsets = append(offsets, off)
	}
	rows.Close()
	for _, off := range offsets {
		at := util.RemindAtFrom(clone.DueDate, clone.DueTime, off)
		if at == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO reminders(id, task_id, remind_at, offset_minutes, sent, created_at, updated_at)
			VALUES(?, ?, ?, ?, 0, ?, ?)`, uuid.NewString(), clone.ID, at, off, now, now); err != nil {
			return err
		}
	}
	return s.recordTaskChange(tx, clone)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
