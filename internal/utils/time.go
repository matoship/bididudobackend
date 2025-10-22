package utils

import "time"

func TruncateToMinute(t time.Time) time.Time {
	return t.UTC().Truncate(time.Minute)
}

func ParseISOTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, value)
}
