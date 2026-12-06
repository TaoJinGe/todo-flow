// Package reminder 实现本地提醒调度：任务提醒、逾期提醒、每日摘要、习惯提醒。
package reminder

import (
	"sync"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/platform"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// Notifier 是调度器需要的系统通知能力，便于替换为测试实现。
type Notifier interface {
	Notify(title, body string)
	Language() string
	// NotificationsSuppressed 表示当前处于免打扰或通知关闭状态；此时不消费提醒，待恢复后补发。
	NotificationsSuppressed() bool
}

// Scheduler 周期扫描待触发提醒并发出系统通知。
type Scheduler struct {
	db       *db.DB
	notifier Notifier
	settings *store.SettingsStore
	changes  *store.ChangeStore
	hub      *core.Hub
	stopCh   chan struct{}
	once     sync.Once
}

// New 创建提醒调度器。
func New(d *db.DB, notifier Notifier, settings *store.SettingsStore, changes *store.ChangeStore, hub *core.Hub) *Scheduler {
	return &Scheduler{db: d, notifier: notifier, settings: settings, changes: changes, hub: hub, stopCh: make(chan struct{})}
}

// Start 启动调度循环（30 秒一次）。
func (s *Scheduler) Start() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		s.tick()
		for {
			select {
			case <-ticker.C:
				s.tick()
			case <-s.stopCh:
				return
			}
		}
	}()
}

// Stop 停止调度。
func (s *Scheduler) Stop() {
	s.once.Do(func() { close(s.stopCh) })
}

func (s *Scheduler) tick() {
	if s.notifier == nil {
		return
	}
	// 免打扰或通知关闭时不消费提醒，恢复后下一轮补发，避免提醒永久丢失。
	if s.notifier.NotificationsSuppressed() {
		return
	}
	s.fireTaskReminders()
	s.fireOverdueReminders()
	s.fireDailyDigest()
	s.fireHabitReminders()
}

// fireOverdueReminders 每天对逾期任务提醒一次。
func (s *Scheduler) fireOverdueReminders() {
	if !s.settings.Bool("notifications.overdue") {
		return
	}
	today := util.Today()
	key := "overdue:" + today
	if s.getState(key) == "1" {
		return
	}
	var count int
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id=''
		AND status='todo' AND due_date <> '' AND due_date < ?`, today).Scan(&count); err != nil {
		return
	}
	if count > 0 {
		body := platform.Tr(s.notifier.Language(), "reminderTitle")
		if !s.settings.Bool("notifications.hideContent") {
			body = body + " · " + itoa(count)
		}
		s.notifier.Notify(platform.Tr(s.notifier.Language(), "notifyTitle"), body)
	}
	s.setState(key, "1")
}

// fireTaskReminders 触发到期的任务提醒，并标记已发送。
func (s *Scheduler) fireTaskReminders() {
	now := db.Now()
	rows, err := s.db.SQL.Query(`SELECT r.id, r.task_id, t.title
		FROM reminders r JOIN tasks t ON t.id = r.task_id
		WHERE r.sent = 0 AND r.deleted_at = '' AND r.remind_at <= ?
		  AND t.deleted_at = '' AND t.status = 'todo' AND t.parent_id = ''
		ORDER BY r.remind_at LIMIT 10`, now)
	if err != nil {
		return
	}
	type item struct{ id, taskID, title string }
	items := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.taskID, &it.title); err != nil {
			rows.Close()
			return
		}
		items = append(items, it)
	}
	rows.Close()
	for _, it := range items {
		if _, err := s.db.SQL.Exec(`UPDATE reminders SET sent = 1, updated_at = ? WHERE id = ?`, db.Now(), it.id); err != nil {
			continue
		}
		s.recordReminder(it.id)
		s.notifier.Notify(platform.Tr(s.notifier.Language(), "reminderTitle"), it.title)
		s.hub.Emit(core.EventReminderFired, map[string]string{"taskId": it.taskID, "title": it.title})
		if repeat := s.settings.Int("notifications.repeatIntervalMinutes"); repeat > 0 {
			next := time.Now().Add(time.Duration(repeat) * time.Minute).UTC().Format(time.RFC3339)
			newID := uuid.NewString()
			_, _ = s.db.SQL.Exec(`INSERT INTO reminders(id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, version)
				VALUES(?, ?, ?, -1, 0, ?, ?, 1)`, newID, it.taskID, next, db.Now(), db.Now())
			s.recordReminder(newID)
		}
		s.hub.TasksChanged()
	}
}

// fireDailyDigest 在设定时间发送今日待办摘要（每天一次）。
func (s *Scheduler) fireDailyDigest() {
	if !s.settings.Bool("notifications.dailyDigest") {
		return
	}
	digestTime, _ := s.settings.Get("notifications.dailyDigestTime")
	if !clockReached(time.Now(), digestTime) {
		return
	}
	today := util.Today()
	key := "digest:" + today
	if s.getState(key) == "1" {
		return
	}
	var count int
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo'
		AND due_date <> '' AND due_date <= ?`, today).Scan(&count); err != nil {
		return
	}
	if count > 0 {
		body := platform.Tr(s.notifier.Language(), "dailyTitle")
		if !s.settings.Bool("notifications.hideContent") {
			body = body + " · " + itoa(count)
		}
		s.notifier.Notify(platform.Tr(s.notifier.Language(), "notifyTitle"), body)
	}
	s.setState(key, "1")
}

// fireHabitReminders 在习惯设定的时间提醒当天未打卡的习惯。
func (s *Scheduler) fireHabitReminders() {
	if !s.settings.Bool("notifications.habitReminder") {
		return
	}
	now := time.Now()
	date := now.Format(util.DateLayout)
	rows, err := s.db.SQL.Query(`SELECT h.id, h.name, h.reminder_time FROM habits h
		WHERE h.deleted_at = '' AND h.archived = 0 AND h.reminder_time <> ''`)
	if err != nil {
		return
	}
	type habit struct{ id, name, clock string }
	list := []habit{}
	for rows.Next() {
		var h habit
		if err := rows.Scan(&h.id, &h.name, &h.clock); err != nil {
			rows.Close()
			return
		}
		list = append(list, h)
	}
	rows.Close()
	for _, h := range list {
		if !clockReached(now, h.clock) {
			continue
		}
		key := "habit:" + h.id + ":" + date
		if s.getState(key) == "1" {
			continue
		}
		var count int
		if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM habit_logs WHERE habit_id=? AND date=? AND deleted_at='' AND count>0`,
			h.id, date).Scan(&count); err != nil {
			continue
		}
		if count == 0 {
			s.notifier.Notify(platform.Tr(s.notifier.Language(), "habitTitle"), h.name)
		}
		s.setState(key, "1")
	}
}

// recordReminder 把提醒状态写入 outbox，确保多设备同步“已发送/稍后提醒”变化。
func (s *Scheduler) recordReminder(id string) {
	if s.changes == nil {
		return
	}
	var r model.Reminder
	err := s.db.SQL.QueryRow(`SELECT id, task_id, remind_at, offset_minutes, sent, created_at, updated_at, deleted_at, version
		FROM reminders WHERE id = ?`, id).
		Scan(&r.ID, &r.TaskID, &r.RemindAt, &r.OffsetMinutes, &r.Sent, &r.CreatedAt, &r.UpdatedAt, &r.DeletedAt, &r.Version)
	if err == nil {
		_ = s.changes.Record("reminder", id, "upsert", r)
	}
}

func (s *Scheduler) getState(key string) string {
	var v string
	if err := s.db.SQL.QueryRow(`SELECT value FROM sync_state WHERE key = ?`, key).Scan(&v); err != nil {
		return ""
	}
	return v
}

func (s *Scheduler) setState(key, value string) {
	_, _ = s.db.SQL.Exec(`INSERT INTO sync_state(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
}

func clockReached(now time.Time, clock string) bool {
	if len(clock) != 5 {
		return false
	}
	return now.Format("15:04") >= clock
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
