package store

import (
	"time"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// StatsStore 负责统计查询。
type StatsStore struct {
	db     *db.DB
	habits *HabitStore
}

// NewStatsStore 创建统计仓储。
func NewStatsStore(d *db.DB, habits *HabitStore) *StatsStore {
	return &StatsStore{db: d, habits: habits}
}

// Overview 返回统计概览。
func (s *StatsStore) Overview() (model.StatsOverview, error) {
	var o model.StatsOverview
	today := util.Today()
	weekStart := util.StartOfWeek(time.Now(), 1).Format(util.DateLayout)
	monthStart := today[:8] + "01"
	doneByDate, err := s.completedByLocalDate(util.AddDays(today, -400))
	if err != nil {
		return o, err
	}
	for date, n := range doneByDate {
		if date == today {
			o.CompletedToday = n
		}
		if date >= weekStart {
			o.CompletedThisWeek += n
		}
		if date >= monthStart {
			o.CompletedThisMonth += n
		}
	}
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND status='todo' AND created_at >= ?`,
		localStartUTC(today)).Scan(&o.CreatedToday); err != nil {
		return o, err
	}
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND due_date<>'' AND due_date < ?`,
		today).Scan(&o.Overdue); err != nil {
		return o, err
	}
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo'`).
		Scan(&o.Active); err != nil {
		return o, err
	}
	total := o.Active + o.CompletedThisMonth
	if total > 0 {
		o.CompletionRate = float64(o.CompletedThisMonth) / float64(total) * 100
	}
	focusByDate, err := s.focusByLocalDate(util.AddDays(today, -400))
	if err != nil {
		return o, err
	}
	o.FocusMinutesToday = focusByDate[today]
	for date, mins := range focusByDate {
		if date >= weekStart {
			o.FocusMinutesWeek += mins
		}
	}
	o.HabitRate, o.StreakDays, err = s.habitSummary(today)
	if err != nil {
		return o, err
	}
	return o, nil
}

// Trend 返回最近 days 天的完成、专注与习惯趋势。
func (s *StatsStore) Trend(days int) ([]model.TrendPoint, error) {
	if days <= 0 || days > 366 {
		days = 30
	}
	today := util.Today()
	start := util.AddDays(today, -(days - 1))
	done, err := s.completedByLocalDate(start)
	if err != nil {
		return nil, err
	}
	focus, err := s.focusByLocalDate(start)
	if err != nil {
		return nil, err
	}
	habits, err := s.habitsByDate(start, today)
	if err != nil {
		return nil, err
	}
	out := make([]model.TrendPoint, 0, days)
	for d := start; d <= today; d = util.AddDays(d, 1) {
		out = append(out, model.TrendPoint{Date: d, Done: done[d], Focus: focus[d], Habits: habits[d]})
	}
	return out, nil
}

func (s *StatsStore) completedByLocalDate(from string) (map[string]int, error) {
	rows, err := s.db.SQL.Query(`SELECT completed_at FROM tasks WHERE deleted_at='' AND status='done' AND completed_at <> '' AND completed_at >= ?`,
		localStartUTC(from))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var ts string
		if err := rows.Scan(&ts); err != nil {
			return nil, err
		}
		if local, err := time.Parse(time.RFC3339, ts); err == nil {
			out[local.Local().Format(util.DateLayout)]++
		}
	}
	return out, rows.Err()
}

func (s *StatsStore) focusByLocalDate(from string) (map[string]int, error) {
	rows, err := s.db.SQL.Query(`SELECT started_at, actual_seconds FROM focus_sessions WHERE deleted_at='' AND started_at >= ?`,
		localStartUTC(from))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var ts string
		var secs int
		if err := rows.Scan(&ts, &secs); err != nil {
			return nil, err
		}
		if local, err := time.Parse(time.RFC3339, ts); err == nil {
			out[local.Local().Format(util.DateLayout)] += secs / 60
		}
	}
	return out, rows.Err()
}

func (s *StatsStore) habitsByDate(from, to string) (map[string]int, error) {
	rows, err := s.db.SQL.Query(`SELECT date, COUNT(*) FROM habit_logs
		WHERE deleted_at='' AND count > 0 AND date >= ? AND date <= ? GROUP BY date`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var d string
		var n int
		if err := rows.Scan(&d, &n); err != nil {
			return nil, err
		}
		out[d] = n
	}
	return out, rows.Err()
}

func (s *StatsStore) habitSummary(today string) (float64, int, error) {
	habits, err := s.habits.List(today)
	if err != nil {
		return 0, 0, err
	}
	if len(habits) == 0 {
		return 0, 0, nil
	}
	sum := 0.0
	maxStreak := 0
	for _, h := range habits {
		if h.Archived {
			continue
		}
		sum += h.CompletionRate
		if h.Streak > maxStreak {
			maxStreak = h.Streak
		}
	}
	return sum / float64(len(habits)), maxStreak, nil
}
