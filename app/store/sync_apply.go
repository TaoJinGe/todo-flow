package store

import (
	"database/sql"
	"encoding/json"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/settings"
)

// SyncStore 把拉取到的远端变更写入本地数据库。
// 写入远端数据时不产生 outbox，避免同步回环。
type SyncStore struct {
	db *db.DB
}

// NewSyncStore 创建远端应用仓储。
func NewSyncStore(d *db.DB) *SyncStore {
	return &SyncStore{db: d}
}

// Apply 应用一条远端变更。
func (s *SyncStore) Apply(entity, entityID string, payload json.RawMessage) error {
	return s.apply(entity, entityID, payload, false)
}

// ApplyRemote 强制应用远端版本（冲突采纳），即使本地仍有未推送变更。
func (s *SyncStore) ApplyRemote(entity, entityID string, payload json.RawMessage) error {
	return s.apply(entity, entityID, payload, true)
}

func (s *SyncStore) apply(entity, entityID string, payload json.RawMessage, force bool) error {
	if entityID == "" {
		entityID = entityIDOf(payload)
	}
	if !force && s.hasPendingLocal(entity, entityID) {
		return nil
	}
	switch entity {
	case "task":
		return s.applyTask(payload)
	case "list":
		return s.applyList(payload)
	case "tag":
		return s.applyTag(payload)
	case "reminder":
		return s.applyReminder(payload)
	case "attachment":
		return s.applyAttachment(payload)
	case "habit":
		return s.applyHabit(payload)
	case "habit_log":
		return s.applyHabitLog(payload)
	case "focus_session":
		return s.applyFocus(payload)
	case "setting":
		return s.applySetting(payload)
	case "task_section":
		return s.applySection(payload)
	default:
		return nil
	}
}

func entityIDOf(payload json.RawMessage) string {
	var probe struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(payload, &probe)
	return probe.ID
}

// hasPendingLocal 判断实体是否存在未推送的本地变更，存在时以本地为准。
func (s *SyncStore) hasPendingLocal(entity, entityID string) bool {
	if entityID == "" {
		return false
	}
	var n int
	err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM changes WHERE synced = 0 AND entity = ? AND entity_id = ?`,
		entity, entityID).Scan(&n)
	return err == nil && n > 0
}

func isHardDelete(payload json.RawMessage) bool {
	var probe struct {
		Hard bool `json:"hard"`
	}
	_ = json.Unmarshal(payload, &probe)
	return probe.Hard
}

func (s *SyncStore) applyTask(payload json.RawMessage) error {
	var t model.Task
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if isHardDelete(payload) {
		return s.db.Tx(func(tx *sql.Tx) error {
			ids, err := taskTreeIDs(tx, []string{t.ID})
			if err != nil {
				return err
			}
			for _, id := range ids {
				if _, err := tx.Exec(`DELETE FROM task_tags WHERE task_id = ?`, id); err != nil {
					return err
				}
				if _, err := tx.Exec(`DELETE FROM reminders WHERE task_id = ?`, id); err != nil {
					return err
				}
				if _, err := tx.Exec(`DELETE FROM attachments WHERE task_id = ?`, id); err != nil {
					return err
				}
				if _, err := tx.Exec(`DELETE FROM tasks WHERE id = ?`, id); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return s.db.Tx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO tasks(`+taskColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET list_id=excluded.list_id, parent_id=excluded.parent_id,
			title=excluded.title, notes=excluded.notes, status=excluded.status, priority=excluded.priority,
			due_date=excluded.due_date, due_time=excluded.due_time, all_day=excluded.all_day,
			start_date=excluded.start_date, start_time=excluded.start_time, repeat_rule=excluded.repeat_rule,
			repeat_until=excluded.repeat_until, completed_at=excluded.completed_at, sort_order=excluded.sort_order,
			pinned=excluded.pinned, quadrant_override=excluded.quadrant_override, updated_at=excluded.updated_at,
			deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
			t.ID, orStr(t.ListID, model.ListInbox), t.ParentID, t.Title, t.Notes, orStr(t.Status, model.StatusTodo),
			t.Priority, t.DueDate, t.DueTime, boolInt(t.AllDay), t.StartDate, t.StartTime, t.RepeatRule,
			t.RepeatUntil, t.CompletedAt, t.SortOrder, boolInt(t.Pinned), t.QuadrantOverride,
			orStr(t.CreatedAt, db.Now()), orStr(t.UpdatedAt, db.Now()), t.DeletedAt, atLeastOne(t.Version), t.SectionID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM task_tags WHERE task_id = ?`, t.ID); err != nil {
			return err
		}
		for _, tagID := range t.TagIDs {
			_, _ = tx.Exec(`INSERT OR IGNORE INTO task_tags(task_id, tag_id) VALUES(?, ?)`, t.ID, tagID)
		}
		return nil
	})
}

func (s *SyncStore) applyList(payload json.RawMessage) error {
	var l model.List
	if err := json.Unmarshal(payload, &l); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM lists WHERE id = ?`, l.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO lists(`+listColumns+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, color=excluded.color, icon=excluded.icon,
		kind=excluded.kind, folder_id=excluded.folder_id, sort_order=excluded.sort_order,
		view_mode=excluded.view_mode, sort_by=excluded.sort_by, group_by=excluded.group_by,
		archived=excluded.archived, rule_json=excluded.rule_json, updated_at=excluded.updated_at,
		deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		l.ID, orStr(l.Name, "未命名清单"), orStr(l.Color, "#3b82f6"), orStr(l.Icon, "list"),
		orStr(l.Kind, "list"), l.FolderID, l.SortOrder, orStr(l.ViewMode, model.ViewBoard),
		orStr(l.SortBy, "manual"), orStr(l.GroupBy, "none"), boolInt(l.Archived), l.RuleJSON,
		orStr(l.CreatedAt, db.Now()), orStr(l.UpdatedAt, db.Now()), l.DeletedAt, atLeastOne(l.Version))
	return err
}

func (s *SyncStore) applyTag(payload json.RawMessage) error {
	var t model.Tag
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, _ = s.db.SQL.Exec(`DELETE FROM task_tags WHERE tag_id = ?`, t.ID)
		_, err := s.db.SQL.Exec(`DELETE FROM tags WHERE id = ?`, t.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO tags(id, name, color, created_at, updated_at, deleted_at, version)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, color=excluded.color,
		updated_at=excluded.updated_at, deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		t.ID, orStr(t.Name, "标签"), orStr(t.Color, "#64748b"), orStr(t.CreatedAt, db.Now()),
		orStr(t.UpdatedAt, db.Now()), t.DeletedAt, atLeastOne(t.Version))
	return err
}

func (s *SyncStore) applyReminder(payload json.RawMessage) error {
	var r model.Reminder
	if err := json.Unmarshal(payload, &r); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM reminders WHERE id = ?`, r.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO reminders(id, task_id, remind_at, offset_minutes, sent,
		created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET remind_at=excluded.remind_at, offset_minutes=excluded.offset_minutes,
		sent=excluded.sent, updated_at=excluded.updated_at, deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		r.ID, r.TaskID, r.RemindAt, r.OffsetMinutes, boolInt(r.Sent), orStr(r.CreatedAt, db.Now()),
		orStr(r.UpdatedAt, db.Now()), r.DeletedAt, atLeastOne(r.Version))
	return err
}

func (s *SyncStore) applyAttachment(payload json.RawMessage) error {
	var a model.Attachment
	if err := json.Unmarshal(payload, &a); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM attachments WHERE id = ?`, a.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO attachments(id, task_id, name, path, size, mime,
		created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, path=excluded.path, size=excluded.size,
		mime=excluded.mime, updated_at=excluded.updated_at, deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		a.ID, a.TaskID, a.Name, a.Path, a.Size, a.Mime, orStr(a.CreatedAt, db.Now()),
		orStr(a.UpdatedAt, db.Now()), a.DeletedAt, atLeastOne(a.Version))
	return err
}

func (s *SyncStore) applyHabit(payload json.RawMessage) error {
	var h model.Habit
	if err := json.Unmarshal(payload, &h); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM habits WHERE id = ?`, h.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO habits(id, name, icon, color, frequency, goal, reminder_time,
		archived, sort_order, created_at, updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, icon=excluded.icon, color=excluded.color,
		frequency=excluded.frequency, goal=excluded.goal, reminder_time=excluded.reminder_time,
		archived=excluded.archived, sort_order=excluded.sort_order, updated_at=excluded.updated_at,
		deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		h.ID, h.Name, orStr(h.Icon, "check"), orStr(h.Color, "#22c55e"),
		orStr(h.Frequency, `{"type":"daily"}`), maxInt(h.Goal, 1), h.ReminderTime, boolInt(h.Archived),
		h.SortOrder, orStr(h.CreatedAt, db.Now()), orStr(h.UpdatedAt, db.Now()), h.DeletedAt, atLeastOne(h.Version))
	return err
}

func (s *SyncStore) applyHabitLog(payload json.RawMessage) error {
	var l model.HabitLog
	if err := json.Unmarshal(payload, &l); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM habit_logs WHERE id = ?`, l.ID)
		return err
	}
	return s.db.Tx(func(tx *sql.Tx) error {
		// 先按 id 更新；再按 habit_id+date 合并（部分唯一索引），避免不同设备同日打卡导致 pull 卡死。
		res, err := tx.Exec(`UPDATE habit_logs SET count=MAX(count, ?), note=?, updated_at=?, deleted_at=?, version=?
			WHERE id=?`, l.Count, l.Note, orStr(l.UpdatedAt, db.Now()), l.DeletedAt, atLeastOne(l.Version), l.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
		res, err = tx.Exec(`UPDATE habit_logs SET count=MAX(count, ?), note=?, updated_at=?, deleted_at=?, version=?
			WHERE habit_id=? AND date=? AND deleted_at=''`,
			l.Count, l.Note, orStr(l.UpdatedAt, db.Now()), l.DeletedAt, atLeastOne(l.Version), l.HabitID, l.Date)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
		_, err = tx.Exec(`INSERT INTO habit_logs(id, habit_id, date, count, note, created_at,
			updated_at, deleted_at, version) VALUES(?,?,?,?,?,?,?,?,?)`,
			l.ID, l.HabitID, l.Date, l.Count, l.Note, orStr(l.CreatedAt, db.Now()),
			orStr(l.UpdatedAt, db.Now()), l.DeletedAt, atLeastOne(l.Version))
		return err
	})
}

func (s *SyncStore) applyFocus(payload json.RawMessage) error {
	var f model.FocusSession
	if err := json.Unmarshal(payload, &f); err != nil {
		return err
	}
	if isHardDelete(payload) {
		_, err := s.db.SQL.Exec(`DELETE FROM focus_sessions WHERE id = ?`, f.ID)
		return err
	}
	_, err := s.db.SQL.Exec(`INSERT INTO focus_sessions(id, task_id, mode, planned_seconds, actual_seconds,
		started_at, ended_at, completed, note, created_at, updated_at, deleted_at, version)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET planned_seconds=excluded.planned_seconds,
		actual_seconds=excluded.actual_seconds, ended_at=excluded.ended_at, completed=excluded.completed,
		note=excluded.note, updated_at=excluded.updated_at, deleted_at=excluded.deleted_at, version=excluded.version, section_id=excluded.section_id`,
		f.ID, f.TaskID, orStr(f.Mode, "pomodoro"), f.PlannedSeconds, f.ActualSeconds,
		orStr(f.StartedAt, db.Now()), f.EndedAt, boolInt(f.Completed), f.Note,
		orStr(f.CreatedAt, db.Now()), orStr(f.UpdatedAt, db.Now()), f.DeletedAt, atLeastOne(f.Version))
	return err
}

// applySetting 应用跨设备设置。payload 为纯 JSON 字符串值。
func (s *SyncStore) applySetting(payload json.RawMessage) error {
	var key string
	var value string
	var probe struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if json.Unmarshal(payload, &probe) == nil && probe.Key != "" {
		key, value = probe.Key, probe.Value
	} else {
		return nil
	}
	// 远端设置只允许写入已注册且声明为跨设备同步的键，避免被篡改本地路径/服务器地址。
	item, ok := settings.ByKey()[key]
	if !ok || item.Scope != settings.ScopeSynced {
		return nil
	}
	if err := ValidateValue(item.Type, value); err != nil {
		return nil
	}
	_, err := s.db.SQL.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`,
		key, value, db.Now())
	return err
}

func orStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func atLeastOne(v int64) int64 {
	if v < 1 {
		return 1
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *SyncStore) applySection(payload json.RawMessage) error {
	var section model.TaskSection
	if err := json.Unmarshal(payload, &section); err != nil {
		return err
	}
	if isHardDelete(payload) {
		return s.db.Tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(`UPDATE tasks SET section_id='' WHERE section_id=?`, section.ID); err != nil {
				return err
			}
			_, err := tx.Exec(`DELETE FROM task_sections WHERE id=?`, section.ID)
			return err
		})
	}
	return s.db.Tx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO task_sections(id, list_id, name, sort_order, created_at, updated_at, deleted_at, version)
			VALUES(?,?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET list_id=excluded.list_id, name=excluded.name,
			sort_order=excluded.sort_order, updated_at=excluded.updated_at, deleted_at=excluded.deleted_at,
			version=excluded.version`,
			section.ID, section.ListID, section.Name, section.SortOrder, section.CreatedAt,
			section.UpdatedAt, section.DeletedAt, section.Version)
		if err != nil {
			return err
		}
		if section.DeletedAt != "" {
			_, err = tx.Exec(`UPDATE tasks SET section_id='' WHERE section_id=?`, section.ID)
		}
		return err
	})
}
