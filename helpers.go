package nbp

import (
	"fmt"
	"time"
)

// FormatDate formats a [time.Time] as the ISO 8601 date string ("YYYY-MM-DD")
// expected by NBP path parameters. Only the calendar date is used; the
// time-of-day and location components are ignored.
func FormatDate(t time.Time) string {
	return t.Format(dateFormat)
}

// ParseDate parses an NBP date string ("YYYY-MM-DD") into a [time.Time] in
// UTC. Returned errors wrap [time.ParseError] from the standard library.
func ParseDate(s string) (time.Time, error) {
	t, err := time.Parse(dateFormat, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("nbp: invalid date %q: %w", s, err)
	}
	return t, nil
}

// String returns a pointer to the given string value.
func String(v string) *string { return &v }

// Int returns a pointer to the given int value.
func Int(v int) *int { return &v }

// Float64 returns a pointer to the given float64 value.
func Float64(v float64) *float64 { return &v }

// Bool returns a pointer to the given bool value.
func Bool(v bool) *bool { return &v }

// Time returns a pointer to the given time.Time value.
func Time(v time.Time) *time.Time { return &v }
