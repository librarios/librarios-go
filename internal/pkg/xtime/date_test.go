package xtime

import (
	"github.com/google/go-cmp/cmp"
	"testing"
	"time"
)

func TestNewDate(t *testing.T) {
	f := func(year int, month time.Month, day int, expected time.Time) {
		t.Helper()

		got := NewDate(year, month, day)
		if diff := cmp.Diff(expected, got); diff != "" {
			t.Errorf("mismatch (-expected +got):\n%s", diff)
		}
	}

	// Normal Year Month Day
	f(2022, 1, 1, time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC))

	// Leap Year Feb 29
	f(2020, 2, 29, time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC))

	// Non Leap Year Feb 29
	f(2021, 2, 29, time.Date(2021, 3, 1, 0, 0, 0, 0, time.UTC))

	// Negative Year
	f(-1, 1, 1, time.Date(-1, 1, 1, 0, 0, 0, 0, time.UTC))

	// Month Overflow
	f(2022, 13, 1, time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))

	// Day Overflow
	f(2024, 2, 30, time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC))
}
