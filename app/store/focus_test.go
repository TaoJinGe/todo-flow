package store_test

import (
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

func newStatsForFixture(f *fixture) *store.StatsStore {
	return store.NewStatsStore(f.database, f.habits)
}

func TestHabitCheckInAndStreak(t *testing.T) {
	f := newFixture(t)
	habit, err := f.habits.Create(model.Habit{Name: "喝水", Frequency: `{"type":"daily"}`, Goal: 2})
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}
	today := util.Today()
	if _, err := f.habits.Log(habit.ID, today, 2, ""); err != nil {
		t.Fatalf("log: %v", err)
	}
	if _, err := f.habits.Log(habit.ID, util.AddDays(today, -1), 1, ""); err != nil {
		t.Fatalf("log yesterday: %v", err)
	}
	list, err := f.habits.List(today)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 habit, got %d", len(list))
	}
	if list[0].TodayCount != 2 || list[0].Streak != 2 {
		t.Fatalf("unexpected habit stats: %+v", list[0])
	}
	if _, err := f.habits.Log(habit.ID, today, 0, ""); err != nil {
		t.Fatalf("undo log: %v", err)
	}
	logs, err := f.habits.Logs(habit.ID, util.AddDays(today, -2), today)
	if err != nil {
		t.Fatalf("logs: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected only yesterday log, got %d", len(logs))
	}
}

func TestFocusSessionSaveAndList(t *testing.T) {
	f := newFixture(t)
	now := time.Now().UTC()
	session, err := f.focus.Save(model.FocusSession{
		Mode:           "pomodoro",
		PlannedSeconds: 1500,
		ActualSeconds:  1200,
		StartedAt:      now.Format(time.RFC3339),
		EndedAt:        now.Format(time.RFC3339),
		Completed:      true,
	})
	if err != nil {
		t.Fatalf("save focus: %v", err)
	}
	if session.ID == "" {
		t.Fatal("focus id missing")
	}
	today := util.Today()
	sessions, err := f.focus.List(today, today)
	if err != nil {
		t.Fatalf("list focus: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ActualSeconds != 1200 {
		t.Fatalf("unexpected focus list: %+v", sessions)
	}
	if err := f.focus.Delete(session.ID); err != nil {
		t.Fatalf("delete focus: %v", err)
	}
	sessions, _ = f.focus.List(today, today)
	if len(sessions) != 0 {
		t.Fatal("focus session not deleted")
	}
}

func TestStatsOverview(t *testing.T) {
	f := newFixture(t)
	stats := newStatsForFixture(f)
	task, _ := f.tasks.Create(model.TaskInput{Title: str("完成的任务")}, true)
	if _, err := f.tasks.SetStatus(task.ID, true); err != nil {
		t.Fatalf("complete: %v", err)
	}
	overview, err := stats.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if overview.CompletedToday != 1 {
		t.Fatalf("expected 1 completed today, got %d", overview.CompletedToday)
	}
	trend, err := stats.Trend(7)
	if err != nil {
		t.Fatalf("trend: %v", err)
	}
	if len(trend) != 7 {
		t.Fatalf("expected 7 trend points, got %d", len(trend))
	}
	if trend[6].Done != 1 {
		t.Fatalf("expected today done=1, got %+v", trend[6])
	}
}
