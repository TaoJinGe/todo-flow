// Package repeat 实现重复任务的下一次日期计算。
// 规则存储为 JSON：{"freq":"daily|weekday|weekly|monthly|yearly","interval":1,"byWeekday":[1..7],"until":"YYYY-MM-DD"}
package repeat

import (
	"encoding/json"
	"time"

	"github.com/TaoJinGe/todo-flow/app/util"
)

// Rule 是重复规则。
type Rule struct {
	Freq      string `json:"freq"`
	Interval  int    `json:"interval"`
	ByWeekday []int  `json:"byWeekday"`
	Until     string `json:"until"`
}

// Parse 解析规则 JSON，空字符串返回 nil。
func Parse(raw string) (*Rule, error) {
	if raw == "" {
		return nil, nil
	}
	var r Rule
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, err
	}
	if r.Interval <= 0 {
		r.Interval = 1
	}
	return &r, nil
}

// Next 计算下一次日期。base 为当前到期日期，缺失时用今天。
// 返回空字符串表示不再重复。
func Next(r *Rule, base string) string {
	if r == nil || r.Freq == "" || r.Freq == "none" {
		return ""
	}
	if !util.IsValidDate(base) {
		base = util.Today()
	}
	t, err := time.ParseInLocation(util.DateLayout, base, time.Local)
	if err != nil {
		return ""
	}
	var next time.Time
	switch r.Freq {
	case "daily":
		next = t.AddDate(0, 0, maxInt(r.Interval, 1))
	case "weekday":
		next = nextWeekday(t)
	case "weekly":
		next = nextWeekly(t, r)
	case "monthly":
		next = addMonthsClamped(t, maxInt(r.Interval, 1))
	case "yearly":
		next = addYearsClamped(t, maxInt(r.Interval, 1))
	default:
		return ""
	}
	result := next.Format(util.DateLayout)
	if r.Until != "" && result > r.Until {
		return ""
	}
	return result
}

func nextWeekday(t time.Time) time.Time {
	next := t.AddDate(0, 0, 1)
	for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func nextWeekly(t time.Time, r *Rule) time.Time {
	days := r.ByWeekday
	if len(days) == 0 {
		return t.AddDate(0, 0, 7*maxInt(r.Interval, 1))
	}
	set := map[int]bool{}
	for _, d := range days {
		if d >= 1 && d <= 7 {
			set[d] = true
		}
	}
	candidate := t.AddDate(0, 0, 1)
	for i := 0; i < 370; i++ {
		wd := int(candidate.Weekday())
		if wd == 0 {
			wd = 7
		}
		if set[wd] {
			return candidate
		}
		candidate = candidate.AddDate(0, 0, 1)
	}
	return t.AddDate(0, 0, 7)
}

func addMonthsClamped(t time.Time, months int) time.Time {
	day := t.Day()
	target := time.Date(t.Year(), t.Month()+time.Month(months), 1, 0, 0, 0, 0, t.Location())
	last := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
	if day > last {
		day = last
	}
	return time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, t.Location())
}

func addYearsClamped(t time.Time, years int) time.Time {
	target := time.Date(t.Year()+years, t.Month(), 1, 0, 0, 0, 0, t.Location())
	last := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, t.Location())
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
