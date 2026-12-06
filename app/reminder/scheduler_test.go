package reminder

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

type fakeNotifier struct {
	titles     []string
	bodies     []string
	suppressed bool
}

func (f *fakeNotifier) Notify(title, body string) {
	f.titles = append(f.titles, title)
	f.bodies = append(f.bodies, body)
}

func (f *fakeNotifier) Language() string { return "zh-CN" }

func (f *fakeNotifier) NotificationsSuppressed() bool { return f.suppressed }

type env struct {
	db       *db.DB
	settings *store.SettingsStore
	tasks    *store.TaskStore
	habits   *store.HabitStore
	changes  *store.ChangeStore
}

func setup(t *testing.T) *env {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "reminder.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	changes := store.NewChangeStore(database)
	return &env{
		db:       database,
		settings: store.NewSettingsStore(database, changes),
		tasks:    store.NewTaskStore(database, changes),
		habits:   store.NewHabitStore(database, changes),
		changes:  changes,
	}
}

func TaskInput(title string) model.TaskInput {
	return model.TaskInput{Title: &title}
}

func TestFireTaskReminderMarksSent(t *testing.T) {
	e := setup(t)
	hub := core.NewHub()
	task, err := e.tasks.Create(TaskInput("提醒任务"), true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	if _, err := e.tasks.AddReminder(task.ID, -1, past); err != nil {
		t.Fatalf("add reminder: %v", err)
	}
	fake := &fakeNotifier{}
	s := New(e.db, fake, e.settings, e.changes, hub)
	s.tick()
	if len(fake.titles) != 1 {
		t.Fatalf("expected one notification, got %d", len(fake.titles))
	}
	if fake.bodies[0] != "提醒任务" {
		t.Fatalf("unexpected body: %s", fake.bodies[0])
	}
	var sent int
	if err := e.db.SQL.QueryRow(`SELECT sent FROM reminders WHERE task_id = ?`, task.ID).Scan(&sent); err != nil {
		t.Fatalf("query: %v", err)
	}
	if sent != 1 {
		t.Fatalf("reminder not marked sent")
	}
	// 再次 tick 不应重复提醒。
	s.tick()
	if len(fake.titles) != 1 {
		t.Fatalf("duplicate notification fired")
	}
}

func TestReminderDeferredWhileSuppressed(t *testing.T) {
	e := setup(t)
	task, err := e.tasks.Create(TaskInput("免打扰提醒"), true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	if _, err := e.tasks.AddReminder(task.ID, -1, past); err != nil {
		t.Fatalf("add reminder: %v", err)
	}
	fake := &fakeNotifier{suppressed: true}
	s := New(e.db, fake, e.settings, e.changes, core.NewHub())
	s.tick()
	if len(fake.titles) != 0 {
		t.Fatalf("suppressed notification should not fire")
	}
	var sent int
	_ = e.db.SQL.QueryRow(`SELECT sent FROM reminders WHERE task_id = ?`, task.ID).Scan(&sent)
	if sent != 0 {
		t.Fatalf("reminder should stay pending while suppressed, got sent=%d", sent)
	}
	fake.suppressed = false
	s.tick()
	if len(fake.titles) != 1 {
		t.Fatalf("expected deferred reminder after un-suppress, got %d", len(fake.titles))
	}
	_ = e.db.SQL.QueryRow(`SELECT sent FROM reminders WHERE task_id = ?`, task.ID).Scan(&sent)
	if sent != 1 {
		t.Fatalf("reminder should be sent after un-suppress")
	}
}

func TestRepeatReminderCreatesNext(t *testing.T) {
	e := setup(t)
	if err := e.settings.Set("notifications.repeatIntervalMinutes", "5"); err != nil {
		t.Fatalf("setting: %v", err)
	}
	task, _ := e.tasks.Create(TaskInput("重复提醒"), true)
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	if _, err := e.tasks.AddReminder(task.ID, -1, past); err != nil {
		t.Fatalf("add reminder: %v", err)
	}
	fake := &fakeNotifier{}
	s := New(e.db, fake, e.settings, e.changes, core.NewHub())
	s.tick()
	var pending int
	if err := e.db.SQL.QueryRow(`SELECT COUNT(*) FROM reminders WHERE task_id = ? AND sent = 0`, task.ID).Scan(&pending); err != nil {
		t.Fatalf("query: %v", err)
	}
	if pending != 1 {
		t.Fatalf("expected one pending repeat reminder, got %d", pending)
	}
}

func TestDailyDigestOnce(t *testing.T) {
	e := setup(t)
	_ = e.settings.Set("notifications.dailyDigest", "true")
	_ = e.settings.Set("notifications.dailyDigestTime", "00:00")
	yesterday := util.AddDays(util.Today(), -1)
	due := yesterday
	_, _ = e.tasks.Create(model.TaskInput{Title: str("逾期任务"), DueDate: &due}, true)
	fake := &fakeNotifier{}
	s := New(e.db, fake, e.settings, e.changes, core.NewHub())
	s.tick()
	before := len(fake.titles)
	s.tick()
	if len(fake.titles) != before {
		t.Fatal("daily digest fired twice")
	}
	if before < 1 {
		t.Fatal("daily digest did not fire")
	}
}

func TestHabitReminderOnce(t *testing.T) {
	e := setup(t)
	if _, err := e.habits.Create(model.Habit{Name: "喝水", ReminderTime: "00:00"}); err != nil {
		t.Fatalf("habit: %v", err)
	}
	fake := &fakeNotifier{}
	s := New(e.db, fake, e.settings, e.changes, core.NewHub())
	s.tick()
	if len(fake.bodies) != 1 || fake.bodies[0] != "喝水" {
		t.Fatalf("unexpected habit notifications: %+v", fake.bodies)
	}
	s.tick()
	if len(fake.titles) != 1 {
		t.Fatal("habit reminder fired twice")
	}
}

func str(v string) *string { return &v }
