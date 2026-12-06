package store

import (
	"strings"
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// HabitStore 负责习惯与打卡记录。
type HabitStore struct {
	db      *db.DB
	changes *ChangeStore
}

// NewHabitStore 创建习惯仓储。
func NewHabitStore(d *db.DB, changes *ChangeStore) *HabitStore {
	return &HabitStore{db: d, changes: changes}
}

// Frequency 是习惯周期配置。
type Frequency struct {
	Type     string `json:"type"` // daily | weekly | interval
	Days     []int  `json:"days"`
	Interval int    `json:"interval"`
}

// List 返回习惯，并填充今日打卡数、连续天数、完成率。
func (s *HabitStore) List(today string) ([]model.Habit, error) {
	if !util.IsValidDate(today) {
		today = util.Today()
	}
	rows, err := s.db.SQL.Query(`SELECT id, name, icon, color, frequency, goal, reminder_time,
		archived, sort_order, created_at, updated_at, deleted_at, version
		FROM habits WHERE deleted_at = '' ORDER BY archived, sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	habits := []model.Habit{}
	for rows.Next() {
		var h model.Habit
		var archived int
		if err := rows.Scan(&h.ID, &h.Name, &h.Icon, &h.Color, &h.Frequency, &h.Goal,
			&h.ReminderTime, &archived, &h.SortOrder, &h.CreatedAt, &h.UpdatedAt,
			&h.DeletedAt, &h.Version); err != nil {
			return nil, err
		}
		h.Archived = archived == 1
		habits = append(habits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range habits {
		if err := s.enrich(&habits[i], today); err != nil {
			return nil, err
		}
	}
	return habits, nil
}

func (s *HabitStore) enrich(h *model.Habit, today string) error {
	rows, err := s.db.SQL.Query(`SELECT date, count FROM habit_logs
		WHERE habit_id = ? AND deleted_at = '' AND date >= ? ORDER BY date`, h.ID, util.AddDays(today, -365))
	if err != nil {
		return err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var d string
		var c int
		if err := rows.Scan(&d, &c); err != nil {
			return err
		}
		counts[d] = c
	}
	if err := rows.Err(); err != nil {
		return err
	}
	h.TodayCount = counts[today]
	total := 0
	for _, c := range counts {
		if c > 0 {
			total++
		}
	}
	h.TotalDone = total
	h.Streak = streak(counts, today)
	h.CompletionRate = completionRate(h, counts, today)
	return nil
}

func streak(counts map[string]int, today string) int {
	day := today
	if counts[day] <= 0 {
		day = util.AddDays(today, -1)
	}
	n := 0
	for counts[day] > 0 {
		n++
		day = util.AddDays(day, -1)
	}
	return n
}

func completionRate(h *model.Habit, counts map[string]int, today string) float64 {
	freq := parseFrequency(h.Frequency)
	start := util.AddDays(today, -29)
	created := today
	if len(h.CreatedAt) >= 10 {
		created = h.CreatedAt[:10]
	}
	dueDays, done := 0, 0
	for d := start; d <= today; d = util.AddDays(d, 1) {
		if d < created {
			continue
		}
		if !freq.dueOn(d, created) {
			continue
		}
		dueDays++
		if counts[d] > 0 {
			done++
		}
	}
	if dueDays == 0 {
		return 0
	}
	return float64(done) / float64(dueDays) * 100
}

func parseFrequency(raw string) Frequency {
	f := Frequency{Type: "daily"}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return f
	}
	if err := jsonUnmarshal(raw, &f); err != nil {
		return f
	}
	if f.Interval <= 0 {
		f.Interval = 1
	}
	return f
}

func (f Frequency) dueOn(date, created string) bool {
	switch f.Type {
	case "weekly":
		if len(f.Days) == 0 {
			return true
		}
		t, err := time.ParseInLocation(util.DateLayout, date, time.Local)
		if err != nil {
			return false
		}
		wd := int(t.Weekday())
		if wd == 0 {
			wd = 7
		}
		for _, d := range f.Days {
			if d == wd {
				return true
			}
		}
		return false
	case "interval":
		diff := util.DaysBetween(created, date)
		if diff < 0 {
			return false
		}
		step := f.Interval
		if step < 1 {
			step = 1
		}
		return diff%step == 0
	default:
		return true
	}
}
