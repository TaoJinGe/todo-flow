package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
	"github.com/TaoJinGe/todo-flow/server/internal/synclogic"
)

// Push applies a batch of mutations in one transaction. A per-user advisory
// lock serialises concurrent pushes for the same account, which makes the
// duplicate check and the read-modify-write of an entity race free.
func (s *Store) Push(ctx context.Context, userID uuid.UUID, mutations []model.Mutation) ([]model.PushResult, error) {
	userIDText := userID.String()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin push: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, userIDText); err != nil {
		return nil, fmt.Errorf("lock user sync stream: %w", err)
	}

	var entityCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM entities WHERE user_id = $1::uuid`, userIDText).Scan(&entityCount); err != nil {
		return nil, fmt.Errorf("count entities: %w", err)
	}
	results := make([]model.PushResult, 0, len(mutations))
	for _, mutation := range mutations {
		result, err := applyMutation(ctx, tx, userIDText, mutation, &entityCount)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit push: %w", err)
	}
	return results, nil
}

func applyMutation(ctx context.Context, tx pgx.Tx, userID string, mutation model.Mutation, entityCount *int) (model.PushResult, error) {
	var duplicateSeq int64
	err := tx.QueryRow(ctx,
		`SELECT seq FROM sync_mutations WHERE user_id = $1::uuid AND mutation_id = $2`,
		userID, mutation.MutationID,
	).Scan(&duplicateSeq)
	if err == nil {
		return model.PushResult{
			MutationID: mutation.MutationID,
			Status:     model.StatusDuplicate,
			Seq:        duplicateSeq,
		}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.PushResult{}, fmt.Errorf("check mutation duplicate: %w", err)
	}

	var (
		existingPayload []byte
		existingUpdated time.Time
		existingDeleted bool
		existingSeq     int64
	)
	err = tx.QueryRow(ctx,
		`SELECT payload, updated_at, deleted, seq FROM entities
		 WHERE user_id = $1::uuid AND entity = $2 AND entity_id = $3 FOR UPDATE`,
		userID, mutation.Entity, mutation.EntityID,
	).Scan(&existingPayload, &existingUpdated, &existingDeleted, &existingSeq)

	exists := true
	if errors.Is(err, pgx.ErrNoRows) {
		exists = false
	} else if err != nil {
		return model.PushResult{}, fmt.Errorf("load entity: %w", err)
	}

	var existing *synclogic.Existing
	if exists {
		existing = &synclogic.Existing{
			UpdatedAt: model.NormalizeTime(existingUpdated),
			Deleted:   existingDeleted,
		}
	}
	action := synclogic.Decide(synclogic.Input{
		UpdatedAt: model.NormalizeTime(mutation.UpdatedAt),
		Deleted:   mutation.Deleted,
	}, existing)

	if action == synclogic.Conflict {
		return model.PushResult{
			MutationID:    mutation.MutationID,
			Status:        model.StatusConflict,
			Seq:           existingSeq,
			ServerPayload: append([]byte(nil), existingPayload...),
		}, nil
	}

	if !exists && *entityCount >= store.MaxEntitiesPerUser {
		return model.PushResult{}, store.ErrQuotaExceeded
	}
	seq, err := writeEntity(ctx, tx, userID, mutation, exists)
	if err != nil {
		return model.PushResult{}, err
	}
	if !exists {
		*entityCount++
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO sync_mutations (user_id, mutation_id, seq) VALUES ($1::uuid, $2, $3)`,
		userID, mutation.MutationID, seq,
	); err != nil {
		return model.PushResult{}, fmt.Errorf("record mutation: %w", err)
	}
	return model.PushResult{MutationID: mutation.MutationID, Status: model.StatusApplied, Seq: seq}, nil
}

func writeEntity(ctx context.Context, tx pgx.Tx, userID string, mutation model.Mutation, exists bool) (int64, error) {
	var seq int64
	updatedAt := model.NormalizeTime(mutation.UpdatedAt)
	if exists {
		err := tx.QueryRow(ctx,
			`UPDATE entities
			 SET payload = $4::jsonb, updated_at = $5, deleted = $6,
			     seq = nextval(pg_get_serial_sequence('entities', 'seq'))
			 WHERE user_id = $1::uuid AND entity = $2 AND entity_id = $3
			 RETURNING seq`,
			userID, mutation.Entity, mutation.EntityID, string(mutation.Payload), updatedAt, mutation.Deleted,
		).Scan(&seq)
		if err != nil {
			return 0, fmt.Errorf("update entity: %w", err)
		}
		return seq, nil
	}
	err := tx.QueryRow(ctx,
		`INSERT INTO entities (user_id, entity, entity_id, payload, updated_at, deleted)
		 VALUES ($1::uuid, $2, $3, $4::jsonb, $5, $6)
		 RETURNING seq`,
		userID, mutation.Entity, mutation.EntityID, string(mutation.Payload), updatedAt, mutation.Deleted,
	).Scan(&seq)
	if err != nil {
		return 0, fmt.Errorf("insert entity: %w", err)
	}
	return seq, nil
}

// Pull returns the user's changes with seq greater than since, ascending.
// It reads limit+1 rows to report hasMore without an extra query.
func (s *Store) Pull(ctx context.Context, userID uuid.UUID, since int64, limit int) ([]model.Change, bool, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT seq, entity, entity_id, payload FROM entities
		 WHERE user_id = $1::uuid AND seq > $2 ORDER BY seq ASC LIMIT $3`,
		userID.String(), since, limit+1)
	if err != nil {
		return nil, false, fmt.Errorf("pull changes: %w", err)
	}
	defer rows.Close()

	changes := make([]model.Change, 0, limit)
	for rows.Next() {
		var (
			change  model.Change
			payload []byte
		)
		if err := rows.Scan(&change.Seq, &change.Entity, &change.EntityID, &payload); err != nil {
			return nil, false, fmt.Errorf("scan change: %w", err)
		}
		change.Op = "upsert"
		change.Payload = append([]byte(nil), payload...)
		changes = append(changes, change)
	}
	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("pull changes: %w", err)
	}

	hasMore := len(changes) > limit
	if hasMore {
		changes = changes[:limit]
	}
	return changes, hasMore, nil
}

// PruneMutations removes idempotency records older than the retention window.
func (s *Store) PruneMutations(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM sync_mutations WHERE created_at < $1`, before)
	if err != nil {
		return 0, fmt.Errorf("prune sync mutations: %w", err)
	}
	return tag.RowsAffected(), nil
}

var (
	_ store.UserRepository   = (*Store)(nil)
	_ store.DeviceRepository = (*Store)(nil)
	_ store.SyncRepository   = (*Store)(nil)
)
