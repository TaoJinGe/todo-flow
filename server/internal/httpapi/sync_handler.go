package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/service"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

const (
	maxPushMutations = 500
	maxIdentifierLen = 128
	maxPayloadBytes  = 512 << 10
)

type pushRequest struct {
	DeviceID  string         `json:"deviceId"`
	Mutations []pushMutation `json:"mutations"`
}

type pushMutation struct {
	MutationID string          `json:"mutationId"`
	Entity     string          `json:"entity"`
	EntityID   string          `json:"entityId"`
	Op         string          `json:"op"`
	Payload    json.RawMessage `json:"payload"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

// SyncHandler exposes /api/sync/push and /api/sync/pull.
type SyncHandler struct {
	sync *service.SyncService
}

// NewSyncHandler creates the sync handler.
func NewSyncHandler(sync *service.SyncService) *SyncHandler {
	return &SyncHandler{sync: sync}
}

// Push implements POST /api/sync/push.
func (h *SyncHandler) Push(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	device, ok := CurrentDevice(c)
	if !ok {
		unauthorized(c)
		return
	}

	var req pushRequest
	if err := decodeJSON(c, &req); err != nil {
		respondDecodeError(c, err)
		return
	}
	if len(req.Mutations) > maxPushMutations {
		respondError(c, http.StatusRequestEntityTooLarge, "too_many_mutations",
			fmt.Sprintf("at most %d mutations are allowed per push", maxPushMutations))
		return
	}
	if req.DeviceID != "" {
		requestDevice, err := uuid.Parse(req.DeviceID)
		if err != nil {
			respondValidation(c, "deviceId must be a UUID")
			return
		}
		if requestDevice != device.ID {
			respondError(c, http.StatusForbidden, "device_mismatch", "deviceId does not match the authenticated device")
			return
		}
	}

	mutations := make([]model.Mutation, 0, len(req.Mutations))
	for i, item := range req.Mutations {
		mutation, err := buildMutation(item)
		if err != nil {
			respondValidation(c, fmt.Sprintf("mutations[%d]: %s", i, err.Error()))
			return
		}
		mutations = append(mutations, mutation)
	}

	response, err := h.sync.Push(c.Request.Context(), user.ID, mutations)
	if err != nil {
		if errors.Is(err, store.ErrQuotaExceeded) {
			respondError(c, http.StatusRequestEntityTooLarge, "quota_exceeded",
				fmt.Sprintf("sync entity quota exceeded (max %d)", store.MaxEntitiesPerUser))
			return
		}
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func buildMutation(item pushMutation) (model.Mutation, error) {
	if item.MutationID == "" || len(item.MutationID) > maxIdentifierLen {
		return model.Mutation{}, errors.New("mutationId is required (max 128 characters)")
	}
	if !model.IsPushableEntity(item.Entity) {
		return model.Mutation{}, errors.New("entity is not a pushable sync entity")
	}
	if item.EntityID == "" || len(item.EntityID) > maxIdentifierLen {
		return model.Mutation{}, errors.New("entityId is required (max 128 characters)")
	}
	if item.Op != "upsert" && item.Op != "delete" {
		return model.Mutation{}, errors.New("op must be upsert or delete")
	}
	if len(item.Payload) > maxPayloadBytes {
		return model.Mutation{}, errors.New("payload is too large (max 512 KiB)")
	}
	if item.UpdatedAt.IsZero() {
		return model.Mutation{}, errors.New("updatedAt is required (RFC3339)")
	}
	if item.UpdatedAt.After(time.Now().UTC().Add(5 * time.Minute)) {
		return model.Mutation{}, errors.New("updatedAt is too far in the future")
	}
	deleted, _, err := model.ParsePayloadMeta(item.Payload)
	if err != nil {
		return model.Mutation{}, err
	}
	if item.Op == "delete" && !deleted {
		return model.Mutation{}, errors.New("delete op requires payload.deletedAt")
	}
	return model.Mutation{
		MutationID: item.MutationID,
		Entity:     item.Entity,
		EntityID:   item.EntityID,
		Op:         item.Op,
		Payload:    item.Payload,
		UpdatedAt:  model.NormalizeTime(item.UpdatedAt),
		Deleted:    deleted,
	}, nil
}

// Pull implements GET /api/sync/pull.
func (h *SyncHandler) Pull(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	since, limit, err := ParsePullParams(c.Query("since"), c.Query("limit"))
	if err != nil {
		respondValidation(c, err.Error())
		return
	}
	response, err := h.sync.Pull(c.Request.Context(), user.ID, since, limit)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}
