package billing

import (
	"testing"
	"time"
)

func instant(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestT19InclusiveStartExclusiveEnd(t *testing.T) {
	end := instant("2027-01-14T00:00:00Z")
	tests := []struct {
		offset time.Duration
		want   string
	}{
		{-time.Nanosecond, "active"}, {0, "grace"},
		{168*time.Hour - time.Second, "grace"}, {168 * time.Hour, "expired"},
	}
	for _, tt := range tests {
		now := end.Add(tt.offset)
		if got := statusAt(now, &end, false); got != tt.want {
			t.Fatalf("at %v got %q", now, got)
		}
		if statusAt(now, nil, false) != "unpaid" || statusAt(now, &end, true) != "suspended" {
			t.Fatal("authorization overridden")
		}
	}
}
func TestT20RenewalCalendar(t *testing.T) {
	for _, tt := range []struct{ start, term, want string }{
		{"2025-03-20T14:45:34Z", "year", "2026-03-20T14:45:34Z"},  // 30 Esfand -> 29 Esfand
		{"2026-09-22T01:12:34Z", "month", "2026-10-22T01:12:34Z"}, // 31 Shahrivar -> 30 Mehr
		{"2026-09-21T21:00:01Z", "month", "2026-10-21T21:00:01Z"}, // already 31 Shahrivar in Tehran
		{"2026-03-20T01:01:01Z", "month", "2026-04-18T01:01:01Z"},
	} {
		got, err := renewalEnd(instant(tt.start), tt.term)
		if err != nil || !got.Equal(instant(tt.want)) {
			t.Errorf("start %s, got %v, want %s: %v", tt.start, got, tt.want, err)
		}
	}
	end := instant("2027-01-14T00:00:00Z")
	if !renewalStart(end.Add(-time.Hour), &end).Equal(end) {
		t.Fatal("lost paid time")
	}
	for _, delta := range []time.Duration{time.Hour, 169 * time.Hour} {
		if !renewalStart(end.Add(delta), &end).Equal(end.Add(delta)) {
			t.Fatal("renewal backdated")
		}
	}
}
func TestT11Amounts(t *testing.T) {
	if !validPrice(9900000) || validPrice(1<<60) || validPrice(33) || validPrice(-10) || validPrice(0) {
		t.Fatal("invalid amount accepted or valid amount rejected")
	}
	if savings(9900000, 60000000) != 58800000 || savings(100, 2000) != 0 {
		t.Fatal("wrong savings")
	}
}
