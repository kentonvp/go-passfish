package ui

import (
	"testing"
	"time"
)

func TestAgo(t *testing.T) {
	now := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.Local)
	tests := []struct {
		elapsed time.Duration
		want    string
	}{
		{-time.Minute, "just now"},
		{0, "just now"},
		{59 * time.Second, "just now"},
		{time.Minute, "1m ago"},
		{59 * time.Minute, "59m ago"},
		{time.Hour, "1h ago"},
		{23 * time.Hour, "23h ago"},
		{day, "1d ago"},
		{13 * day, "13d ago"},
		{2 * week, "2w ago"},
		{8*week - time.Second, "7w ago"},
	}
	for _, tt := range tests {
		if got := ago(now.Add(-tt.elapsed), now); got != tt.want {
			t.Errorf("ago(now - %v) = %q, want %q", tt.elapsed, got, tt.want)
		}
	}
}

func TestAgoShowsMonthAfterEightWeeks(t *testing.T) {
	now := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.Local)
	then := time.Date(2025, time.March, 10, 12, 0, 0, 0, time.Local)

	if got := ago(then, now); got != "Mar 2025" {
		t.Errorf("ago() = %q, want %q", got, "Mar 2025")
	}
	if got := ago(now.Add(-8*week), now); got != "Oct 2026" {
		t.Errorf("ago(now - 8 weeks) = %q, want %q", got, "Oct 2026")
	}
}
