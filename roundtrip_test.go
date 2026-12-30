package dateparse

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

// roundTripLayouts combines common date, time and zone layouts.
func roundTripLayouts() []string {
	dates := []string{"2006-01-02", "2006/01/02", "01/02/2006", "1/2/2006", "01/02/06", "Jan 2, 2006", "January 2, 2006", "2 Jan 2006", "02-Jan-2006", "02-Jan-06", "Mon Jan _2 2006", "Monday, January 2, 2006", "20060102", "2006.01.02", "02.01.2006", "Jan _2 2006"}
	times := []string{"", " 15:04", " 15:04:05", " 15:04:05.000", " 3PM", " 3pm", " 3:04PM", " 3:04 PM", " 03:04:05 PM", " 3:04:05 pm", " 15:04:05.999999999"}
	zones := []string{"", " -0700", " -07:00", " MST", "Z07:00", " -07"}
	var out []string
	for _, d := range dates {
		for _, tm := range times {
			for _, z := range zones {
				if tm != "" || z == "" {
					out = append(out, d+tm+z)
				}
			}
		}
	}
	for _, tm := range times[1:] {
		for _, z := range zones {
			out = append(out, strings.TrimSpace(tm)+z)
		}
	}
	return out
}

var roundTripLoc = time.FixedZone("MST", -7*3600)

// checkRoundTrip formats tm with layout l and fails if ParseIn returns a
// different time without an error. An error is allowed: refusing to guess
// is fine, guessing wrong is not.
func checkRoundTrip(t *testing.T, l string, tm time.Time) {
	s := tm.Format(l)
	want, err := time.ParseInLocation(l, s, roundTripLoc)
	if err != nil {
		return
	}
	var opts []ParserOption
	if l[2] == '.' { // dd.mm.yyyy
		opts = append(opts, PreferMonthFirst(false))
	}
	if got, err := ParseIn(s, roundTripLoc, opts...); err == nil && !got.Equal(want) {
		t.Fatalf("layout %q: ParseIn(%q) = %v, want %v", l, s, got, want)
	}
}

func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, l := range roundTripLayouts() {
		for i := 0; i < 25; i++ {
			checkRoundTrip(t, l, time.Unix(r.Int63n(4e9), r.Int63n(1e9)).In(roundTripLoc))
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	ls := roundTripLayouts()
	f.Add(uint(0), int64(0), int64(0))
	f.Fuzz(func(t *testing.T, li uint, sec, nsec int64) {
		checkRoundTrip(t, ls[li%uint(len(ls))], time.Unix(sec%4e9, nsec%1e9).In(roundTripLoc))
	})
}
