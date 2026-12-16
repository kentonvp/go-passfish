package ui

import (
	"fmt"
	"time"
)

const (
	day  = 24 * time.Hour
	week = 7 * day
)

// Ago describes how long ago t was, such as "5m ago", or its month and year
// once it is more than eight weeks old.
func Ago(t time.Time) string {
	return ago(t, time.Now())
}

func ago(t, now time.Time) string {
	elapsed := now.Sub(t)
	switch {
	case elapsed < time.Minute:
		return "just now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", elapsed/time.Minute)
	case elapsed < day:
		return fmt.Sprintf("%dh ago", elapsed/time.Hour)
	case elapsed < 2*week:
		return fmt.Sprintf("%dd ago", elapsed/day)
	case elapsed < 8*week:
		return fmt.Sprintf("%dw ago", elapsed/week)
	}
	return t.Local().Format("Jan 2006")
}
