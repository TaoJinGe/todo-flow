package backup_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/model"
)

func TestApplyWithRollback(t *testing.T) {
	e := setup(t)
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	result, err := backup.ApplyWithRollback(manager, func() (backup.ImportResult, error) {
		if _, err := e.tasks.Create(model.TaskInput{Title: str("应被回滚")}, false); err != nil {
			return backup.ImportResult{}, err
		}
		return backup.ImportResult{Tasks: 1, Errors: []string{"模拟第二条失败"}}, nil
	})
	if err == nil {
		t.Fatal("expected import failure")
	}
	if !result.RolledBack {
		t.Fatal("result should be marked rolled back")
	}
	tasks, err := e.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("rollback should remove imported tasks, got %d", len(tasks))
	}
}

func TestCSVImportSkipsDuplicateTitleAndDue(t *testing.T) {
	e := setup(t)
	csv := "Folder Name,List Name,Title,Priority,Due Date,Content,Tags,Is Checked\n" +
		"Inbox,重复清单,重复任务,5,2026-12-10,,,\n" +
		"Inbox,重复清单,重复任务,5,2026-12-10,,,\n"
	path := filepath.Join(t.TempDir(), "ticktick.csv")
	if err := os.WriteFile(path, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	importer := backup.NewTickTickCSVImporter(e.lists, e.tags, e.tasks, e.sections)
	result, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Tasks != 1 || result.Skipped != 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	tasks, err := e.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(tasks))
	}
	fmt.Printf("imported=%d skipped=%d\n", result.Tasks, result.Skipped)
}
