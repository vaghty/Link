package calendar

import (
	"encoding/json"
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

func TestTehranHours(t *testing.T) {
	now := instant("2027-01-03T05:00:00Z")
	w, ok := parseWindow("09:00-12:00")
	if !ok {
		t.Fatal("morning")
	}
	late, ok := parseWindow("14:00-24:00")
	if !ok {
		t.Fatal("evening")
	}
	hours := []window{w, late}
	for _, tc := range []struct {
		start   string
		minutes int
		want    bool
	}{
		{"05:30:00", 45, true}, {"05:29:00", 45, false}, {"07:45:00", 45, true},
		{"07:46:00", 45, false}, {"08:00:00", 180, false}, {"10:30:00", 10, true},
		{"10:30:01", 10, false}, {"19:45:00", 45, true}, {"19:45:00", 46, false},
		{"12:00:00", 0, false}, {"12:00:00", 1441, false},
	} {
		if within(hours, instant("2027-01-03T"+tc.start+"Z"), tc.minutes, now) != tc.want {
			t.Error(tc)
		}
	}
	for _, bad := range []string{"00:00-00:00", "12:00-11:00", "24:00-24:05", "wrong"} {
		if _, ok := parseWindow(bad); ok {
			t.Error(bad)
		}
	}
	day := time.Date(2027, 1, 3, 0, 0, 0, 0, tehran)
	busy := []period{{instant("2027-01-03T06:15:00Z"), instant("2027-01-03T07:45:00Z")}}
	slots := suggestions(day, now, 45, 1, []window{w}, busy)
	if len(slots) != 2 || !slots[0].End.Equal(busy[0].Start) || !slots[1].Start.Equal(busy[0].End) {
		t.Fatal(slots)
	}
}

func TestConsentAndDeadline(t *testing.T) {
	now := instant("2027-01-03T08:00:00Z")
	for _, tc := range []struct{ start, cutoff, want int }{{60, 90, 60}, {30, 5, 5}, {180, 240, 120}} {
		plus := func(mins int) time.Time { return now.Add(time.Duration(mins) * time.Minute) }
		if !deadline(now, plus(tc.start), plus(tc.cutoff)).Equal(plus(tc.want)) {
			t.Error(tc)
		}
	}
	for _, mine := range []bool{true, false} {
		if allowedDecision("accept", mine) == mine || allowedDecision("reject", mine) == mine ||
			allowedDecision("withdraw", mine) != mine || allowedDecision("", mine) {
			t.Fatal(mine)
		}
	}
}

func TestFormVersionAnswers(t *testing.T) {
	low, high := 1.0, 10.0
	form := []question{{Key: "name", Kind: "text", Required: true}, {Key: "size", Kind: "number", Minimum: &low, Maximum: &high},
		{Key: "shape", Kind: "choice", Choices: []string{"circle", "square"}}, {Key: "image", Kind: "photo"}}
	for _, tc := range []struct {
		body string
		want bool
	}{
		{`{"name":"طرح","size":10,"shape":"circle"}`, true},
		{`{"name":"طرح","size":1,"image":"id"}`, true},
		{`{"name":" "}`, false}, {`{}`, false}, {`{"name":"x","size":null}`, false},
		{`{"name":"x","size":11}`, false}, {`{"name":"x","size":"2"}`, false},
		{`{"name":"x","shape":"oval"}`, false}, {`{"name":"x","unknown":"x"}`, false},
	} {
		var answers map[string]json.RawMessage
		if err := json.Unmarshal([]byte(tc.body), &answers); err != nil {
			t.Fatal(err)
		}
		if _, ok := validateAnswers(form, answers); ok != tc.want {
			t.Error(tc)
		}
	}
}
