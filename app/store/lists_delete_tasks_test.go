package store_test

import (
	"testing"

	"github.com/TaoJinGe/todo-flow/app/model"
)

// 删除清单连带任务：任务进回收站、清单消失，可恢复。
func TestDeleteListWithTasks(t *testing.T) {
	f := newFixture(t)
	list, err := f.lists.Create(model.ListInput{Name: str("待删列")})
	if err != nil {
		t.Fatalf("create list: %v", err)
	}
	for _, title := range []string{"A", "B"} {
		if _, err := f.tasks.Create(model.TaskInput{Title: str(title), ListID: &list.ID}, false); err != nil {
			t.Fatalf("create task: %v", err)
		}
	}
	count, err := f.lists.DeleteWithTasks(list.ID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 tasks deleted, got %d", count)
	}
	lists, err := f.lists.List(false, false)
	if err != nil {
		t.Fatalf("list lists: %v", err)
	}
	for _, item := range lists {
		if item.ID == list.ID {
			t.Fatal("list should be gone")
		}
	}
	active, err := f.tasks.List(model.TaskQuery{IncludeCompleted: true, IncludeSubtasks: true, Limit: 100})
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	for _, task := range active {
		if task.ListID == list.ID {
			t.Fatalf("task %q should be trashed", task.Title)
		}
	}
	trash, err := f.tasks.List(model.TaskQuery{Trash: true, Limit: 100})
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	if len(trash) < 2 {
		t.Fatalf("expected trashed tasks, got %d", len(trash))
	}
}

func strPtr(v string) *string { return &v }
