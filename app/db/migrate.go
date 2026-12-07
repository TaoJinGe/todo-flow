package db

import (
	"database/sql"
	"fmt"
)

// migration 是一条版本化迁移。
type migration struct {
	Version int
	SQL     string
}

// migrations 必须只追加，不得修改历史版本。
var migrations = []migration{
	{Version: 1, SQL: schemaV1},
	{Version: 2, SQL: schemaV2ICSImports},
	{Version: 3, SQL: schemaV3TaskSections},
	{Version: 4, SQL: schemaV4SectionDefault},
}

func (d *DB) migrate() error {
	if _, err := d.SQL.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("创建迁移表失败: %w", err)
	}
	applied := map[int]bool{}
	rows, err := d.SQL.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("读取迁移版本失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return err
		}
		applied[v] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, m := range migrations {
		if applied[m.Version] {
			continue
		}
		if err := d.applyMigration(m); err != nil {
			return fmt.Errorf("执行迁移 %d 失败: %w", m.Version, err)
		}
	}
	return nil
}

func (d *DB) applyMigration(m migration) error {
	return d.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(m.SQL); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`, m.Version, Now())
		return err
	})
}

// SchemaVersion 返回当前数据库已应用的最大迁移版本。
func (d *DB) SchemaVersion() (int, error) {
	var v sql.NullInt64
	if err := d.SQL.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v); err != nil {
		return 0, err
	}
	if !v.Valid {
		return 0, nil
	}
	return int(v.Int64), nil
}
