package store_test

import (
	"encoding/json"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
)

func TestSyncSettingRejectsLocalAndUnknownKeys(t *testing.T) {
	f := newFixture(t)
	syncDB := store.NewSyncStore(f.database)
	cases := []string{
		`{"key":"data.backupDir","value":"\\\\attacker\\share"}`,
		`{"key":"sync.serverURL","value":"http://attacker.example"}`,
		`{"key":"unknown.key","value":"x"}`,
		`{"key":"general.language","value":"not-a-language"}`,
	}
	for _, payload := range cases {
		if err := syncDB.Apply("setting", "", json.RawMessage(payload)); err != nil {
			t.Fatalf("apply %s: %v", payload, err)
		}
	}
	if value, _ := f.settings.Get("data.backupDir"); value != "" {
		t.Fatalf("local setting was overwritten: %q", value)
	}
	if value, _ := f.settings.Get("sync.serverURL"); value != "" {
		t.Fatalf("server URL was overwritten: %q", value)
	}
}

func TestSyncSettingAppliesSyncedKey(t *testing.T) {
	f := newFixture(t)
	syncDB := store.NewSyncStore(f.database)
	payload := json.RawMessage(`{"key":"general.language","value":"en"}`)
	if err := syncDB.Apply("setting", "", payload); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if value, _ := f.settings.Get("general.language"); value != "en" {
		t.Fatalf("synced setting not applied: %q", value)
	}
}

func TestSyncHabitLogMergesByHabitAndDate(t *testing.T) {
	f := newFixture(t)
	habit, err := f.habits.Create(model.Habit{Name: "阅读"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.habits.Log(habit.ID, "2026-12-07", 1, ""); err != nil {
		t.Fatal(err)
	}
	syncDB := store.NewSyncStore(f.database)
	remote := model.HabitLog{
		ID:        "remote-log-id",
		HabitID:   habit.ID,
		Date:      "2026-12-07",
		Count:     2,
		CreatedAt: "2026-12-07T01:00:00Z",
		UpdatedAt: "2026-12-07T02:00:00Z",
		Version:   1,
	}
	payload, _ := json.Marshal(remote)
	if err := syncDB.Apply("habit_log", remote.ID, payload); err != nil {
		t.Fatalf("apply habit log: %v", err)
	}
	logs, err := f.habits.Logs(habit.ID, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Count != 2 {
		t.Fatalf("expected merged log count=2, got %+v", logs)
	}
}
