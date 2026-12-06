package service

import (
	"github.com/TaoJinGe/todo-flow/app/core"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/store"
	"github.com/TaoJinGe/todo-flow/app/util"
)

// HabitService 是习惯与打卡的绑定服务。
type HabitService struct {
	habits *store.HabitStore
	hub    *core.Hub
}

// NewHabitService 创建习惯服务。
func NewHabitService(habits *store.HabitStore, hub *core.Hub) *HabitService {
	return &HabitService{habits: habits, hub: hub}
}

// List 返回习惯及其统计。
func (s *HabitService) List(date string) ([]model.Habit, error) {
	return s.habits.List(date)
}

// Create 创建习惯。
func (s *HabitService) Create(h model.Habit) (model.Habit, error) {
	result, err := s.habits.Create(h)
	if err != nil {
		return model.Habit{}, err
	}
	s.hub.Emit(core.EventTasksChanged, nil)
	return result, nil
}

// Update 更新习惯。
func (s *HabitService) Update(h model.Habit) (model.Habit, error) {
	result, err := s.habits.Update(h)
	if err != nil {
		return model.Habit{}, err
	}
	s.hub.Emit(core.EventTasksChanged, nil)
	return result, nil
}

// Delete 删除习惯。
func (s *HabitService) Delete(id string) error {
	if err := s.habits.Delete(id); err != nil {
		return err
	}
	s.hub.Emit(core.EventTasksChanged, nil)
	return nil
}

// Toggle 切换某天打卡状态（默认今天）。
func (s *HabitService) Toggle(habitID, date string) (model.HabitLog, error) {
	if !util.IsValidDate(date) {
		date = util.Today()
	}
	logs, err := s.habits.Logs(habitID, date, date)
	if err != nil {
		return model.HabitLog{}, err
	}
	count := 1
	note := ""
	if len(logs) > 0 && logs[0].Count > 0 {
		count = 0
		note = logs[0].Note
	}
	result, err := s.habits.Log(habitID, date, count, note)
	if err != nil {
		return model.HabitLog{}, err
	}
	s.hub.Emit(core.EventTasksChanged, nil)
	return result, nil
}

// Log 直接写入打卡次数（0 表示取消）。
func (s *HabitService) Log(habitID, date string, count int, note string) (model.HabitLog, error) {
	result, err := s.habits.Log(habitID, date, count, note)
	if err != nil {
		return model.HabitLog{}, err
	}
	s.hub.Emit(core.EventTasksChanged, nil)
	return result, nil
}

// Logs 返回打卡历史。
func (s *HabitService) Logs(habitID, from, to string) ([]model.HabitLog, error) {
	return s.habits.Logs(habitID, from, to)
}
