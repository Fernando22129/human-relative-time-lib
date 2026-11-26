package humanrelativetimelib

import (
	"testing"
	"time"
)

func TestFormatPast(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	f := NewFormatter(DefaultThresholds(), func() time.Time { return now })

	cases := []struct {
		t    time.Time
		want string
	}{
		{now.Add(-3 * time.Second), "3 seconds ago"},
		{now.Add(-1 * time.Minute), "1 minute ago"},
		{now.Add(-2 * time.Hour), "2 hours ago"},
		{now.Add(-3 * 24 * time.Hour), "3 days ago"},
		{now.Add(-2 * 30 * 24 * time.Hour), "2 months ago"},
		{now.Add(-5 * 365 * 24 * time.Hour), "5 years ago"},
	}
	for _, c := range cases {
		got := f.Format(c.t)
		if got != c.want {
			t.Errorf("Format(%v) = %q, want %q", c.t, got, c.want)
		}
	}
}

func TestFormatFuture(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	f := NewFormatter(DefaultThresholds(), func() time.Time { return now })

	cases := []struct {
		t    time.Time
		want string
	}{
		{now.Add(3 * time.Second), "in 3 seconds"},
		{now.Add(1 * time.Minute), "in 1 minute"},
		{now.Add(2 * time.Hour), "in 2 hours"},
		{now.Add(3 * 24 * time.Hour), "in 3 days"},
		{now.Add(2 * 30 * 24 * time.Hour), "in 2 months"},
		{now.Add(5 * 365 * 24 * time.Hour), "in 5 years"},
	}
	for _, c := range cases {
		got := f.Format(c.t)
		if got != c.want {
			t.Errorf("Format(%v) = %q, want %q", c.t, got, c.want)
		}
	}
}

func TestRounding(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	f := NewFormatter(DefaultThresholds(), func() time.Time { return now })

	// 90 seconds is 1.5 minutes, rounds to 2 minutes.
	got := f.Format(now.Add(-90 * time.Second))
	want := "2 minutes ago"
	if got != want {
		t.Errorf("Format(90s ago) = %q, want %q", got, want)
	}

	// 29 seconds is 0.483 minutes, but below the minute threshold so stays seconds.
	got = f.Format(now.Add(-29 * time.Second))
	want = "29 seconds ago"
	if got != want {
		t.Errorf("Format(29s ago) = %q, want %q", got, want)
	}

	// 30 seconds is exactly at the minute threshold? No, threshold is 60.
	// 59 seconds stays seconds.
	got = f.Format(now.Add(-59 * time.Second))
	want = "59 seconds ago"
	if got != want {
		t.Errorf("Format(59s ago) = %q, want %q", got, want)
	}

	// 60 seconds becomes 1 minute.
	got = f.Format(now.Add(-60 * time.Second))
	want = "1 minute ago"
	if got != want {
		t.Errorf("Format(60s ago) = %q, want %q", got, want)
	}
}

func TestCustomThresholds(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	th := Thresholds{
		Minute: 10,
		Hour:   100,
		Day:    1000,
		Month:  10000,
		Year:   100000,
	}
	f := NewFormatter(th, func() time.Time { return now })

	// 5 seconds is below minute threshold.
	got := f.Format(now.Add(-5 * time.Second))
	want := "5 seconds ago"
	if got != want {
		t.Errorf("Format(5s ago) = %q, want %q", got, want)
	}

	// 15 seconds is above minute threshold but below hour.
	got = f.Format(now.Add(-15 * time.Second))
	want = "2 minutes ago" // 15/10 = 1.5 -> 2
	if got != want {
		t.Errorf("Format(15s ago) = %q, want %q", got, want)
	}

	// 150 seconds is above hour threshold? No, hour=100, so 150/100 = 1.5 -> 2 hours.
	got = f.Format(now.Add(-150 * time.Second))
	want = "2 hours ago"
	if got != want {
		t.Errorf("Format(150s ago) = %q, want %q", got, want)
	}
}

func TestFormatDuration(t *testing.T) {
	f := NewFormatter(DefaultThresholds(), nil) // clock not used by FormatDuration

	got := f.FormatDuration(3 * time.Hour)
	want := "3 hours ago"
	if got != want {
		t.Errorf("FormatDuration(3h) = %q, want %q", got, want)
	}

	got = f.FormatDuration(-2 * time.Hour)
	want = "in 2 hours"
	if got != want {
		t.Errorf("FormatDuration(-2h) = %q, want %q", got, want)
	}
}

func TestZeroDuration(t *testing.T) {
	f := NewFormatter(DefaultThresholds(), nil)
	got := f.FormatDuration(0)
	want := "1 second ago" // rounding guard: 0 seconds becomes 1 second
	if got != want {
		t.Errorf("FormatDuration(0) = %q, want %q", got, want)
	}
}
