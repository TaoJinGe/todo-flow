package store_test

import (
	"testing"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/settings"
)

func TestResetAllRestoresDefaultsAndKeepsTasks(t *testing.T) {
	f := newFixture(t)
	if err := f.settings.Set("general.language", "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tasks.Create(model.TaskInput{Title: str("保留任务")}, true); err != nil {
		t.Fatal(err)
	}
	if err := f.settings.ResetAll(); err != nil {
		t.Fatalf("reset all: %v", err)
	}
	value, err := f.settings.Get("general.language")
	if err != nil {
		t.Fatal(err)
	}
	if want := settings.ByKey()["general.language"].Default; value != want {
		t.Fatalf("language = %q, want default %q", value, want)
	}
	tasks, err := f.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("tasks should survive settings reset, got %d", len(tasks))
	}
}
