package memory

import (
	"context"
	"sort"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// CreateDevice registers a device for a user.
func (s *Store) CreateDevice(_ context.Context, userID uuid.UUID, name, platform string) (model.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.usersByID[userID]; !ok {
		return model.Device{}, store.ErrNotFound
	}
	now := s.now().UTC()
	device := model.Device{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         name,
		Platform:     platform,
		CreatedAt:    now,
		LastSeenAt:   now,
		TokenVersion: 1,
	}
	s.devices[device.ID] = device
	return device, nil
}

// DeviceByID loads a device by ID.
func (s *Store) DeviceByID(_ context.Context, id uuid.UUID) (model.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	device, ok := s.devices[id]
	if !ok {
		return model.Device{}, store.ErrNotFound
	}
	return device, nil
}

// ListDevices returns the user's devices ordered by creation time.
func (s *Store) ListDevices(_ context.Context, userID uuid.UUID) ([]model.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	devices := make([]model.Device, 0, 4)
	for _, device := range s.devices {
		if device.UserID == userID {
			devices = append(devices, device)
		}
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].CreatedAt.Equal(devices[j].CreatedAt) {
			return devices[i].ID.String() < devices[j].ID.String()
		}
		return devices[i].CreatedAt.Before(devices[j].CreatedAt)
	})
	return devices, nil
}

// RevokeDevice revokes a device only when it belongs to userID.
func (s *Store) RevokeDevice(_ context.Context, userID, deviceID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	device, ok := s.devices[deviceID]
	if !ok || device.UserID != userID {
		return store.ErrNotFound
	}
	device.Revoked = true
	s.devices[deviceID] = device
	return nil
}

// RotateTokenVersion increments the device token version when it matches expected.
func (s *Store) RotateTokenVersion(_ context.Context, userID, deviceID uuid.UUID, expected int) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	device, ok := s.devices[deviceID]
	if !ok || device.UserID != userID || device.Revoked || device.TokenVersion != expected {
		return 0, false, nil
	}
	device.TokenVersion++
	device.LastSeenAt = s.now().UTC()
	s.devices[deviceID] = device
	return device.TokenVersion, true, nil
}

// TouchDevice updates last_seen_at.
func (s *Store) TouchDevice(_ context.Context, deviceID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	device, ok := s.devices[deviceID]
	if !ok {
		return store.ErrNotFound
	}
	device.LastSeenAt = s.now().UTC()
	s.devices[deviceID] = device
	return nil
}
