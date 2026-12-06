// Package db 负责 SQLite 连接、PRAGMA 设置与版本化迁移。
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// DB 包装 *sql.DB，并提供事务与时间辅助方法。
type DB struct {
	SQL  *sql.DB
	Path string
}

// Now 返回统一使用的 UTC RFC3339 时间戳。
func Now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// Open 打开（必要时创建）数据库并执行迁移。
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}
	sqlDB, err := openRaw(path)
	if err != nil {
		return nil, err
	}
	store := &DB{SQL: sqlDB, Path: path}
	if err := store.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return store, nil
}

// Replace 用新数据库文件替换当前连接（用于备份恢复），所有仓储共享同一 *DB。
func (d *DB) Replace(path string) error {
	sqlDB, err := openRaw(path)
	if err != nil {
		return err
	}
	old := d.SQL
	d.SQL = sqlDB
	d.Path = path
	if old != nil {
		_ = old.Close()
	}
	return d.migrate()
}

// OpenReadOnly 以只读方式打开数据库文件，用于校验备份。
func OpenReadOnly(path string) (*DB, error) {
	dsn := fmt.Sprintf("file:%s?mode=ro&_pragma=busy_timeout(3000)", filepath.ToSlash(path))
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{SQL: sqlDB, Path: path}, nil
}

// Reopen 关闭当前连接并重新打开同一路径（备份恢复后使用）。
func (d *DB) Reopen() error {
	sqlDB, err := openRaw(d.Path)
	if err != nil {
		return err
	}
	old := d.SQL
	d.SQL = sqlDB
	if old != nil {
		_ = old.Close()
	}
	return d.migrate()
}

func openRaw(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)", filepath.ToSlash(path))
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	// 纯 Go SQLite 驱动在 Windows 上单写者更稳定，限制连接数避免锁竞争。
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return sqlDB, nil
}

// Close 关闭数据库。
func (d *DB) Close() error {
	if d == nil || d.SQL == nil {
		return nil
	}
	return d.SQL.Close()
}

// Tx 在事务中执行 fn，出错自动回滚。
func (d *DB) Tx(fn func(tx *sql.Tx) error) error {
	tx, err := d.SQL.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// IntegrityCheck 执行 SQLite 完整性检查，返回结果字符串。
func (d *DB) IntegrityCheck() (string, error) {
	var result string
	if err := d.SQL.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return "", err
	}
	return result, nil
}
