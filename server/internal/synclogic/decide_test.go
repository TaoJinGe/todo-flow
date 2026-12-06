package synclogic

import (
	"testing"
	"time"
)

func at(offset time.Duration) time.Time {
	return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC).Add(offset)
}

func TestDecide(t *testing.T) {
	existing := &Existing{UpdatedAt: at(0), Deleted: false}
	tombstone := &Existing{UpdatedAt: at(0), Deleted: true}

	tests := []struct {
		name     string
		input    Input
		existing *Existing
		want     Action
	}{
		{
			name:  "duplicate wins before any merge",
			input: Input{Duplicate: true, UpdatedAt: at(time.Minute)},
			want:  Duplicate,
		},
		{
			name:  "missing entity is applied",
			input: Input{UpdatedAt: at(0)},
			want:  Apply,
		},
		{
			name:     "newer incoming wins",
			input:    Input{UpdatedAt: at(time.Minute)},
			existing: existing,
			want:     Apply,
		},
		{
			name:     "older incoming conflicts",
			input:    Input{UpdatedAt: at(-time.Minute)},
			existing: existing,
			want:     Conflict,
		},
		{
			name:     "equal timestamps conflict for two live records",
			input:    Input{UpdatedAt: at(0)},
			existing: existing,
			want:     Conflict,
		},
		{
			name:     "equal timestamp tombstone beats live entity",
			input:    Input{UpdatedAt: at(0), Deleted: true},
			existing: existing,
			want:     Apply,
		},
		{
			name:     "equal timestamp live entity loses to tombstone",
			input:    Input{UpdatedAt: at(0), Deleted: false},
			existing: tombstone,
			want:     Conflict,
		},
		{
			name:     "equal timestamp tombstone vs tombstone conflicts",
			input:    Input{UpdatedAt: at(0), Deleted: true},
			existing: tombstone,
			want:     Conflict,
		},
		{
			name:     "newer tombstone wins",
			input:    Input{UpdatedAt: at(time.Minute), Deleted: true},
			existing: tombstone,
			want:     Apply,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Decide(tt.input, tt.existing); got != tt.want {
				t.Fatalf("Decide() = %q, want %q", got, tt.want)
			}
		})
	}
}
