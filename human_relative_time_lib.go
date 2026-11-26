// Package humanrelativetimelib formats time differences into human-readable relative phrases.
package humanrelativetimelib

import (
	"fmt"
	"math"
	"time"
)

// Thresholds defines the boundaries (in seconds) used to decide which unit to use.
// A value is formatted with the largest unit whose threshold it meets or exceeds.
// The zero value is not useful; use DefaultThresholds or construct your own.
type Thresholds struct {
	// Minute is the number of seconds at which we switch from seconds to minutes.
	Minute float64
	// Hour is the number of seconds at which we switch from minutes to hours.
	Hour float64
	// Day is the number of seconds at which we switch from hours to days.
	Day float64
	// Month is the number of seconds at which we switch from days to months.
	Month float64
	// Year is the number of seconds at which we switch from months to years.
	Year float64
}

// DefaultThresholds returns a Thresholds with conventional boundaries:
// 60 seconds in a minute, 3600 in an hour, 86400 in a day, 30 days in a month,
// and 365 days in a year.
func DefaultThresholds() Thresholds {
	return Thresholds{
		Minute: 60,
		Hour:   3600,
		Day:    86400,
		Month:  30 * 86400,
		Year:   365 * 86400,
	}
}

// Formatter turns time differences into relative phrases such as "3 hours ago"
// or "in 2 days". It holds a clock function so that tests can supply a fake
// clock without sleeping or depending on wall time.
type Formatter struct {
	Thresholds Thresholds
	// Now returns the current time. If nil, time.Now is used.
	Now func() time.Time
}

// NewFormatter returns a Formatter using the provided thresholds and clock.
// If now is nil, time.Now is used.
func NewFormatter(t Thresholds, now func() time.Time) *Formatter {
	if now == nil {
		now = time.Now
	}
	return &Formatter{Thresholds: t, Now: now}
}

// Format returns a phrase describing the difference between now and t.
// If t is before now, the phrase is in the past ("3 hours ago");
// if t is after now, the phrase is in the future ("in 2 days").
// The difference is rounded to the nearest whole unit.
func (f *Formatter) Format(t time.Time) string {
	now := f.Now()
	diff := now.Sub(t)
	return f.formatDuration(diff)
}

// FormatDuration is like Format but takes a duration directly.
// A positive duration means the event is in the past.
func (f *Formatter) FormatDuration(d time.Duration) string {
	return f.formatDuration(d)
}

func (f *Formatter) formatDuration(d time.Duration) string {
	seconds := d.Seconds()
	suffix := "ago"
	if seconds < 0 {
		suffix = ""
		seconds = -seconds
	}

	// Pick the largest unit whose threshold the absolute value meets.
	unit := "second"
	value := seconds
	if seconds >= f.Thresholds.Year {
		unit = "year"
		value = seconds / f.Thresholds.Year
	} else if seconds >= f.Thresholds.Month {
		unit = "month"
		value = seconds / f.Thresholds.Month
	} else if seconds >= f.Thresholds.Day {
		unit = "day"
		value = seconds / f.Thresholds.Day
	} else if seconds >= f.Thresholds.Hour {
		unit = "hour"
		value = seconds / f.Thresholds.Hour
	} else if seconds >= f.Thresholds.Minute {
		unit = "minute"
		value = seconds / f.Thresholds.Minute
	}

	// Round to nearest whole unit. Use math.Round for halves away from zero.
	n := int(math.Round(value))
	// Guard against rounding to zero when the value is just below the next unit.
	if n == 0 {
		n = 1
	}

	plural := ""
	if n != 1 {
		plural = "s"
	}

	if suffix == "ago" {
		return fmt.Sprintf("%d %s%s ago", n, unit, plural)
	}
	return fmt.Sprintf("in %d %s%s", n, unit, plural)
}
