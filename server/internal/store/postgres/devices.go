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
)

const deviceColumns = `id::text, user_id::text, name, platform, created_at, last_seen_at, revoked, token_version`

// CreateDevice registers a new login device for a user.
func (s *Store) CreateDevice(ctx context.Context, userID uuid.UUID, name, platform string) (model.Device, error) {
	deviceID := uuid.New()
	var (
		idText     string
		userIDText string
		device     model.Device
	)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO devices (id, user_id, name, platform) VALUES ($1::uuid, $2::uuid, $3, $4)
		 RETURNING `+deviceColumns,
		deviceID.String(), userID.String(), name, platform,
	).Scan(&idText, &userIDText, &device.Name, &device.Platform, &device.CreatedAt, &device.LastSeenAt, &device.Revoked, &device.TokenVersion)
	if err != nil {
		return model.Device{}, fmt.Errorf("insert device: %w", err)
	}
	if device.ID, err = uuid.Parse(idText); err != nil {
		return model.Device{}, fmt.Errorf("parse device id: %w", err)
	}
	if device.UserID, err = uuid.Parse(userIDText); err != nil {
		return model.Device{}, fmt.Errorf("parse device user id: %w", err)
	}
	return device, nil
}

// DeviceByID loads a device by primary key (used by auth middleware).
func (s *Store) DeviceByID(ctx context.Context, id uuid.UUID) (model.Device, error) {
	return s.scanDevice(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE id = $1::uuid`, id.String())
}

// ListDevices returns all devices owned by userID, oldest first.
func (s *Store) ListDevices(ctx context.Context, userID uuid.UUID) ([]model.Device, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE user_id = $1::uuid ORDER BY created_at ASC, id ASC`,
		userID.String())
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := make([]model.Device, 0, 4)
	for rows.Next() {
		device, err := scanDeviceRow(rows)
		if err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	return devices, nil
}

// RevokeDevice marks one of the user's devices as revoked. A device owned by
// another user yields ErrNotFound so its existence is not disclosed.
func (s *Store) RevokeDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE devices SET revoked = true WHERE id = $1::uuid AND user_id = $2::uuid`,
		deviceID.String(), userID.String())
	if err != nil {
		return fmt.Errorf("revoke device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return store.ErrNotFound
	}
	return nil
}

// TouchDevice updates last_seen_at for a successfully authenticated device.
func (s *Store) TouchDevice(ctx context.Context, deviceID uuid.UUID) error {
	if _, err := s.pool.Exec(ctx,
		`UPDATE devices SET last_seen_at = now() WHERE id = $1::uuid`, deviceID.String()); err != nil {
		return fmt.Errorf("touch device: %w", err)
	}
	return nil
}

// RotateTokenVersion atomically increments the token version for a device.
func (s *Store) RotateTokenVersion(ctx context.Context, userID, deviceID uuid.UUID, expected int) (int, bool, error) {
	var next int
	err := s.pool.QueryRow(ctx,
		`UPDATE devices SET token_version = token_version + 1, last_seen_at = now()
		 WHERE id = $1::uuid AND user_id = $2::uuid AND revoked = false AND token_version = $3
		 RETURNING token_version`,
		deviceID.String(), userID.String(), expected,
	).Scan(&next)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("rotate device token: %w", err)
	}
	return next, true, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (s *Store) scanDevice(ctx context.Context, query string, arg any) (model.Device, error) {
	device, err := scanDeviceRow(s.pool.QueryRow(ctx, query, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Device{}, store.ErrNotFound
	}
	return device, err
}

func scanDeviceRow(row rowScanner) (model.Device, error) {
	var (
		idText     string
		userIDText string
		device     model.Device
		createdAt  time.Time
		lastSeen   time.Time
	)
	if err := row.Scan(&idText, &userIDText, &device.Name, &device.Platform, &createdAt, &lastSeen, &device.Revoked, &device.TokenVersion); err != nil {
		return model.Device{}, err
	}
	device.CreatedAt = createdAt
	device.LastSeenAt = lastSeen
	var err error
	if device.ID, err = uuid.Parse(idText); err != nil {
		return model.Device{}, fmt.Errorf("parse device id: %w", err)
	}
	if device.UserID, err = uuid.Parse(userIDText); err != nil {
		return model.Device{}, fmt.Errorf("parse device user id: %w", err)
	}
	return device, nil
}
