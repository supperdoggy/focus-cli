package schedule

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type Window struct {
	Days        []time.Weekday
	StartMinute int
	EndMinute   int
	Timezone    string
}

func NewWindow(days []time.Weekday, startHHMM, endHHMM, timezone string) (Window, error) {
	if len(days) == 0 {
		return Window{}, fmt.Errorf("at least one day is required")
	}

	startMinute, err := parseHHMM(startHHMM)
	if err != nil {
		return Window{}, fmt.Errorf("invalid start time: %w", err)
	}

	endMinute, err := parseHHMM(endHHMM)
	if err != nil {
		return Window{}, fmt.Errorf("invalid end time: %w", err)
	}

	if startMinute == endMinute {
		return Window{}, fmt.Errorf("start and end time cannot be equal")
	}

	if timezone == "" {
		timezone = "Local"
	}

	dedup := make([]time.Weekday, 0, len(days))
	for _, day := range days {
		if !slices.Contains(dedup, day) {
			dedup = append(dedup, day)
		}
	}
	slices.Sort(dedup)

	return Window{
		Days:        dedup,
		StartMinute: startMinute,
		EndMinute:   endMinute,
		Timezone:    timezone,
	}, nil
}

func (w Window) Contains(t time.Time) (bool, error) {
	loc, err := locationFor(w.Timezone)
	if err != nil {
		return false, err
	}

	local := t.In(loc)
	currentDay := local.Weekday()
	minutesNow := local.Hour()*60 + local.Minute()

	if w.StartMinute < w.EndMinute {
		return slices.Contains(w.Days, currentDay) &&
			minutesNow >= w.StartMinute &&
			minutesNow < w.EndMinute, nil
	}

	// Cross-midnight window. Example 22:00-06:00:
	// - On configured day: active from 22:00 until midnight.
	// - On next day: active from midnight until 06:00.
	if slices.Contains(w.Days, currentDay) && minutesNow >= w.StartMinute {
		return true, nil
	}

	previousDay := (int(currentDay) + 6) % 7
	if slices.Contains(w.Days, time.Weekday(previousDay)) && minutesNow < w.EndMinute {
		return true, nil
	}

	return false, nil
}

func parseHHMM(v string) (int, error) {
	if !strings.Contains(v, ":") {
		return 0, fmt.Errorf("must be HH:MM")
	}
	tm, err := time.Parse("15:04", v)
	if err != nil {
		return 0, err
	}
	return tm.Hour()*60 + tm.Minute(), nil
}

func locationFor(zone string) (*time.Location, error) {
	if strings.EqualFold(zone, "local") {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", zone, err)
	}
	return loc, nil
}

func ParseDaysCSV(raw string) ([]time.Weekday, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("days cannot be empty")
	}

	parts := strings.Split(raw, ",")
	out := make([]time.Weekday, 0, len(parts))
	for _, part := range parts {
		d, err := parseDay(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func parseDay(v string) (time.Weekday, error) {
	switch strings.ToLower(v) {
	case "mon", "monday":
		return time.Monday, nil
	case "tue", "tuesday":
		return time.Tuesday, nil
	case "wed", "wednesday":
		return time.Wednesday, nil
	case "thu", "thursday":
		return time.Thursday, nil
	case "fri", "friday":
		return time.Friday, nil
	case "sat", "saturday":
		return time.Saturday, nil
	case "sun", "sunday":
		return time.Sunday, nil
	default:
		return time.Sunday, fmt.Errorf("unknown day %q", v)
	}
}
