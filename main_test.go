package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/store"
)

func TestApplyTimezone(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "todo.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()
	settings := store.NewSettingsStore(database, store.NewChangeStore(database))
	if err := settings.Set("datetime.followSystemTimezone", "false"); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set("datetime.timezone", "America/New_York"); err != nil {
		t.Fatalf("set timezone: %v", err)
	}
	previous := time.Local
	defer func() { time.Local = previous }()

	applyTimezone(settings)
	if time.Local.String() != "America/New_York" {
		t.Fatalf("timezone not applied: %s", time.Local)
	}

	// 非法时区不应改变当前时区，也不应阻断启动。
	if err := settings.Set("datetime.timezone", "Not/AZone"); err != nil {
		t.Fatal(err)
	}
	applyTimezone(settings)
	if time.Local.String() != "America/New_York" {
		t.Fatalf("invalid timezone should be ignored, got %s", time.Local)
	}

	if err := settings.Set("datetime.timezone", ""); err != nil {
		t.Fatal(err)
	}
	applyTimezone(settings)
	if time.Local.String() != "America/New_York" {
		t.Fatalf("empty timezone should keep current zone, got %s", time.Local)
	}

	// 跟随系统时，忽略手动时区。
	time.Local = previous
	if err := settings.Set("datetime.followSystemTimezone", "true"); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set("datetime.timezone", "America/New_York"); err != nil {
		t.Fatal(err)
	}
	applyTimezone(settings)
	if time.Local.String() != previous.String() {
		t.Fatalf("follow-system should ignore manual timezone, got %s", time.Local)
	}
}
