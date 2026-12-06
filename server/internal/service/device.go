package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// DeviceService lists and revokes the caller's devices.
type DeviceService struct {
	devices store.DeviceRepository
}

// NewDeviceService wires the device use cases.
func NewDeviceService(devices store.DeviceRepository) *DeviceService {
	return &DeviceService{devices: devices}
}

// List returns the user's devices.
func (s *DeviceService) List(ctx context.Context, userID uuid.UUID) ([]model.Device, error) {
	return s.devices.ListDevices(ctx, userID)
}

// Revoke revokes a device owned by the user. Unknown or foreign devices yield
// store.ErrNotFound so ownership is not disclosed.
func (s *DeviceService) Revoke(ctx context.Context, userID, deviceID uuid.UUID) error {
	return s.devices.RevokeDevice(ctx, userID, deviceID)
}
