// Package calendar owns appointment capacity and consent for both booking paths.
package calendar

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

var tehran = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		panic(err)
	}
	return loc
}()

// Elapsed hours, independent of the local day used by the working schedule.
func deadline(now, start, cutoff time.Time) time.Time {
	d := now.Add(2 * time.Hour)
	if start.Before(d) {
		d = start
	}
	if cutoff.Before(d) {
		d = cutoff
	}
	return d
}

type window struct{ From, To int }

func parseWindow(value string) (window, bool) {
	a, b, ok := strings.Cut(value, "-")
	const format = "15:04"
	t, err := time.Parse(format, a)
	if !ok || err != nil {
		return window{}, false
	}
	w := window{From: t.Hour()*60 + t.Minute(), To: 1440}
	if b != "24:00" {
		u, err := time.Parse(format, b)
		if err != nil {
			return window{}, false
		}
		w.To = u.Hour()*60 + u.Minute()
	}
	return w, w.From < w.To
}

func within(hours []window, start time.Time, minutes int, now time.Time) bool {
	if minutes <= 0 || minutes > 1440 || !start.After(now) || start.Second() != 0 || start.Nanosecond() != 0 {
		return false
	}
	local := start.In(tehran)
	minute := local.Hour()*60 + local.Minute()
	return slices.ContainsFunc(hours, func(w window) bool {
		return w.From <= minute && minute+minutes <= w.To
	})
}

type period struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (p period) overlaps(other period) bool {
	return p.Start.Before(other.End) && other.Start.Before(p.End)
}

type slot struct {
	period
	Specialist int64 `json:"sid"`
}

// These suggestions are advisory. Capacity is always checked again inside the writer transaction.
func suggestions(day, now time.Time, minutes int, sid int64, hours []window, busy []period) []slot {
	out := []slot{}
	for _, w := range hours {
		for m := w.From; m+minutes <= w.To; m += 15 {
			start := day.Add(time.Duration(m) * time.Minute).UTC()
			candidate := period{start, start.Add(time.Duration(minutes) * time.Minute)}
			if start.After(now) && !slices.ContainsFunc(busy, candidate.overlaps) {
				out = append(out, slot{candidate, sid})
			}
		}
	}
	return out
}

type question struct {
	Key, Kind        string
	Required         bool
	Choices          []string
	Minimum, Maximum *float64
}

func validateAnswers(form []question, answers map[string]json.RawMessage) (photos []string, ok bool) {
	count := 0
	for _, q := range form {
		raw, provided := answers[q.Key]
		if !provided {
			if q.Required {
				return nil, false
			}
			continue
		}
		count++
		if q.Kind == "number" {
			var value *float64
			if json.Unmarshal(raw, &value) != nil || value == nil || math.IsInf(*value, 0) ||
				(q.Minimum != nil && *value < *q.Minimum) || (q.Maximum != nil && *value > *q.Maximum) {
				return nil, false
			}
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) != nil || strings.TrimSpace(s) == "" {
			return nil, false
		}
		switch q.Kind {
		case "text":
			if utf8.RuneCountInString(s) > 2000 {
				return nil, false
			}
		case "choice":
			if !slices.Contains(q.Choices, s) {
				return nil, false
			}
		case "photo":
			photos = append(photos, s)
		default:
			return nil, false
		}
	}
	return photos, count == len(answers)
}

func allowedDecision(action string, mine bool) bool {
	if mine {
		return action == "withdraw"
	}
	return action == "accept" || action == "reject"
}

type terms struct {
	Title          string `json:"title"`
	Rial           int64  `json:"rial"`
	Minutes        int    `json:"minutes"`
	Address        string `json:"address,omitempty"`
	ServiceVersion int64  `json:"serviceVersion,omitempty"`
	BookingVersion int64  `json:"bookingVersion,omitempty"`
}
