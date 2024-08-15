package xtime

import (
	"fmt"
	"time"
)

func NewDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func ParseDate(str string) (time.Time, error) {
	layouts := []string{
		"2006-01-02",
		"2006-1-2",
	}
	for _, layout := range layouts {
		parsedTime, err := time.Parse(layout, str)
		if err == nil {
			return parsedTime, nil
		}

	}
	return time.Time{}, fmt.Errorf("cannot parse date: %s", str)
}
