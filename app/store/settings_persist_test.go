package store_test

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/settings"
	"github.com/TaoJinGe/todo-flow/app/store"
)

func alternateValue(item settings.Item) string {
	switch item.Type {
	case "boolean":
		if item.Default == "true" {
			return "false"
		}
		return "true"
	case "number":
		value, err := strconv.ParseFloat(item.Default, 64)
		if err != nil {
			return "1"
		}
		return strconv.FormatFloat(value+1, 'f', -1, 64)
	case "json":
		return `{"persist":true}`
	default:
		if item.Default == "" {
			return "persist-test"
		}
		return item.Default + "-persist"
	}
}

func TestAllSettingsPersistAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	changes := store.NewChangeStore(database)
	first := store.NewSettingsStore(database, changes)
	values := make(map[string]string, len(settings.Items))
	for _, item := range settings.Items {
		values[item.Key] = alternateValue(item)
	}
	if err := first.SetMany(values); err != nil {
		t.Fatalf("set all settings: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	second := store.NewSettingsStore(reopened, store.NewChangeStore(reopened))
	got, err := second.All()
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range values {
		if got[key] != want {
			t.Fatalf("setting %q = %q after reopen, want %q", key, got[key], want)
		}
	}
}
