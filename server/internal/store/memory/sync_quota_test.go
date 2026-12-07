package memory_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
	"github.com/TaoJinGe/todo-flow/server/internal/store/memory"
)

func TestPushRejectsEntityQuota(t *testing.T) {
	old := store.MaxEntitiesPerUser
	store.MaxEntitiesPerUser = 2
	defer func() { store.MaxEntitiesPerUser = old }()

	st := memory.New()
	userID := uuid.New()
	mutations := []model.Mutation{
		{MutationID: "1", Entity: model.EntityTask, EntityID: "t1", Op: "upsert", Payload: []byte(`{"title":"1"}`)},
		{MutationID: "2", Entity: model.EntityTask, EntityID: "t2", Op: "upsert", Payload: []byte(`{"title":"2"}`)},
		{MutationID: "3", Entity: model.EntityTask, EntityID: "t3", Op: "upsert", Payload: []byte(`{"title":"3"}`)},
	}
	if _, err := st.Push(context.Background(), userID, mutations); !errors.Is(err, store.ErrQuotaExceeded) {
		t.Fatalf("expected quota error, got %v", err)
	}
	if _, err := st.Push(context.Background(), userID, mutations[:2]); err != nil {
		t.Fatalf("push within quota: %v", err)
	}
}
