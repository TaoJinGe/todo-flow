package store_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

type fixture struct {
	database *db.DB
	changes  *store.ChangeStore
	tasks    *store.TaskStore
	lists    *store.ListStore
	tags     *store.TagStore
	settings *store.SettingsStore
	habits   *store.HabitStore
	focus    *store.FocusStore
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	changes := store.NewChangeStore(database)
	lists := store.NewListStore(database, changes)
	if err := lists.EnsureBuiltins(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return &fixture{
		database: database,
		changes:  changes,
		tasks:    store.NewTaskStore(database, changes),
		lists:    lists,
		tags:     store.NewTagStore(database, changes),
		settings: store.NewSettingsStore(database, changes),
		habits:   store.NewHabitStore(database, changes),
		focus:    store.NewFocusStore(database, changes),
	}
}

func str(v string) *string { return &v }
func num(v int) *int       { return &v }

func TestTaskCreateAndQuery(t *testing.T) {
	f := newFixture(t)
	created, err := f.tasks.Create(model.TaskInput{
		Title:    str("写周报"),
		Priority: num(model.PriorityHigh),
		DueDate:  str("2026-01-05"),
	}, true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" || created.ListID != model.ListInbox {
		t.Fatalf("unexpected task: %+v", created)
	}
	tasks, err := f.tasks.List(model.TaskQuery{View: "today", Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "写周报" {
		t.Fatalf("query returned %d tasks", len(tasks))
	}
	counts, err := f.tasks.Counts()
	if err != nil {
		t.Fatalf("counts: %v", err)
	}
	if counts["all"] != 1 || counts["inbox"] != 1 {
		t.Fatalf("unexpected counts: %+v", counts)
	}
}

func TestCompleteRepeatGeneratesNext(t *testing.T) {
	f := newFixture(t)
	created, err := f.tasks.Create(model.TaskInput{
		Title:      str("每日站会"),
		DueDate:    str("2026-01-05"),
		RepeatRule: str(`{"freq":"daily","interval":1}`),
	}, true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := f.tasks.SetStatus(created.ID, true); err != nil {
		t.Fatalf("complete: %v", err)
	}
	next, err := f.tasks.List(model.TaskQuery{View: "all", Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(next) != 1 {
		t.Fatalf("expected one next occurrence, got %d", len(next))
	}
	if next[0].DueDate != "2026-01-06" || next[0].Status != model.StatusTodo {
		t.Fatalf("unexpected next occurrence: %+v", next[0])
	}
}

func TestDeleteRestoreTrash(t *testing.T) {
	f := newFixture(t)
	created, _ := f.tasks.Create(model.TaskInput{Title: str("临时任务")}, true)
	if err := f.tasks.Delete(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	trash, err := f.tasks.TrashList()
	if err != nil || len(trash) != 1 {
		t.Fatalf("trash: %v len=%d", err, len(trash))
	}
	if err := f.tasks.Restore(created.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	trash, _ = f.tasks.TrashList()
	if len(trash) != 0 {
		t.Fatal("trash should be empty after restore")
	}
}

func TestTagsAndFilter(t *testing.T) {
	f := newFixture(t)
	tag, err := f.tags.Create(model.TagInput{Name: str("工作")})
	if err != nil {
		t.Fatalf("tag: %v", err)
	}
	created, err := f.tasks.Create(model.TaskInput{Title: str("带标签的任务"), TagIDs: &[]string{tag.ID}}, true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	tasks, err := f.tasks.List(model.TaskQuery{View: "all", TagIDs: []string{tag.ID}})
	if err != nil {
		t.Fatalf("list by tag: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 tagged task, got %d", len(tasks))
	}
	if len(tasks[0].Tags) != 1 || tasks[0].Tags[0].Name != "工作" {
		t.Fatalf("tags not decorated: %+v", tasks[0].Tags)
	}
	if err := f.tasks.Delete(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestSettingsValidationAndRollback(t *testing.T) {
	f := newFixture(t)
	if err := f.settings.SetMany(map[string]string{"appearance.theme": "dark"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	value, err := f.settings.Get("appearance.theme")
	if err != nil || value != "dark" {
		t.Fatalf("get: %v %s", err, value)
	}
	if err := f.settings.Set("appearance.theme", "rainbow"); err != nil {
		t.Fatalf("theme accepts string: %v", err)
	}
	if err := f.settings.Set("general.startAtLogin", "perhaps"); err == nil {
		t.Fatal("expected validation error for boolean setting")
	}
	if err := f.settings.Set("unknown.key", "x"); err == nil {
		t.Fatal("expected unknown key error")
	}
	if err := f.settings.Reset([]string{"appearance.theme"}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	value, _ = f.settings.Get("appearance.theme")
	if value != "system" {
		t.Fatalf("expected default, got %s", value)
	}
}

func TestSubtaskProgress(t *testing.T) {
	f := newFixture(t)
	parent, _ := f.tasks.Create(model.TaskInput{Title: str("父任务")}, true)
	child, err := f.tasks.Create(model.TaskInput{Title: str("子任务"), ParentID: &parent.ID}, true)
	if err != nil {
		t.Fatalf("subtask: %v", err)
	}
	if _, err := f.tasks.SetStatus(child.ID, true); err != nil {
		t.Fatalf("complete subtask: %v", err)
	}
	detail, err := f.tasks.GetDetail(parent.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if len(detail.Subtasks) != 1 || detail.Task.SubtaskTotal != 1 || detail.Task.SubtaskDone != 1 {
		t.Fatalf("unexpected progress: %+v", detail.Task)
	}
}

func TestOutboxRecordsChanges(t *testing.T) {
	f := newFixture(t)
	created, _ := f.tasks.Create(model.TaskInput{Title: str("记录变更")}, true)
	changes, err := f.changes.Pending(10)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(changes) != 1 || changes[0].Entity != "task" || changes[0].EntityID != created.ID {
		t.Fatalf("unexpected outbox: %+v", changes)
	}
}

func TestPurgeTaskWritesHardTombstone(t *testing.T) {
	f := newFixture(t)
	created, _ := f.tasks.Create(model.TaskInput{Title: str("永久删除")}, true)
	original := created.UpdatedAt
	if err := f.tasks.Delete(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := f.tasks.PurgeTask(created.ID); err != nil {
		t.Fatalf("purge: %v", err)
	}
	if _, err := f.tasks.GetTask(created.ID); err == nil {
		t.Fatal("task should be gone after purge")
	}
	changes, err := f.changes.Pending(20)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	foundHard := false
	for _, change := range changes {
		if change.Entity == "task" && change.Op == "delete" {
			var payload map[string]any
			if err := json.Unmarshal([]byte(change.Payload), &payload); err == nil {
				if hard, _ := payload["hard"].(bool); hard {
					foundHard = true
					updatedAt, _ := payload["updatedAt"].(string)
					deletedAt, _ := payload["deletedAt"].(string)
					if updatedAt == "" || updatedAt < original {
						t.Fatalf("tombstone updatedAt must be refreshed, got %q (original %q)", updatedAt, original)
					}
					if updatedAt != deletedAt {
						t.Fatalf("tombstone updatedAt/deletedAt mismatch: %q vs %q", updatedAt, deletedAt)
					}
				}
			}
		}
	}
	if !foundHard {
		t.Fatal("purge did not write hard tombstone")
	}
}

func TestAttachmentLifecycle(t *testing.T) {
	f := newFixture(t)
	task, _ := f.tasks.Create(model.TaskInput{Title: str("带附件任务")}, true)
	attachment, err := f.tasks.AddAttachment(task.ID, "note.txt", "/tmp/note.txt", "text/plain", 12)
	if err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	loaded, err := f.tasks.GetAttachment(attachment.ID)
	if err != nil || loaded.Name != "note.txt" || loaded.Size != 12 {
		t.Fatalf("get attachment: %v %+v", err, loaded)
	}
	list, err := f.tasks.ListAttachments(task.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list attachments: %v %d", err, len(list))
	}
	if err := f.tasks.DeleteAttachment(attachment.ID); err != nil {
		t.Fatalf("delete attachment: %v", err)
	}
	if _, err := f.tasks.GetAttachment(attachment.ID); err == nil {
		t.Fatal("attachment should be gone")
	}
	changes, _ := f.changes.Pending(50)
	found := false
	for _, change := range changes {
		if change.Entity == "attachment" && change.EntityID == attachment.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("attachment change not recorded")
	}
}

func TestListDeleteMovesTasksToInbox(t *testing.T) {
	f := newFixture(t)
	list, err := f.lists.Create(model.ListInput{Name: str("项目 A")})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	task, _ := f.tasks.Create(model.TaskInput{Title: str("任务"), ListID: &list.ID}, true)
	if err := f.lists.Delete(list.ID); err != nil {
		t.Fatalf("delete list: %v", err)
	}
	moved, err := f.tasks.GetTask(task.ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if moved.ListID != model.ListInbox {
		t.Fatalf("task not moved, list=%s", moved.ListID)
	}
}

func TestListDeleteMovesTrashedTasksToInbox(t *testing.T) {
	f := newFixture(t)
	name := "回收站清单"
	list, err := f.lists.Create(model.ListInput{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	title := "已进回收站"
	task, err := f.tasks.Create(model.TaskInput{Title: &title, ListID: &list.ID}, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Delete(task.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.lists.Delete(list.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Restore(task.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
	restored, err := f.tasks.GetTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.ListID != model.ListInbox {
		t.Fatalf("trashed task should move to inbox, got %q", restored.ListID)
	}
}

func TestDuplicateRecordsSubtasksAndReminders(t *testing.T) {
	f := newFixture(t)
	parent, err := f.tasks.Create(model.TaskInput{Title: str("父任务")}, true)
	if err != nil {
		t.Fatal(err)
	}
	childTitle := "子任务"
	if _, err := f.tasks.Create(model.TaskInput{Title: &childTitle, ParentID: &parent.ID}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tasks.AddReminder(parent.ID, 0, "2026-12-07T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tasks.Duplicate(parent.ID); err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	changes, err := f.changes.Pending(100)
	if err != nil {
		t.Fatal(err)
	}
	tasks, reminders := 0, 0
	for _, change := range changes {
		switch change.Entity {
		case "task":
			tasks++
		case "reminder":
			reminders++
		}
	}
	if tasks < 2 || reminders < 1 {
		t.Fatalf("duplicate should record child task and reminder changes, got tasks=%d reminders=%d", tasks, reminders)
	}
}

func TestUpdatedAtAdvancesWithinSameSecond(t *testing.T) {
	f := newFixture(t)
	created, err := f.tasks.Create(model.TaskInput{Title: str("时间戳精度")}, true)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := f.tasks.Update(model.TaskInput{ID: created.ID, Title: str("时间戳精度2")})
	if err != nil {
		t.Fatal(err)
	}
	if updated.UpdatedAt <= created.UpdatedAt {
		t.Fatalf("updatedAt should advance, got %q -> %q", created.UpdatedAt, updated.UpdatedAt)
	}
}

func TestPurgeParentRemovesSubtasks(t *testing.T) {
	f := newFixture(t)
	parent, err := f.tasks.Create(model.TaskInput{Title: str("父任务")}, true)
	if err != nil {
		t.Fatal(err)
	}
	childTitle := "子任务"
	child, err := f.tasks.Create(model.TaskInput{Title: &childTitle, ParentID: &parent.ID}, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.Delete(parent.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.tasks.PurgeTask(parent.ID); err != nil {
		t.Fatalf("purge: %v", err)
	}
	if _, err := f.tasks.GetTask(child.ID); err == nil {
		t.Fatal("subtask should be purged with parent")
	}
}

func TestBulkDeleteAndRestore(t *testing.T) {
	f := newFixture(t)
	ids := []string{}
	for i := 0; i < 3; i++ {
		task, err := f.tasks.Create(model.TaskInput{Title: str("批量删除")}, true)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	if err := f.tasks.DeleteMany(ids[:2]); err != nil {
		t.Fatalf("delete many: %v", err)
	}
	trash, err := f.tasks.TrashList()
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 2 {
		t.Fatalf("expected 2 trashed tasks, got %d", len(trash))
	}
	if err := f.tasks.RestoreMany(ids[:2]); err != nil {
		t.Fatalf("restore many: %v", err)
	}
	active, err := f.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 3 {
		t.Fatalf("expected 3 active tasks after restore, got %d", len(active))
	}
}
