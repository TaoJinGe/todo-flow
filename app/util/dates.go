// Package util 提供日期与本地时间处理工具。
// 约定：日期使用 YYYY-MM-DD（本地日历日），时间戳使用 UTC RFC3339。
package util

import "time"

// DateLayout 是日历日期格式。
const DateLayout = "2006-01-02"

// TimeLayout 是分钟级时间格式。
const TimeLayout = "15:04"

// Today 返回本地时区的今天日期字符串。
func Today() string {
	return time.Now().Format(DateLayout)
}

// Tomorrow 返回本地时区的明天日期字符串。
func Tomorrow() string {
	return time.Now().AddDate(0, 0, 1).Format(DateLayout)
}

// DateOf 返回 t 的本地日历日期字符串。
func DateOf(t time.Time) string {
	return t.Format(DateLayout)
}

// AddDays 在日期字符串上加减天数，解析失败返回原值。
func AddDays(date string, days int) string {
	t, err := time.ParseInLocation(DateLayout, date, time.Local)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, days).Format(DateLayout)
}

// DaysBetween 返回两个日期相差天数（b - a），解析失败返回 0。
func DaysBetween(a, b string) int {
	ta, err1 := time.ParseInLocation(DateLayout, a, time.Local)
	tb, err2 := time.ParseInLocation(DateLayout, b, time.Local)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

// IsValidDate 判断是否为合法 YYYY-MM-DD。
func IsValidDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.ParseInLocation(DateLayout, s, time.Local)
	return err == nil
}

// IsValidTime 判断是否为合法 HH:mm。
func IsValidTime(s string) bool {
	if len(s) != 5 {
		return false
	}
	_, err := time.ParseInLocation(TimeLayout, s, time.Local)
	return err == nil
}

// DateAt 把日期与时间组合为本地时间，缺少时间时默认 09:00。
func DateAt(date, clock string) (time.Time, error) {
	if clock == "" {
		clock = "09:00"
	}
	return time.ParseInLocation(DateLayout+" "+TimeLayout, date+" "+clock, time.Local)
}

// RemindAtFrom 根据到期日期、时间与提前分钟数计算提醒绝对时间（UTC RFC3339）。
// offsetMinutes > 0 表示提前多少分钟；0 表示到期时刻；-1 表示自定义绝对时间。
func RemindAtFrom(dueDate, dueTime string, offsetMinutes int) string {
	if dueDate == "" {
		return ""
	}
	base, err := DateAt(dueDate, dueTime)
	if err != nil {
		return ""
	}
	if offsetMinutes > 0 {
		base = base.Add(-time.Duration(offsetMinutes) * time.Minute)
	}
	return base.UTC().Format(time.RFC3339)
}

// NowUTC 返回当前 UTC 时间戳字符串。
func NowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// ParseUTC 解析 RFC3339 时间戳。
func ParseUTC(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}

// StartOfWeek 返回所在周的第一天（weekStart: 1=周一 ... 7=周日）。
func StartOfWeek(t time.Time, weekStart int) time.Time {
	if weekStart < 1 || weekStart > 7 {
		weekStart = 1
	}
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	delta := (wd - weekStart + 7) % 7
	d := t.AddDate(0, 0, -delta)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, t.Location())
}
