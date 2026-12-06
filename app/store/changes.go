package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
)

// ChangeStore 负责本地变更日志（同步 outbox）。
type ChangeStore struct {
	db *db.DB
}

// NewChangeStore 创建变更仓储。
func NewChangeStore(d *db.DB) *ChangeStore {
	return &ChangeStore{db: d}
}

// Add 在事务内记录一次变更。payload 为实体快照 JSON。
func (c *ChangeStore) Add(tx *sql.Tx, entity, entityID, op, payload string) error {
	_, err := tx.Exec(`INSERT INTO changes(entity, entity_id, op, payload, created_at, synced)
		VALUES(?, ?, ?, ?, ?, 0)`, entity, entityID, op, payload, db.Now())
	return err
}

// Record 在独立事务中记录一次变更。
func (c *ChangeStore) Record(entity, entityID, op string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = c.db.SQL.Exec(`INSERT INTO changes(entity, entity_id, op, payload, created_at, synced)
		VALUES(?, ?, ?, ?, ?, 0)`, entity, entityID, op, string(raw), db.Now())
	return err
}

// Pending 返回未同步的变更（按 id 升序，保证因果顺序）。
func (c *ChangeStore) Pending(limit int) ([]model.Change, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := c.db.SQL.Query(`SELECT id, entity, entity_id, op, payload, created_at
		FROM changes WHERE synced = 0 ORDER BY id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Change{}
	for rows.Next() {
		var ch model.Change
		if err := rows.Scan(&ch.ID, &ch.Entity, &ch.EntityID, &ch.Op, &ch.Payload, &ch.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ch)
	}
	return out, rows.Err()
}

// MarkSynced 标记变更已同步。
func (c *ChangeStore) MarkSynced(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return c.db.Tx(func(tx *sql.Tx) error {
		stmt, err := tx.Prepare(`UPDATE changes SET synced = 1 WHERE id = ?`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, id := range ids {
			if _, err := stmt.Exec(id); err != nil {
				return err
			}
		}
		return nil
	})
}

// Count 返回待同步变更数量。
func (c *ChangeStore) Count() (int, error) {
	var n int
	err := c.db.SQL.QueryRow(`SELECT COUNT(*) FROM changes WHERE synced = 0`).Scan(&n)
	return n, err
}

// PruneSynced 清理超过保留期的已同步日志，避免无限增长。
func (c *ChangeStore) PruneSynced(retention time.Duration) error {
	cutoff := time.Now().Add(-retention).UTC().Format(time.RFC3339)
	_, err := c.db.SQL.Exec(`DELETE FROM changes WHERE synced = 1 AND created_at < ?`, cutoff)
	return err
}

// ClearAll 清空变更日志（仅用于重建同步基线，调用方需确认）。
func (c *ChangeStore) ClearAll() error {
	_, err := c.db.SQL.Exec(`DELETE FROM changes`)
	return err
}
