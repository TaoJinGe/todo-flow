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
	if len(loaded) != 1 {
		t.Fatalf("got %d migrations, want 1", len(loaded))
	}
	if loaded[0].version != 1 || loaded[0].name != "0001_init.sql" {
		t.Fatalf("unexpected migration: %+v", loaded[0])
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
