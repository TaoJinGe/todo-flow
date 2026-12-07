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
