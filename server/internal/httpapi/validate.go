package httpapi

import (
	"errors"
	"net/mail"
	"strings"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 128
	maxEmailLength    = 254
	maxDeviceName     = 100
	maxPlatformName   = 50
)

func parseEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > maxEmailLength {
		return "", errors.New("email is required (max 254 characters)")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, "@") {
		return "", errors.New("email is invalid")
	}
	return email, nil
}

func validateRegistration(email, password, deviceName, platform string) (string, error) {
	normalized, err := parseEmail(email)
	if err != nil {
		return "", err
	}
	if len(password) < minPasswordLength || len(password) > maxPasswordLength {
		return "", errors.New("password must be between 8 and 128 characters")
	}
	if err := validateDeviceInfo(deviceName, platform); err != nil {
		return "", err
	}
	return normalized, nil
}

func validateLogin(email, password, deviceName, platform string) (string, error) {
	normalized, err := parseEmail(email)
	if err != nil {
		return "", err
	}
	if password == "" || len(password) > maxPasswordLength {
		return "", errors.New("password is required")
	}
	if err := validateDeviceInfo(deviceName, platform); err != nil {
		return "", err
	}
	return normalized, nil
}

func validateDeviceInfo(name, platform string) error {
	if strings.TrimSpace(name) == "" || len(name) > maxDeviceName {
		return errors.New("deviceName is required (max 100 characters)")
	}
	if strings.TrimSpace(platform) == "" || len(platform) > maxPlatformName {
		return errors.New("platform is required (max 50 characters)")
	}
	return nil
}
