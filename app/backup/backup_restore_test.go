package backup_test

import (
	"encoding/json"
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

func TestRestoreKeepsCurrentSyncIdentity(t *testing.T) {
	e := setup(t)
	if err := e.settings.SetMany(map[string]string{
		"sync.enabled": "true", "sync.serverURL": "https://current.example", "sync.email": "current@example.com",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.database.SQL.Exec(`INSERT INTO sync_state(key,value) VALUES('device_id','current-device')
		ON CONFLICT(key) DO UPDATE SET value='current-device'`); err != nil {
		t.Fatal(err)
	}
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	snapshot, err := manager.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	// 模拟当前会话已切换到另一个账号/设备。
	if err := e.settings.SetMany(map[string]string{
		"sync.enabled": "true", "sync.serverURL": "https://other.example", "sync.email": "other@example.com",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.database.SQL.Exec(`UPDATE sync_state SET value='other-device' WHERE key='device_id'`); err != nil {
		t.Fatal(err)
	}
	if err := manager.Restore(snapshot); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if value, _ := e.settings.Get("sync.serverURL"); value != "https://other.example" {
		t.Fatalf("current sync server should be preserved, got %q", value)
	}
	if value, _ := e.settings.Get("sync.email"); value != "other@example.com" {
		t.Fatalf("current sync email should be preserved, got %q", value)
	}
	var device string
	_ = e.database.SQL.QueryRow(`SELECT value FROM sync_state WHERE key='device_id'`).Scan(&device)
	if device != "other-device" {
		t.Fatalf("current device should be preserved, got %q", device)
	}
}

func TestRestoreDisablesSyncWhenLoggedOut(t *testing.T) {
	e := setup(t)
	manager := backup.NewManager(e.database, e.settings, e.dataDir)
	snapshot, err := manager.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.database.SQL.Exec(`INSERT INTO sync_state(key,value) VALUES('device_id','stale-device')
		ON CONFLICT(key) DO UPDATE SET value='stale-device'`); err != nil {
		t.Fatal(err)
	}
	if err := e.settings.Set("sync.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.database.SQL.Exec(`DELETE FROM sync_state WHERE key='device_id'`); err != nil {
		t.Fatal(err)
	}
	if err := manager.Restore(snapshot); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if value, _ := e.settings.Get("sync.enabled"); value != "false" {
		t.Fatalf("sync should be disabled when logged out, got %q", value)
	}
	var count int
	_ = e.database.SQL.QueryRow(`SELECT COUNT(*) FROM sync_state WHERE key='device_id'`).Scan(&count)
	if count != 0 {
		t.Fatal("stale device_id should be removed")
	}
}

func TestJSONImportSkipsOrphansAndRecordsSettings(t *testing.T) {
	e := setup(t)
	habit, err := e.habits.Create(model.Habit{Name: "导入习惯"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.habits.Log(habit.ID, "2026-12-07", 1, ""); err != nil {
		t.Fatal(err)
	}
	data := backup.ExportData{
		Version: 1,
		Habits:  []model.Habit{habit},
		HabitLogs: []model.HabitLog{{
			ID: "other-id", HabitID: habit.ID, Date: "2026-12-07", Count: 1,
		}},
		Reminders: []model.Reminder{{
			ID: "orphan-reminder", TaskID: "missing-task", RemindAt: "2026-12-07T10:00:00Z",
		}},
		Settings: map[string]string{"general.language": "en"},
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "import.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	importer := backup.NewImporter(e.database, e.changes, e.settings)
	result, err := importer.FromJSON(path, true)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Logs != 0 || result.Skipped < 2 {
		t.Fatalf("expected duplicate log and orphan reminder skipped, got %+v", result)
	}
	var reminders int
	_ = e.database.SQL.QueryRow(`SELECT COUNT(*) FROM reminders WHERE id='orphan-reminder'`).Scan(&reminders)
	if reminders != 0 {
		t.Fatal("orphan reminder should not be imported")
	}
	var settingChanges int
	_ = e.database.SQL.QueryRow(`SELECT COUNT(*) FROM changes WHERE entity='setting' AND entity_id='general.language'`).Scan(&settingChanges)
	if settingChanges == 0 {
		t.Fatal("imported synced setting should be written to outbox")
	}
}
