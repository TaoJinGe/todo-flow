package repeat

import (
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/util"
)

func TestNextDaily(t *testing.T) {
	r := &Rule{Freq: "daily", Interval: 2}
	if got := Next(r, "2026-01-01"); got != "2026-01-03" {
		t.Fatalf("daily interval: got %s", got)
	}
}

func TestNextWeekdaySkipsWeekend(t *testing.T) {
	r := &Rule{Freq: "weekday", Interval: 1}
	// 2026-01-02 是周五，下一次应跳过周末到周一。
	if got := Next(r, "2026-01-02"); got != "2026-01-05" {
		t.Fatalf("weekday: got %s", got)
	}
}

func TestNextWeeklyByWeekday(t *testing.T) {
	r := &Rule{Freq: "weekly", Interval: 1, ByWeekday: []int{1, 3}}
	// 2026-01-01 周三 → 下一次周一。
	if got := Next(r, "2026-01-01"); got != "2026-01-05" {
		t.Fatalf("weekly: got %s", got)
	}
}

func TestNextMonthlyClamps(t *testing.T) {
	r := &Rule{Freq: "monthly", Interval: 1}
	if got := Next(r, "2026-01-31"); got != "2026-02-28" {
		t.Fatalf("monthly clamp: got %s", got)
	}
}

func TestNextYearlyLeap(t *testing.T) {
	r := &Rule{Freq: "yearly", Interval: 1}
	if got := Next(r, "2024-02-29"); got != "2025-02-28" {
		t.Fatalf("yearly clamp: got %s", got)
	}
}

func TestUntilStops(t *testing.T) {
	r := &Rule{Freq: "daily", Interval: 1, Until: "2026-01-05"}
	if got := Next(r, "2026-01-05"); got != "" {
		t.Fatalf("until should stop, got %s", got)
	}
}

func TestParseInvalid(t *testing.T) {
	if _, err := Parse("{not json"); err == nil {
		t.Fatal("expected parse error")
	}
	if r, err := Parse(""); err != nil || r != nil {
		t.Fatal("empty rule should be nil without error")
	}
}

func TestStartOfWeek(t *testing.T) {
	// 2026-01-01 周四，周一为起始日时应回到 2025-12-29。
	date := time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)
	start := util.StartOfWeek(date, 1)
	if got := start.Format(util.DateLayout); got != "2025-12-29" {
		t.Fatalf("start of week: got %s", got)
	}
}
