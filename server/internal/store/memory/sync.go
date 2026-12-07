package memory

import (
	"context"
	"sort"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
	"github.com/TaoJinGe/todo-flow/server/internal/synclogic"
)

// Push applies mutations under the store lock, mirroring the PostgreSQL
// transaction semantics.
func (s *Store) Push(_ context.Context, userID uuid.UUID, mutations []model.Mutation) ([]model.PushResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for key := range s.entities {
		if key.userID == userID {
			count++
		}
	}
	newKeys := map[entityKey]bool{}
	for _, mutation := range mutations {
		if _, duplicate := s.mutations[mutationKey{userID: userID, mutationID: mutation.MutationID}]; duplicate {
			continue
		}
		key := entityKey{userID: userID, entity: mutation.Entity, entityID: mutation.EntityID}
		if _, exists := s.entities[key]; !exists {
			newKeys[key] = true
		}
	}
	if count+len(newKeys) > store.MaxEntitiesPerUser {
		return nil, store.ErrQuotaExceeded
	}

	results := make([]model.PushResult, 0, len(mutations))
	for _, mutation := range mutations {
		key := mutationKey{userID: userID, mutationID: mutation.MutationID}
		if seq, exists := s.mutations[key]; exists {
			results = append(results, model.PushResult{
				MutationID: mutation.MutationID,
				Status:     model.StatusDuplicate,
				Seq:        seq,
			})
			continue
		}

		entityKey := entityKey{userID: userID, entity: mutation.Entity, entityID: mutation.EntityID}
		existing, exists := s.entities[entityKey]
		var existingInput *synclogic.Existing
		if exists {
			existingInput = &synclogic.Existing{
				UpdatedAt: model.NormalizeTime(existing.UpdatedAt),
				Deleted:   existing.Deleted,
			}
		}
		action := synclogic.Decide(synclogic.Input{
			UpdatedAt: model.NormalizeTime(mutation.UpdatedAt),
			Deleted:   mutation.Deleted,
		}, existingInput)

		if action == synclogic.Conflict {
			results = append(results, model.PushResult{
				MutationID:    mutation.MutationID,
				Status:        model.StatusConflict,
				Seq:           existing.Seq,
				ServerPayload: append([]byte(nil), existing.Payload...),
			})
			continue
		}

		s.nextSeq++
		entity := model.Entity{
			UserID:    userID,
			Entity:    mutation.Entity,
			EntityID:  mutation.EntityID,
			Payload:   append([]byte(nil), mutation.Payload...),
			UpdatedAt: model.NormalizeTime(mutation.UpdatedAt),
			Deleted:   mutation.Deleted,
			Seq:       s.nextSeq,
		}
		s.entities[entityKey] = entity
		s.mutations[key] = entity.Seq
		results = append(results, model.PushResult{
			MutationID: mutation.MutationID,
			Status:     model.StatusApplied,
			Seq:        entity.Seq,
		})
	}
	return results, nil
}

// Pull returns changes after since in ascending seq order.
func (s *Store) Pull(_ context.Context, userID uuid.UUID, since int64, limit int) ([]model.Change, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	changes := make([]model.Change, 0, limit)
	for key, entity := range s.entities {
		if key.userID != userID || entity.Seq <= since {
			continue
		}
		changes = append(changes, model.Change{
			Seq:      entity.Seq,
			Entity:   entity.Entity,
			EntityID: entity.EntityID,
			Op:       "upsert",
			Payload:  append([]byte(nil), entity.Payload...),
		})
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Seq < changes[j].Seq })

	hasMore := len(changes) > limit
	if hasMore {
		changes = changes[:limit]
	}
	return changes, hasMore, nil
}

var _ store.SyncRepository = (*Store)(nil)
