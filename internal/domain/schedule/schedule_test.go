package schedule

import (
	"testing"
	"time"
)

func TestContainsSameDayWindow(t *testing.T) {
	t.Parallel()

	w, err := NewWindow([]time.Weekday{time.Monday}, "09:00", "17:00", "UTC")
	if err != nil {
		t.Fatalf("new window: %v", err)
	}

	in := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC) // Monday
	ok, err := w.Contains(in)
	if err != nil {
		t.Fatalf("contains: %v", err)
	}
	if !ok {
		t.Fatalf("expected active window at %s", in)
	}
}

func TestContainsCrossMidnightWindow(t *testing.T) {
	t.Parallel()

	w, err := NewWindow([]time.Weekday{time.Monday}, "22:00", "06:00", "UTC")
	if err != nil {
		t.Fatalf("new window: %v", err)
	}

	afterMidnight := time.Date(2026, 3, 24, 1, 30, 0, 0, time.UTC) // Tuesday
	ok, err := w.Contains(afterMidnight)
	if err != nil {
		t.Fatalf("contains: %v", err)
	}
	if !ok {
		t.Fatalf("expected active window at %s", afterMidnight)
	}
}

func TestParseDaysCSV(t *testing.T) {
	t.Parallel()

	days, err := ParseDaysCSV("mon,wed,fri")
	if err != nil {
		t.Fatalf("parse days: %v", err)
	}
	if len(days) != 3 {
		t.Fatalf("expected 3 days, got %d", len(days))
	}
}
