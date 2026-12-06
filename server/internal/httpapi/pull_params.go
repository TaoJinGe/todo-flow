package httpapi

import (
	"errors"
	"strconv"
	"strings"
)

const (
	defaultPullLimit = 500
	maxPullLimit     = 1000
)

// ParsePullParams validates the GET /api/sync/pull query parameters.
// since defaults to 0 and must be a non-negative integer when present.
// limit defaults to 500, must be positive and is clamped to 1000.
func ParsePullParams(rawSince, rawLimit string) (int64, int, error) {
	since := int64(0)
	if value := strings.TrimSpace(rawSince); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 0 {
			return 0, 0, errors.New("since must be a non-negative integer")
		}
		since = parsed
	}

	limit := defaultPullLimit
	if value := strings.TrimSpace(rawLimit); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return 0, 0, errors.New("limit must be a positive integer")
		}
		if parsed > maxPullLimit {
			parsed = maxPullLimit
		}
		limit = parsed
	}
	return since, limit, nil
}
