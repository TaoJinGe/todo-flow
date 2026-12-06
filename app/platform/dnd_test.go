package platform

import (
	"testing"
	"time"
)

func TestInDNDWindow(t *testing.T) {
	day := func(hour, minute int) time.Time {
		return time.Date(2026, 1, 1, hour, minute, 0, 0, time.Local)
	}
	cases := []struct {
		name  string
		now   time.Time
		start string
		end   string
		want  bool
	}{
		{"inside same-day range", day(13, 0), "12:00", "14:00", true},
		{"outside same-day range", day(15, 0), "12:00", "14:00", false},
		{"cross midnight late", day(23, 30), "22:00", "08:00", true},
		{"cross midnight early", day(7, 0), "22:00", "08:00", true},
		{"cross midnight middle", day(12, 0), "22:00", "08:00", false},
		{"equal bounds disabled", day(23, 0), "22:00", "22:00", false},
		{"invalid start", day(23, 0), "25:00", "08:00", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := InDNDWindow(tc.now, tc.start, tc.end); got != tc.want {
				t.Fatalf("InDNDWindow(%s, %s, %s) = %v, want %v", tc.now, tc.start, tc.end, got, tc.want)
			}
		})
	}
}
