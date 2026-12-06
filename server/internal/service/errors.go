// Package service implements the authentication, device and sync use cases
// behind the HTTP handlers. It depends only on store and security interfaces.
package service

import "errors"

var (
	// ErrInvalidCredentials is returned for unknown email or wrong password.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrEmailTaken is returned when registration hits the unique email index.
	ErrEmailTaken = errors.New("email already registered")
	// ErrRegistrationDisabled is returned when ALLOW_REGISTRATION is false.
	ErrRegistrationDisabled = errors.New("registration is disabled")
	// ErrInvalidToken is returned for invalid, expired or revoked refresh tokens.
	ErrInvalidToken = errors.New("invalid token")
	// ErrInvalidInput is returned for domain-level validation failures.
	ErrInvalidInput = errors.New("invalid input")
)
