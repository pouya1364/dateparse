package dateparse

import (
	"errors"
	"testing"
	"time"
)

func mustLoad(t testing.TB, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestErrors(t *testing.T) {
	time.Local = time.UTC
	for _, in := range []string{
		"", "INVALID", "3", `{"hello"}`, `{"ts":"now"}`, "2009-15-12T22:15Z",
		"5,000-9,999", "xyzq-baad", "oct.-7-1970", "septe. 7, 1970",
		"SeptemberRR 7th, 1970", "138421636711122233311111", "-1314",
		"2014-13-13 08:20:13,787", time.RFC3339, "2019-05-29T08:41-047",
		"14/15/2014",
		// A bare "-15" after a date could be an hour or a UTC offset.
		"2014-04-02-15", "2014-04-02-05", "04/02/2014-12", "2014-04-02-1530",
		"2014-04-02 15PM", "2014-04-02 10:00 +5",
		"20140722105203.364Z9", "1573583039.", "1573583039.1234567890",
		"Dec", "4/2",
		// Without a date, these may not be times of day.
		"16:9", "1:2:3", "10:20:30:12", "09:00-11:00", "9AM-11", "Mon 16:14",
		"25:00", "12:60", "17:30 PM", "16:14 2014",
		"Miami, Florida",
	} {
		if got, err := ParseAny(in); err == nil {
			t.Errorf("ParseAny(%q) = %v, want error", in, got)
		}
	}
	if _, err := ParseIn("2014-01-02", nil); err == nil {
		t.Error("ParseIn with nil location: want error")
	}
	defer func() {
		if recover() == nil {
			t.Error("MustParse(INVALID) did not panic")
		}
	}()
	MustParse("INVALID")
}

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]string{
		"06/May/2008 15:04:05 -0700":    "02/Jan/2006 15:04:05 -0700",
		"06/May/2008:15:04:05 -0700":    "02/Jan/2006:15:04:05 -0700",
		"14 May 2019 19:11:40.164":      "02 Jan 2006 15:04:05.000",
		"171113 14:14:20":               "060102 15:04:05",
		"20140601 10:11:12":             "20060102 15:04:05",
		"20140722105203.364":            "20060102150405.000",
		"oct 7, 1970":                   "Jan 2, 2006",
		"sept. 7, 1970":                 "Jan. 2, 2006",
		"May 05, 2015, 05:05:07":        "Jan 02, 2006, 15:04:05",
		"03 February 2013":              "02 January 2006",
		"2012-08-03 18:31:59 +00:00":    "2006-01-02 15:04:05 -07:00",
		"2012-08-03 18:31:59 +0000 UTC": "2006-01-02 15:04:05 -0700 MST",
		"2012-08-03 18:31:59 UTC":       "2006-01-02 15:04:05 MST",
		"2012-08-03 18:31:59 CEST":      "2006-01-02 15:04:05 MST",
		"2009-08-12T22:15:09-07:00":     "2006-01-02T15:04:05-07:00",
		"2009-08-12T22:15:09-0700":      "2006-01-02T15:04:05-0700",
		// upstream returns a literal Z; Z07:00 also formats offsets correctly
		"2009-08-12T22:15Z": "2006-01-02T15:04Z07:00",
	} {
		got, err := ParseFormat(in)
		if err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"3", `{"hello"}`, "1332151919"} {
		if got, err := ParseFormat(in); err == nil {
			t.Errorf("ParseFormat(%q) = %q, want error", in, got)
		}
	}
}

func TestParseStrict(t *testing.T) {
	for _, in := range []string{
		"03-03-14", "3.3.2014", "08.09.71", "3/5/2014", "08/08/71", "8/8/71",
		"04/02/2014 04:08:09", "4/2/2014 04:08:09",
	} {
		if _, err := ParseStrict(in); !errors.Is(err, ErrAmbiguousMMDD) {
			t.Errorf("ParseStrict(%q) err = %v, want ErrAmbiguousMMDD", in, err)
		}
	}
	for _, in := range []string{"2009-08-12T22:15Z", "13/02/2014", "oct 7, 1970"} {
		if _, err := ParseStrict(in); err != nil {
			t.Errorf("ParseStrict(%q): %v", in, err)
		}
	}
	if _, err := ParseStrict(`{"hello"}`); err == nil {
		t.Error(`ParseStrict({"hello"}): want error`)
	}
}

func TestParseStrictIn(t *testing.T) {
	denver := mustLoad(t, "America/Denver")
	if _, err := ParseStrictIn("04/02/2014 04:08:09", denver); !errors.Is(err, ErrAmbiguousMMDD) {
		t.Errorf("err = %v, want ErrAmbiguousMMDD", err)
	}
	for _, tc := range []struct{ in, want string }{
		{"2013-02-01 00:00:00", "2013-02-01 07:00:00 +0000 UTC"},
		{"13/07/2014 00:00:00", "2014-07-13 06:00:00 +0000 UTC"},
		{"2013-02-01 00:00:00 +0100", "2013-01-31 23:00:00 +0000 UTC"},
	} {
		got, err := ParseStrictIn(tc.in, denver)
		if s := got.UTC().String(); err != nil || s != tc.want {
			t.Errorf("ParseStrictIn(%q) = %s, %v; want %s", tc.in, s, err, tc.want)
		}
	}
	if _, err := ParseStrictIn("2014-01-02", nil); err == nil {
		t.Error("ParseStrictIn with nil location: want error")
	}
}

func TestInLocation(t *testing.T) {
	denver := mustLoad(t, "America/Denver")
	defer func() { time.Local = time.UTC }()

	check := func(name string, got time.Time, err error, wantUTC string, wantOffset int) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if s := got.In(time.UTC).String(); s != wantUTC {
			t.Errorf("%s = %s, want %s", name, s, wantUTC)
		}
		if _, off := got.Zone(); off != wantOffset {
			t.Errorf("%s offset = %d, want %d", name, off, wantOffset)
		}
	}

	// ParseAny ignores time.Local for strings without a zone.
	time.Local = denver
	got, err := ParseAny("2013-02-01 00:00:00")
	check("ParseAny no zone", got, err, "2013-02-01 00:00:00 +0000 UTC", 0)

	got, err = ParseIn("2013-02-01 00:00:00", denver)
	check("ParseIn winter", got, err, "2013-02-01 07:00:00 +0000 UTC", -25200)
	got, err = ParseIn("2013-04-01 00:00:00", denver)
	check("ParseIn summer", got, err, "2013-04-01 06:00:00 +0000 UTC", -21600)
	got, err = ParseIn("18 January 2018", denver)
	check("ParseIn date only", got, err, "2018-01-18 07:00:00 +0000 UTC", -25200)
	got, err = ParseLocal("2013-02-01 00:00:00")
	check("ParseLocal", got, err, "2013-02-01 07:00:00 +0000 UTC", -25200)

	// Zone abbreviations are resolved against time.Local / the given location.
	got, err = ParseAny("Mon Jan  2 15:04:05 MST 2006")
	check("MST with Local=Denver", got, err, "2006-01-02 22:04:05 +0000 UTC", -25200)
	time.Local = time.UTC
	got, err = ParseAny("Mon Jan  2 15:04:05 MST 2006")
	check("MST with Local=UTC", got, err, "2006-01-02 15:04:05 +0000 UTC", 0)

	got, err = ParseAny("Tue, 5 Jul 2017 16:28:13 -0700 (MST)")
	check("offset with comment", got, err, "2017-07-05 23:28:13 +0000 UTC", -25200)
}

func TestPreferMonthFirst(t *testing.T) {
	const in = "04/02/2014 04:08:09 +0000 UTC"
	for _, tc := range []struct {
		opts []ParserOption
		want string
	}{
		{nil, "2014-04-02 04:08:09 +0000 UTC"},
		{[]ParserOption{PreferMonthFirst(true)}, "2014-04-02 04:08:09 +0000 UTC"},
		{[]ParserOption{PreferMonthFirst(false)}, "2014-02-04 04:08:09 +0000 UTC"},
		{[]ParserOption{RetryAmbiguousDateWithSwap(true)}, "2014-04-02 04:08:09 +0000 UTC"},
	} {
		got, err := ParseAny(in, tc.opts...)
		if err != nil || got.UTC().String() != tc.want {
			t.Errorf("ParseAny(%q, %d opts) = %v, %v; want %s", in, len(tc.opts), got, err, tc.want)
		}
	}
}

// Inputs from open araddon/dateparse issues, plus day-first dates that
// upstream rejects even though only one reading is valid.
func TestIssues(t *testing.T) {
	time.Local = time.UTC
	for _, tc := range []struct{ in, want string }{
		{"13/02/2014 04:08:09 +0000 UTC", "2014-02-13 04:08:09 +0000 UTC"},
		{"29-06-2016", "2016-06-29 00:00:00 +0000 UTC"},
		{"24.12.2026", "2026-12-24 00:00:00 +0000 UTC"},
		{"13-02-2015", "2015-02-13 00:00:00 +0000 UTC"},                                                     // #155
		{"31-Oct-22", "2022-10-31 00:00:00 +0000 UTC"},                                                      // #152
		{"01-02-2006 15:04:05", "2006-01-02 15:04:05 +0000 UTC"},                                            // #166
		{"Thu Jan 28 2021 15:28:21 GMT+0000 (Coordinated Universal Time)", "2021-01-28 15:28:21 +0000 UTC"}, // #157
		{"Fri Jul 03 2015 18:04:07 GMT+0100 (GMT Daylight Time)", "2015-07-03 17:04:07 +0000 UTC"},
		{"Feb 8, 2009 12:57:51 am", "2009-02-08 00:57:51 +0000 UTC"},             // #150
		{"Feb 8, 2009 12:57:51 pm", "2009-02-08 12:57:51 +0000 UTC"},             // #150
		{"September 17, 2012 at 5:00pm UTC-05", "2012-09-17 22:00:00 +0000 UTC"}, // #158
		{"2018-06-29 19:09:57 +0300 +03", "2018-06-29 16:09:57 +0000 UTC"},
		{" 2018-01-02 17:08:09 -07:00 ", "2018-01-03 00:08:09 +0000 UTC"},
		// A zone written straight after AM or PM.
		{"2014-04-02 5:30 PMZ", "2014-04-02 17:30:00 +0000 UTC"},
		{"2014-04-02 5:30:15pmz", "2014-04-02 17:30:15 +0000 UTC"},
		{"2014-04-02 12:30AMUTC", "2014-04-02 00:30:00 +0000 UTC"},
		{"2014-04-02 5:30 AMT", "2014-04-02 05:30:00 +0000 UTC"}, // Amazon Time, not AM
		// An hour without minutes.
		{"2014-04-02 5PM", "2014-04-02 17:00:00 +0000 UTC"},
		{"04/02/2014 05 pm", "2014-04-02 17:00:00 +0000 UTC"},
		{"April 2, 2014 at 12AM", "2014-04-02 00:00:00 +0000 UTC"},
		{"5PM 2 Apr 2014", "2014-04-02 17:00:00 +0000 UTC"},
		{"2014-04-02 5PM-07:00", "2014-04-03 00:00:00 +0000 UTC"},
		{"2014-04-02 5PMZ", "2014-04-02 17:00:00 +0000 UTC"},
		// Offsets on a date, where they are unmistakable.
		{"2014-04-02-05:00", "2014-04-02 05:00:00 +0000 UTC"},
		{"2014-04-02 -0500", "2014-04-02 05:00:00 +0000 UTC"},
		{"2014-04-02 10:00-05", "2014-04-02 15:00:00 +0000 UTC"},
		// One-digit offsets after UTC or GMT.
		{"2014-04-02 10:00:00 UTC+5", "2014-04-02 05:00:00 +0000 UTC"},
		{"2014-04-02 10:00:00 GMT-5", "2014-04-02 15:00:00 +0000 UTC"},
		{"2014-04-02 10:00:00 UTC+5:30", "2014-04-02 04:30:00 +0000 UTC"},
		// Longer weekday abbreviations.
		{"Tues, 1 Apr 2014", "2014-04-01 00:00:00 +0000 UTC"},
		{"Weds. Apr 2 2014", "2014-04-02 00:00:00 +0000 UTC"},
		{"Thurs Apr 3 2014", "2014-04-03 00:00:00 +0000 UTC"},
		// RFC 3339 allows lowercase t and z.
		{"2014-04-02t10:00:00z", "2014-04-02 10:00:00 +0000 UTC"},
		// No-break spaces, which some locale formatters put before AM/PM.
		{"4/2/2014, 5:00:00\u202fPM", "2014-04-02 17:00:00 +0000 UTC"},
		{"Apr\u00a02,\u00a02014", "2014-04-02 00:00:00 +0000 UTC"},
		// Compact dates and fractional Unix seconds from logs.
		{"20140601 10:11:12", "2014-06-01 10:11:12 +0000 UTC"},      // #99
		{"20140722105203.364", "2014-07-22 10:52:03.364 +0000 UTC"}, // #143
		{"1573583039.370", "2019-11-12 18:23:59.37 +0000 UTC"},      // #121
		{"1573583039.123456789", "2019-11-12 18:23:59.123456789 +0000 UTC"},
		// No year, as in syslog: year 0, like upstream and time.Parse.
		{"Jan 20 21:17:01", "0000-01-20 21:17:01 +0000 UTC"}, // #79
		{"Dec  4 10:19", "0000-12-04 10:19:00 +0000 UTC"},    // #100
		{"Dec 4 5PM", "0000-12-04 17:00:00 +0000 UTC"},
		// No date: January 1 of year 0, like time.Parse.
		{"16:14:43", "0000-01-01 16:14:43 +0000 UTC"}, // #77
		{"16:14", "0000-01-01 16:14:00 +0000 UTC"},
		{"16:14:43.257", "0000-01-01 16:14:43.257 +0000 UTC"},
		{"16:14:43-07:00", "0000-01-01 23:14:43 +0000 UTC"},
		{"16:14 +0200", "0000-01-01 14:14:00 +0000 UTC"},
		{"16:14 UTC-07:00", "0000-01-01 23:14:00 +0000 UTC"},
		{"5PM", "0000-01-01 17:00:00 +0000 UTC"},
		{"5:30 pm", "0000-01-01 17:30:00 +0000 UTC"},
		{"19时17分22秒", "0000-01-01 19:17:22 +0000 UTC"},
		// An offset wins over the zone name UTC.
		{"2019-10-21 23:56:20 -0700 UTC", "2019-10-22 06:56:20 +0000 UTC"}, // #96
		{"2019-10-21 23:56:20 UTC -0700", "2019-10-22 06:56:20 +0000 UTC"},
		{"2019-10-21 23:56:20 UTC -07:00", "2019-10-22 06:56:20 +0000 UTC"},
		{"2019-10-21 23:56:20 +0000 UTC", "2019-10-21 23:56:20 +0000 UTC"},
		{"2014-02-13 00:00:00 utc", "2014-02-13 00:00:00 +0000 UTC"},
		{"2014-02-13 00:00:00 gmt+2", "2014-02-12 22:00:00 +0000 UTC"},
		{"15.07.2021 05:37:00", "2021-07-15 05:37:00 +0000 UTC"},  // #129
		{"2013 May 02 11:37:55", "2013-05-02 11:37:55 +0000 UTC"}, // #141
		// RabbitMQ logs.
		{"8-Mar-2018::14:09:27", "2018-03-08 14:09:27 +0000 UTC"},
		{"8-Mar-2018::14:09:27.123", "2018-03-08 14:09:27.123 +0000 UTC"},
		// Chinese and Japanese times.
		{"2014年04月08日 19时17分22秒", "2014-04-08 19:17:22 +0000 UTC"},
		{"2014年4月8日9時7分", "2014-04-08 09:07:00 +0000 UTC"},
		{"2014年4月8日 19时", "2014-04-08 19:00:00 +0000 UTC"},
		// Git's raw dates.
		{"1112911993 -0700", "2005-04-07 22:13:13 +0000 UTC"},
		{"1384216367111 +0000", "2013-11-12 00:32:47.111 +0000 UTC"},
	} {
		got, err := ParseAny(tc.in)
		if err != nil {
			t.Errorf("ParseAny(%q): %v", tc.in, err)
		} else if s := got.UTC().String(); s != tc.want {
			t.Errorf("ParseAny(%q) = %s, want %s", tc.in, s, tc.want)
		}
	}
}

// Nothing may panic, and every input that parses must also have a layout,
// except Unix timestamps.
func FuzzParseAny(f *testing.F) {
	for _, tc := range testInputs {
		f.Add(tc.in)
	}
	f.Fuzz(func(t *testing.T, in string) {
		if _, err := ParseIn(in, time.UTC); err != nil {
			return
		}
		if _, err := ParseFormat(in); err != nil && !isUnix(clean(in)) {
			t.Fatalf("ParseIn(%q) ok but ParseFormat: %v", in, err)
		}
	})
}

func isUnix(s string) bool {
	_, frac := unixFraction(s)
	_, offset := unixWithOffset(s)
	return frac || offset || isDigits(s)
}
