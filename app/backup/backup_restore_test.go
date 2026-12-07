package backup_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/backup"
	"github.com/TaoJinGe/todo-flow/app/model"
)

func TestBackupListIgnoresForeignDB(t *testing.T) {
	e := setup(t)
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	foreign := filepath.Join(manager.Dir(), "other-app.db")
	if err := os.MkdirAll(manager.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("not a backup"), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := manager.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, file := range files {
		if file.Name == "other-app.db" {
			t.Fatal("foreign database should not be listed as a backup")
		}
	}
}

func TestRestoreRejectsCurrentAndForeignFiles(t *testing.T) {
	e := setup(t)
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	if err := manager.Restore(e.database.Path); err == nil {
		t.Fatal("restoring current database must be rejected")
	}
	foreign := filepath.Join(manager.Dir(), "todoflow-fake.db")
	if err := os.MkdirAll(manager.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Restore(foreign); err == nil {
		t.Fatal("restoring a non-verified file must be rejected")
	}
}

func TestRestoreResetsOutboxAndCursor(t *testing.T) {
	e := setup(t)
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	snapshot, err := manager.Snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if _, err := e.tasks.Create(model.TaskInput{Title: str("恢复前的未同步任务")}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.database.SQL.Exec(`INSERT INTO sync_state(key, value) VALUES('sync_cursor', '42')
		ON CONFLICT(key) DO UPDATE SET value='42'`); err != nil {
		t.Fatal(err)
	}
	if err := manager.Restore(snapshot); err != nil {
		t.Fatalf("restore: %v", err)
	}
	var changes int
	if err := e.database.SQL.QueryRow(`SELECT COUNT(*) FROM changes`).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	if changes != 0 {
		t.Fatalf("outbox should be cleared after restore, got %d", changes)
	}
	var cursor string
	if err := e.database.SQL.QueryRow(`SELECT value FROM sync_state WHERE key='sync_cursor'`).Scan(&cursor); err != nil {
		t.Fatal(err)
	}
	if cursor != "0" {
		t.Fatalf("cursor should reset to 0, got %s", cursor)
	}
}

func TestICSImportSkipsPreviouslyImportedUID(t *testing.T) {
	e := setup(t)
	path := filepath.Join(t.TempDir(), "events.ics")
	content := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:dedupe-event-1\r\nSUMMARY:去重事件\r\nDTSTART:20261210T090000\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	importer := backup.NewICSImporter(e.lists, e.tasks)
	first, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("first import: %v", err)
	}
	if first.Tasks != 1 || first.Skipped != 0 {
		t.Fatalf("unexpected first result: %+v", first)
	}
	second, err := importer.Import(path, true)
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if second.Tasks != 0 || second.Skipped != 1 {
		t.Fatalf("expected duplicate skip, got %+v", second)
	}
	tasks, err := e.tasks.List(model.TaskQuery{View: "all", IncludeCompleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one task after duplicate import, got %d", len(tasks))
	}
}
