package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// SyncService applies pushes and serves incremental pulls.
type SyncService struct {
	repo store.SyncRepository
}

// NewSyncService wires the sync use cases.
func NewSyncService(repo store.SyncRepository) *SyncService {
	return &SyncService{repo: repo}
}

// Push applies the batch atomically and computes the response cursor: the
// highest sequence number observed in this push's results, as shown by the
// protocol example.
func (s *SyncService) Push(ctx context.Context, userID uuid.UUID, mutations []model.Mutation) (model.PushResponse, error) {
	results, err := s.repo.Push(ctx, userID, mutations)
	if err != nil {
		return model.PushResponse{}, err
	}
	var cursor int64
	for _, result := range results {
		if result.Seq > cursor {
			cursor = result.Seq
		}
	}
	return model.PushResponse{Results: results, Cursor: cursor}, nil
}

// Pull returns changes after since and the cursor to persist. The cursor is
// the last returned seq, or since when there is nothing new.
func (s *SyncService) Pull(ctx context.Context, userID uuid.UUID, since int64, limit int) (model.PullResponse, error) {
	changes, hasMore, err := s.repo.Pull(ctx, userID, since, limit)
	if err != nil {
		return model.PullResponse{}, err
	}
	cursor := since
	if len(changes) > 0 {
		cursor = changes[len(changes)-1].Seq
	}
	if changes == nil {
		changes = []model.Change{}
	}
	return model.PullResponse{Changes: changes, Cursor: cursor, HasMore: hasMore}, nil
}
