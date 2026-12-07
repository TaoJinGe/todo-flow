package db_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/db"
)

func TestIntegrityCheckDetectsOrphans(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "integrity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	result, err := database.IntegrityCheck()
	if err != nil {
		t.Fatal(err)
	}
	if result != "ok" {
		t.Fatalf("fresh database should be ok, got %q", result)
	}
	if _, err := database.SQL.Exec(`INSERT INTO task_tags(task_id, tag_id) VALUES('missing-task', 'missing-tag')`); err != nil {
		t.Fatal(err)
	}
	result, err = database.IntegrityCheck()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "孤儿数据") || !strings.Contains(result, "任务标签指向不存在的任务") {
		t.Fatalf("expected orphan report, got %q", result)
	}
}
