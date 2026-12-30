// Package billing manages business subscriptions. Customer bookings cannot
// initiate payment and provider callbacks never directly confer entitlement.
package billing

import (
	"errors"
	"time"
	_ "time/tzdata"

	"github.com/jalaali/go-jalaali"
)

const gracePeriod = 168 * time.Hour

func statusAt(now time.Time, end *time.Time, suspended bool) string {
	switch {
	case suspended:
		return "suspended"
	case end == nil:
		return "unpaid"
	case now.Before(*end):
		return "active"
	case now.Before(end.Add(gracePeriod)):
		return "grace"
	default:
		return "expired"
	}
}

func renewalStart(verified time.Time, lastEnd *time.Time) time.Time {
	// Early renewal preserves paid time. Grace never counts as paid time.
	if lastEnd != nil && verified.Before(*lastEnd) {
		return lastEnd.UTC()
	}
	return verified.UTC()
}

func renewalEnd(start time.Time, term string) (time.Time, error) {
	// Calendar months, including the last day clamp, are local to Tehran.
	// Adding a fixed duration or using Go's Gregorian AddDate drifts.
	tehran, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return time.Time{}, err
	}
	local := start.In(tehran)
	y, m, d, err := jalaali.ToJalaali(local.Date())
	if err != nil {
		return time.Time{}, err
	}
	switch term {
	case "year":
		y++
	case "month":
		m++
		if m > 12 {
			y++
			m = 1
		}
	default:
		return time.Time{}, errors.New("unsupported subscription term")
	}
	limit, err := jalaali.MonthLength(y, int(m))
	if err != nil {
		return time.Time{}, err
	}
	year, month, day, err := jalaali.ToGregorian(y, m, min(d, limit))
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(year, month, day, local.Hour(), local.Minute(), local.Second(), local.Nanosecond(), tehran).UTC(), nil
}

// The annual difference must also fit a JavaScript safe integer on the wire.
// Monetary values stay in whole IRR, divisible by ten for toman display.
func validPrice(rial int64) bool {
	return rial > 0 && rial%10 == 0 && rial <= (1<<53-1)/12
}

func savings(month, year int64) int64 {
	return max(12*month-year, 0)
}
