package backup_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

type env struct {
	database *db.DB
	tasks    *store.TaskStore
	lists    *store.ListStore
	tags     *store.TagStore
	settings *store.SettingsStore
	habits   *store.HabitStore
	sections *store.SectionStore
	changes  *store.ChangeStore
	dataDir  string
}

func setup(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	changes := store.NewChangeStore(database)
	lists := store.NewListStore(database, changes)
	if err := lists.EnsureBuiltins(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return &env{
		database: database,
		tasks:    store.NewTaskStore(database, changes),
		lists:    lists,
		tags:     store.NewTagStore(database, changes),
		settings: store.NewSettingsStore(database, changes),
		habits:   store.NewHabitStore(database, changes),
		sections: store.NewSectionStore(database, changes),
		changes:  changes,
		dataDir:  dir,
	}
}

func str(v string) *string { return &v }

func TestSnapshotAndRestore(t *testing.T) {
	e := setup(t)
	if _, err := e.tasks.Create(model.TaskInput{Title: str("保留任务")}, true); err != nil {
		t.Fatalf("create: %v", err)
	}
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	snapshot, err := manager.Snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := manager.Verify(snapshot); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if _, err := e.tasks.Create(model.TaskInput{Title: str("恢复后应消失")}, true); err != nil {
		t.Fatalf("create second: %v", err)
	}
	if err := manager.Restore(snapshot); err != nil {
		t.Fatalf("restore: %v", err)
	}
	tasks, err := e.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "保留任务" {
		t.Fatalf("unexpected tasks after restore: %+v", tasks)
	}
	files, err := manager.List()
	if err != nil || len(files) < 2 {
		t.Fatalf("expected pre-restore backup, got %d (%v)", len(files), err)
	}
}

func TestExportImportJSON(t *testing.T) {
	e := setup(t)
	list, _ := e.lists.Create(model.ListInput{Name: str("项目")})
	tag, _ := e.tags.Create(model.TagInput{Name: str("重要")})
	if _, err := e.tasks.Create(model.TaskInput{
		Title: str("导出任务"), Notes: str("说明"), ListID: &list.ID, TagIDs: &[]string{tag.ID},
		Priority: func() *int { v := 5; return &v }(),
	}, true); err != nil {
		t.Fatalf("create: %v", err)
	}
	exporter := backup.NewExporter(store.NewDumpStore(e.database), e.settings)
	path := filepath.Join(e.dataDir, "export.json")
	if _, err := exporter.ToJSON(path); err != nil {
		t.Fatalf("export: %v", err)
	}
	data, err := backup.ParseJSON(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(data.Tasks) != 1 || len(data.Lists) < 2 || len(data.Tags) != 1 {
		t.Fatalf("unexpected export: tasks=%d lists=%d tags=%d", len(data.Tasks), len(data.Lists), len(data.Tags))
	}

	target := setup(t)
	importer := backup.NewImporter(target.database, target.changes, target.settings)
	preview, err := importer.FromJSON(path, false)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Tasks != 1 {
		t.Fatalf("preview tasks=%d", preview.Tasks)
	}
	result, err := importer.FromJSON(path, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Tasks != 1 {
		t.Fatalf("imported tasks=%d", result.Tasks)
	}
	tasks, _ := target.tasks.List(model.TaskQuery{View: "all"})
	if len(tasks) != 1 || tasks[0].Title != "导出任务" {
		t.Fatalf("unexpected imported tasks: %+v", tasks)
	}
	if len(tasks[0].TagIDs) != 1 {
		t.Fatalf("tag relation lost: %+v", tasks[0])
	}
}

func TestICSExportAndImport(t *testing.T) {
	e := setup(t)
	due := "2026-03-05"
	title := "季度复盘"
	notes := "准备材料\n确认参会人"
	if _, err := e.tasks.Create(model.TaskInput{Title: &title, Notes: &notes, DueDate: &due}, true); err != nil {
		t.Fatalf("create: %v", err)
	}
	exporter := backup.NewExporter(store.NewDumpStore(e.database), e.settings)
	path := filepath.Join(e.dataDir, "calendar.ics")
	if _, err := exporter.ToICS(path); err != nil {
		t.Fatalf("export ics: %v", err)
	}
	events, err := backup.ParseICS(path)
	if err != nil {
		t.Fatalf("parse ics: %v", err)
	}
	if len(events) != 1 || events[0].Summary != title || events[0].Date != due || !events[0].AllDay {
		t.Fatalf("unexpected events: %+v", events)
	}
	target := setup(t)
	importer := backup.NewICSImporter(target.lists, target.tasks)
	result, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("import ics: %v", err)
	}
	if result.Tasks != 1 || result.Lists != 1 {
		t.Fatalf("unexpected import result: %+v", result)
	}
	tasks, _ := target.tasks.List(model.TaskQuery{View: "all"})
	if len(tasks) != 1 || tasks[0].Title != title || tasks[0].DueDate != due {
		t.Fatalf("unexpected imported task: %+v", tasks)
	}
}

func TestTickTickCSVImport(t *testing.T) {
	// 备份里的时间戳带 +0800 偏移，导入会换算成本地时间；固定时区后断言才与机器时区无关。
	oldLocal := time.Local
	time.Local = time.FixedZone("CST", 8*3600)
	t.Cleanup(func() { time.Local = oldLocal })
	csvPath := filepath.Join(t.TempDir(), "ticktick.csv")
	content := "\uFEFFDate: 2026-01-01\nVersion: 1\n\"Folder Name\",\"List Name\",\"Title\",\"Content\",\"Is Checked\",\"Priority\",\"Due Date\",\"Is All Day\",\"Tags\",\"taskId\",\"parentId\"\n\"工作\",\"项目 A\",\"写方案\",\"说明\",\"false\",\"5\",\"2026-01-10T09:00:00+0800\",\"false\",\"重要,计划\",\"t1\",\"\"\n\"工作\",\"项目 A\",\"子任务一\",\"\",\"true\",\"0\",\"\",\"false\",\"\",\"t2\",\"t1\"\n"
	if err := os.WriteFile(csvPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	rows, err := backup.ParseTickTickCSV(csvPath)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows=%d", len(rows))
	}
	e := setup(t)
	importer := backup.NewTickTickCSVImporter(e.lists, e.tags, e.tasks, e.sections)
	result, err := importer.Import(csvPath, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Tasks != 2 || result.Lists < 1 {
		t.Fatalf("unexpected result: %+v", result)
	}
	tasks, _ := e.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true, IncludeSubtasks: true})
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	var parentID string
	for _, task := range tasks {
		if task.Title == "写方案" {
			if task.Priority != 5 || task.DueDate != "2026-01-10" || task.DueTime != "09:00" {
				t.Fatalf("unexpected task fields: %+v", task)
			}
			parentID = task.ID
		}
	}
	if parentID == "" {
		t.Fatal("parent task missing")
	}
	for _, task := range tasks {
		if task.Title == "子任务一" && task.ParentID != parentID {
			t.Fatalf("subtask parent not linked: %+v", task)
		}
	}
}
