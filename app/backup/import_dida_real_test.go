package backup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

// TestImportRealDidaBackup 用真实的滴答清单备份验证解析映射。
// 文件通过环境变量 TF_DIDA_CSV 指定，未设置时跳过，因此 CI 不受影响。
// 全程写入临时库，不会碰到正式数据。
func TestImportRealDidaBackup(t *testing.T) {
	path := os.Getenv("TF_DIDA_CSV")
	if path == "" {
		t.Skip("set TF_DIDA_CSV to a real TickTick CSV to run")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("csv not found: %v", err)
	}
	e := setup(t)
	importer := backup.NewTickTickCSVImporter(e.lists, e.tags, e.tasks, e.sections)
	result, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Tasks == 0 {
		t.Fatalf("no tasks imported: %+v", result)
	}
	t.Logf("tasks=%d sections=%d tags=%d skipped=%d errors=%d",
		result.Tasks, result.Sections, result.Tags, result.Skipped, len(result.Errors))
	if len(result.Errors) > 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if result.Sections < 10 {
		t.Fatalf("expected the kanban columns to become sections, got %d", result.Sections)
	}

	tasks, err := e.tasks.List(model.TaskQuery{IncludeCompleted: true, IncludeSubtasks: true, Limit: 5000})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var done, allDay, withSection, withRepeat, subtasks int
	for _, task := range tasks {
		if task.Status == model.StatusDone {
			done++
		}
		if task.AllDay {
			allDay++
		}
		if task.SectionID != "" {
			withSection++
		}
		if task.RepeatRule != "" {
			withRepeat++
		}
		if task.ParentID != "" {
			subtasks++
		}
	}
	t.Logf("total=%d done=%d allDay=%d withSection=%d repeat=%d subtasks=%d",
		len(tasks), done, allDay, withSection, withRepeat, subtasks)
	if done == 0 {
		t.Fatal("expected completed tasks to be imported as done")
	}
	if withSection == 0 {
		t.Fatal("expected Column Name to become a section")
	}
	if withRepeat == 0 {
		t.Fatal("expected FREQ=... to map to a repeat keyword")
	}
	// 全天任务：UTC 16:00 → 本地次日零点，日期不能被算早一天
	for _, task := range tasks {
		if task.Title == "收录产品，参考每天都有新网站上线，监控一批域名，然后主动去这些域名出的新产品去截图之类的收录它们，收录的时候采取以下四原则：" {
			if task.DueDate != "2026-12-11" {
				t.Fatalf("all-day due date should be local 2026-12-11, got %q", task.DueDate)
			}
			if task.CreatedAt == "" {
				t.Fatal("created time missing")
			}
		}
	}
}

// TestExportMatchesTickTick 校验导出格式能被自己再导入一次（往返一致）。
func TestExportMatchesTickTick(t *testing.T) {
	path := os.Getenv("TF_DIDA_CSV")
	if path == "" {
		t.Skip("set TF_DIDA_CSV to a real TickTick CSV to run")
	}
	e := setup(t)
	importer := backup.NewTickTickCSVImporter(e.lists, e.tags, e.tasks, e.sections)
	first, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	exporter := backup.NewExporter(store.NewDumpStore(e.database), e.settings)
	out := filepath.Join(t.TempDir(), "export.csv")
	if _, err := exporter.ToCSV(out); err != nil {
		t.Fatalf("export: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	head := string(raw)
	for _, want := range []string{"Version: 7.2", "Column Name", "projectKind"} {
		if !strings.Contains(head, want) {
			t.Fatalf("export missing %q", want)
		}
	}

	second := setup(t)
	importer2 := backup.NewTickTickCSVImporter(second.lists, second.tags, second.tasks, second.sections)
	result, err := importer2.Import(out, true)
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	t.Logf("first=%d second=%d sections=%d", first.Tasks, result.Tasks, result.Sections)
	if result.Tasks != first.Tasks {
		t.Fatalf("round trip lost tasks: %d -> %d", first.Tasks, result.Tasks)
	}
	if result.Sections != first.Sections {
		t.Fatalf("round trip lost sections: %d -> %d", first.Sections, result.Sections)
	}
}
