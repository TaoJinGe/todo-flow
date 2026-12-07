package store_test

import (
	"testing"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

func TestTaskSectionsGroupAndDelete(t *testing.T) {
	f := newFixture(t)
	sections := store.NewSectionStore(f.database, f.changes)
	first, err := sections.Create(model.ListInbox, "本月")
	if err != nil {
		t.Fatalf("create section: %v", err)
	}
	second, err := sections.Create(model.ListInbox, "下月")
	if err != nil {
		t.Fatalf("create second section: %v", err)
	}
	title := "分组任务"
	sectionID := first.ID
	if _, err := f.tasks.Create(model.TaskInput{Title: &title, SectionID: &sectionID}, true); err != nil {
		t.Fatal(err)
	}
	groups, err := f.tasks.Groups(model.TaskQuery{View: "inbox", ListID: model.ListInbox, GroupBy: "section"})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 3 {
		t.Fatalf("groups = %d, want 3 (ungrouped + 2 sections)", len(groups))
	}
	found := false
	for _, group := range groups {
		if group.Key == first.ID && group.Count == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("created task not in its section: %+v", groups)
	}
	if _, err := sections.Rename(second.ID, "稍后"); err != nil {
		t.Fatal(err)
	}
	if err := sections.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	tasks, err := f.tasks.List(model.TaskQuery{View: "inbox", ListID: model.ListInbox})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].SectionID != "" {
		t.Fatalf("task should move to ungrouped after section delete: %+v", tasks)
	}
}
