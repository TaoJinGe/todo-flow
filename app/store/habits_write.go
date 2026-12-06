package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/db"
	"github.com/TaoJinGe/todo-flow/app/model"
	"github.com/TaoJinGe/todo-flow/app/util"
	"github.com/google/uuid"
)

// Create 创建习惯。
func (s *HabitStore) Create(h model.Habit) (model.Habit, error) {
	now := db.Now()
	h.ID = uuid.NewString()
	h.Name = strings.TrimSpace(h.Name)
	if h.Name == "" {
		return model.Habit{}, fmt.Errorf("习惯名称不能为空")
	}
	if h.Color == "" {
		h.Color = "#22c55e"
	}
	if h.Icon == "" {
		h.Icon = "check"
	}
	if h.Goal <= 0 {
		h.Goal = 1
	}
	if h.Frequency == "" {
		h.Frequency = `{"type":"daily"}`
	}
	h.CreatedAt, h.UpdatedAt, h.Version = now, now, 1
	err := s.db.Tx(func(tx *sql.Tx) error {
		if h.SortOrder == 0 {
			var maxV sql.NullFloat64
			if err := tx.QueryRow(`SELECT MAX(sort_order) FROM habits WHERE deleted_at = ''`).Scan(&maxV); err != nil {
				return err
			}
			h.SortOrder = maxV.Float64 + 1000
		}
		if _, err := tx.Exec(`INSERT INTO habits(id, name, icon, color, frequency, goal, reminder_time,
			archived, sort_order, created_at, updated_at, version) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
			h.ID, h.Name, h.Icon, h.Color, h.Frequency, h.Goal, h.ReminderTime, boolInt(h.Archived),
			h.SortOrder, h.CreatedAt, h.UpdatedAt, h.Version); err != nil {
			return err
		}
		return s.recordHabit(tx, h)
	})
	return h, err
}

// Update 更新习惯。
func (s *HabitStore) Update(h model.Habit) (model.Habit, error) {
	if h.ID == "" {
		return model.Habit{}, fmt.Errorf("缺少习惯 ID")
	}
	now := db.Now()
	err := s.db.Tx(func(tx *sql.Tx) error {
		h.UpdatedAt = now
		h.Version++
		if _, err := tx.Exec(`UPDATE habits SET name=?, icon=?, color=?, frequency=?, goal=?,
			reminder_time=?, archived=?, sort_order=?, updated_at=?, version=? WHERE id=? AND deleted_at = ''`,
			h.Name, h.Icon, h.Color, h.Frequency, h.Goal, h.ReminderTime, boolInt(h.Archived),
			h.SortOrder, h.UpdatedAt, h.Version, h.ID); err != nil {
			return err
		}
		return s.recordHabit(tx, h)
	})
	return h, err
}

// Delete 软删除习惯及其打卡记录，并记录同步变更。
func (s *HabitStore) Delete(id string) error {
	now := db.Now()
	return s.db.Tx(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT id, habit_id, date, count, note, created_at, updated_at, version
			FROM habit_logs WHERE habit_id=? AND deleted_at=''`, id)
		if err != nil {
			return err
		}
		logs := []model.HabitLog{}
		for rows.Next() {
			var l model.HabitLog
			if err := rows.Scan(&l.ID, &l.HabitID, &l.Date, &l.Count, &l.Note, &l.CreatedAt, &l.UpdatedAt, &l.Version); err != nil {
				rows.Close()
				return err
			}
			logs = append(logs, l)
		}
		rows.Close()
		if _, err := tx.Exec(`UPDATE habits SET deleted_at=?, updated_at=?, version=version+1 WHERE id=?`, now, now, id); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE habit_logs SET deleted_at=?, updated_at=?, version=version+1 WHERE habit_id=? AND deleted_at=''`, now, now, id); err != nil {
			return err
		}
		var habit model.Habit
		var archived int
		if err := tx.QueryRow(`SELECT id, name, icon, color, frequency, goal, reminder_time, archived,
			sort_order, created_at, updated_at, deleted_at, version FROM habits WHERE id = ?`, id).
			Scan(&habit.ID, &habit.Name, &habit.Icon, &habit.Color, &habit.Frequency, &habit.Goal,
				&habit.ReminderTime, &archived, &habit.SortOrder, &habit.CreatedAt, &habit.UpdatedAt,
				&habit.DeletedAt, &habit.Version); err != nil {
			return err
		}
		habit.Archived = archived == 1
		if err := s.recordHabit(tx, habit); err != nil {
			return err
		}
		for _, l := range logs {
			l.DeletedAt = now
			l.UpdatedAt = now
			l.Version++
			raw, err := marshalJSON(l)
			if err != nil {
				return err
			}
			if err := s.changes.Add(tx, "habit_log", l.ID, "upsert", raw); err != nil {
				return err
			}
		}
		return nil
	})
}

// Log 记录或撤销某天打卡（count<=0 表示取消）。
func (s *HabitStore) Log(habitID, date string, count int, note string) (model.HabitLog, error) {
	if !util.IsValidDate(date) {
		return model.HabitLog{}, fmt.Errorf("日期格式无效")
	}
	var result model.HabitLog
	err := s.db.Tx(func(tx *sql.Tx) error {
		now := db.Now()
		existing := model.HabitLog{}
		var deleted string
		err := tx.QueryRow(`SELECT id, habit_id, date, count, note, created_at, updated_at, deleted_at, version
			FROM habit_logs WHERE habit_id = ? AND date = ?`, habitID, date).
			Scan(&existing.ID, &existing.HabitID, &existing.Date, &existing.Count, &existing.Note,
				&existing.CreatedAt, &existing.UpdatedAt, &deleted, &existing.Version)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if count <= 0 {
			if err == nil {
				if _, err := tx.Exec(`UPDATE habit_logs SET deleted_at=?, updated_at=?, version=version+1 WHERE id=?`, now, now, existing.ID); err != nil {
					return err
				}
				existing.DeletedAt = now
				raw, _ := marshalJSON(existing)
				return s.changes.Add(tx, "habit_log", existing.ID, "upsert", raw)
			}
			return nil
		}
		if err == sql.ErrNoRows {
			result = model.HabitLog{ID: uuid.NewString(), HabitID: habitID, Date: date, Count: count,
				Note: note, CreatedAt: now, UpdatedAt: now, Version: 1}
			if _, err := tx.Exec(`INSERT INTO habit_logs(id, habit_id, date, count, note, created_at, updated_at, version)
				VALUES(?,?,?,?,?,?,?,?)`, result.ID, result.HabitID, result.Date, result.Count, result.Note,
				result.CreatedAt, result.UpdatedAt, result.Version); err != nil {
				return err
			}
		} else {
			result = existing
			result.Count = count
			result.Note = note
			result.DeletedAt = ""
			result.UpdatedAt = now
			result.Version++
			if _, err := tx.Exec(`UPDATE habit_logs SET count=?, note=?, deleted_at='', updated_at=?, version=? WHERE id=?`,
				result.Count, result.Note, result.UpdatedAt, result.Version, result.ID); err != nil {
				return err
			}
		}
		raw, err := marshalJSON(result)
		if err != nil {
			return err
		}
		return s.changes.Add(tx, "habit_log", result.ID, "upsert", raw)
	})
	return result, err
}

// Logs 返回习惯在日期范围内的打卡记录。
func (s *HabitStore) Logs(habitID, from, to string) ([]model.HabitLog, error) {
	rows, err := s.db.SQL.Query(`SELECT id, habit_id, date, count, note, created_at, updated_at, deleted_at, version
		FROM habit_logs WHERE habit_id = ? AND deleted_at = '' AND date >= ? AND date <= ? ORDER BY date`,
		habitID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.HabitLog{}
	for rows.Next() {
		var l model.HabitLog
		if err := rows.Scan(&l.ID, &l.HabitID, &l.Date, &l.Count, &l.Note, &l.CreatedAt,
			&l.UpdatedAt, &l.DeletedAt, &l.Version); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *HabitStore) recordHabit(tx *sql.Tx, h model.Habit) error {
	raw, err := marshalJSON(h)
	if err != nil {
		return err
	}
	return s.changes.Add(tx, "habit", h.ID, "upsert", raw)
}
