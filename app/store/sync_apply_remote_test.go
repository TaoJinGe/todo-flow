package store_test

import (
	"encoding/json"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

func TestApplyRemoteOverridesPendingLocal(t *testing.T) {
	f := newFixture(t)
	task, err := f.tasks.Create(model.TaskInput{Title: str("本地标题")}, true)
	if err != nil {
		t.Fatal(err)
	}
	syncDB := store.NewSyncStore(f.database)
	serverPayload, _ := json.Marshal(model.Task{
		ID:        task.ID,
		Title:     "服务端标题",
		Status:    model.StatusTodo,
		ListID:    model.ListInbox,
		UpdatedAt: "2026-12-07T00:00:00Z",
		Version:   2,
	})
	// 普通 Apply 在存在待推送变更时应跳过。
	if err := syncDB.Apply("task", task.ID, serverPayload); err != nil {
		t.Fatal(err)
	}
	unchanged, _ := f.tasks.GetTask(task.ID)
	if unchanged.Title != "本地标题" {
		t.Fatalf("pending local should win for Apply, got %q", unchanged.Title)
	}
	// 冲突采纳必须强制覆盖。
	if err := syncDB.ApplyRemote("task", task.ID, serverPayload); err != nil {
		t.Fatal(err)
	}
	updated, _ := f.tasks.GetTask(task.ID)
	if updated.Title != "服务端标题" {
		t.Fatalf("ApplyRemote should overwrite local, got %q", updated.Title)
	}
}
