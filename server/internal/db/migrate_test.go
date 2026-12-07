package db

import (
	"strings"
	"testing"

	"github.com/TaoJinGe/todo-flow/server/migrations"
)

func TestEmbeddedMigrationsLoad(t *testing.T) {
	loaded, err := loadMigrations(migrations.FS)
	if err != nil {
		t.Fatalf("loadMigrations() error = %v", err)
	}
	if len(loaded) != 3 {
		t.Fatalf("got %d migrations, want 3", len(loaded))
	}
	if loaded[0].version != 1 || loaded[0].name != "0001_init.sql" {
		t.Fatalf("unexpected migration: %+v", loaded[0])
	}
	if loaded[1].version != 2 || loaded[1].name != "0002_device_token_version.sql" {
		t.Fatalf("unexpected migration: %+v", loaded[1])
	}
	if loaded[2].version != 3 || loaded[2].name != "0003_login_failures.sql" {
		t.Fatalf("unexpected migration: %+v", loaded[2])
	}
	if !strings.Contains(loaded[2].sql, "login_failures") {
		t.Fatal("login failures migration is missing table")
	}
	if !strings.Contains(loaded[1].sql, "token_version") {
		t.Fatal("device token version migration is missing token_version")
	}
	for _, table := range []string{"users", "devices", "entities", "sync_mutations"} {
		if !strings.Contains(loaded[0].sql, "CREATE TABLE "+table) {
			t.Fatalf("migration is missing table %q", table)
		}
	}
	if !strings.Contains(loaded[0].sql, "PRIMARY KEY (user_id, entity, entity_id)") {
		t.Fatal("entities primary key is missing")
	}
	if !strings.Contains(loaded[0].sql, "bigserial") {
		t.Fatal("entities.seq must be a bigserial")
	}
}
