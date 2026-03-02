package jira

import (
	"fmt"
	"time"
)

// TimeRangeOp defines time comparison operators.
type TimeRangeOp string

const (
	// TimeAfter matches times after the given date (exclusive)
	TimeAfter TimeRangeOp = ">"
	// TimeAfterOrEqual matches times on or after the given date
	TimeAfterOrEqual TimeRangeOp = ">="
	// TimeBefore matches times before the given date (exclusive)
	TimeBefore TimeRangeOp = "<"
	// TimeBeforeOrEqual matches times on or before the given date
	TimeBeforeOrEqual TimeRangeOp = "<="
	// TimeBetween matches times between From and To (inclusive)
	TimeBetween TimeRangeOp = "between"
	// TimeEquals matches times on the exact date
	TimeEquals TimeRangeOp = "="
)

// TimeRange defines a flexible time filter.
type TimeRange struct {
	Op   TimeRangeOp
	From time.Time
	To   time.Time // Only used for TimeBetween
}

// After creates a filter for times after the given date.
func After(t time.Time) TimeRange {
	return TimeRange{Op: TimeAfter, From: t}
}

// AfterOrEqual creates a filter for times on or after the given date.
func AfterOrEqual(t time.Time) TimeRange {
	return TimeRange{Op: TimeAfterOrEqual, From: t}
}

// Before creates a filter for times before the given date.
func Before(t time.Time) TimeRange {
	return TimeRange{Op: TimeBefore, From: t}
}

// BeforeOrEqual creates a filter for times on or before the given date.
func BeforeOrEqual(t time.Time) TimeRange {
	return TimeRange{Op: TimeBeforeOrEqual, From: t}
}

// Between creates a filter for times between from and to (inclusive).
func Between(from, to time.Time) TimeRange {
	return TimeRange{Op: TimeBetween, From: from, To: to}
}

// OnDate creates a filter for times on a specific date.
func OnDate(t time.Time) TimeRange {
	return TimeRange{Op: TimeEquals, From: t}
}

// LastNDays creates a filter for the last n days.
func LastNDays(n int) TimeRange {
	return TimeRange{Op: TimeAfterOrEqual, From: time.Now().AddDate(0, 0, -n)}
}

// Matches returns true if the given time matches this filter.
func (tr TimeRange) Matches(t time.Time) bool {
	if tr.Op == "" {
		return true // No filter
	}

	// Normalize to start of day for date comparisons
	tDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	fromDate := time.Date(tr.From.Year(), tr.From.Month(), tr.From.Day(), 0, 0, 0, 0, tr.From.Location())

	switch tr.Op {
	case TimeAfter:
		return tDate.After(fromDate)
	case TimeAfterOrEqual:
		return !tDate.Before(fromDate)
	case TimeBefore:
		return tDate.Before(fromDate)
	case TimeBeforeOrEqual:
		return !tDate.After(fromDate)
	case TimeBetween:
		toDate := time.Date(tr.To.Year(), tr.To.Month(), tr.To.Day(), 0, 0, 0, 0, tr.To.Location())
		return !tDate.Before(fromDate) && !tDate.After(toDate)
	case TimeEquals:
		return tDate.Equal(fromDate)
	}
	return true
}

// JQL returns the JQL fragment for this time range filter.
func (tr TimeRange) JQL(field string) string {
	if tr.Op == "" {
		return ""
	}

	format := "2006-01-02"
	switch tr.Op {
	case TimeAfter:
		return fmt.Sprintf("%s > '%s'", field, tr.From.Format(format))
	case TimeAfterOrEqual:
		return fmt.Sprintf("%s >= '%s'", field, tr.From.Format(format))
	case TimeBefore:
		return fmt.Sprintf("%s < '%s'", field, tr.From.Format(format))
	case TimeBeforeOrEqual:
		return fmt.Sprintf("%s <= '%s'", field, tr.From.Format(format))
	case TimeBetween:
		return fmt.Sprintf("%s >= '%s' AND %s <= '%s'", field, tr.From.Format(format), field, tr.To.Format(format))
	case TimeEquals:
		return fmt.Sprintf("%s = '%s'", field, tr.From.Format(format))
	}
	return ""
}
