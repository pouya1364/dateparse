// Package dateparse parses date and time strings whose format is not known in
// advance, such as "2006-01-02T15:04:05Z", "Jan 2, 2006 3:04pm",
// "02/Jan/2006:15:04:05 -0700" or a Unix timestamp.
//
// It works out a Go time layout for the input and then parses the input with
// the time package, so time zone abbreviations, offsets and locations behave
// exactly as they do with time.Parse and time.ParseInLocation.
//
// The API matches github.com/araddon/dateparse, so switching is a change of
// import path.
package dateparse

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrAmbiguousMMDD is returned by ParseStrict and ParseStrictIn when the input
// has a numeric date such as 04/02/2014, where the month and day could be
// either way round.
var ErrAmbiguousMMDD = errors.New("dateparse: ambiguous date, month and day order cannot be determined")

// ParserOption configures how ambiguous input is parsed.
type ParserOption func(*options)

type options struct {
	preferMonthFirst bool
}

// PreferMonthFirst sets how a numeric date whose first two parts could both
// be the month, such as 04/02/2014, is read: month first (April 2) when true,
// which is the default, or day first (4 February) when false.
//
// A date that can only be read one way, such as 13/02/2014, is always read
// that way.
func PreferMonthFirst(preferMonthFirst bool) ParserOption {
	return func(o *options) { o.preferMonthFirst = preferMonthFirst }
}

// RetryAmbiguousDateWithSwap exists for compatibility with
// github.com/araddon/dateparse and has no effect.
//
// Deprecated: a date such as 13/02/2014 that can only be read day first is
// always read that way.
func RetryAmbiguousDateWithSwap(retryAmbiguousDateWithSwap bool) ParserOption {
	return func(*options) {}
}

func newOptions(opts []ParserOption) options {
	if len(opts) == 0 {
		return options{preferMonthFirst: true} // o below is heap allocated
	}
	o := options{preferMonthFirst: true}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// ParseAny parses datestr. Like time.Parse, a time without a zone or offset is
// returned in UTC, and a zone abbreviation such as MST is looked up in
// time.Local.
func ParseAny(datestr string, opts ...ParserOption) (time.Time, error) {
	return parse(datestr, nil, opts)
}

// ParseIn parses datestr in loc. Like time.ParseInLocation, a time without a
// zone or offset is returned in loc, and a zone abbreviation is looked up in
// loc.
func ParseIn(datestr string, loc *time.Location, opts ...ParserOption) (time.Time, error) {
	if loc == nil {
		return time.Time{}, errors.New("dateparse: nil location")
	}
	return parse(datestr, loc, opts)
}

// ParseLocal parses datestr in time.Local.
func ParseLocal(datestr string, opts ...ParserOption) (time.Time, error) {
	return parse(datestr, time.Local, opts)
}

// MustParse is like ParseAny but panics if datestr cannot be parsed.
func MustParse(datestr string, opts ...ParserOption) time.Time {
	t, err := ParseAny(datestr, opts...)
	if err != nil {
		panic(err)
	}
	return t
}

// ParseStrict is like ParseAny but returns ErrAmbiguousMMDD instead of
// guessing the order of month and day in a numeric date such as 04/02/2014.
func ParseStrict(datestr string, opts ...ParserOption) (time.Time, error) {
	return parseStrict(datestr, nil, opts)
}

// ParseStrictIn is like ParseIn but returns ErrAmbiguousMMDD instead of
// guessing, as ParseStrict does. Use time.Local as loc for a strict
// ParseLocal.
func ParseStrictIn(datestr string, loc *time.Location, opts ...ParserOption) (time.Time, error) {
	if loc == nil {
		return time.Time{}, errors.New("dateparse: nil location")
	}
	return parseStrict(datestr, loc, opts)
}

func parseStrict(datestr string, loc *time.Location, opts []ParserOption) (time.Time, error) {
	r, err := analyze(datestr, newOptions(opts))
	if err != nil {
		return time.Time{}, err
	}
	if r.ambiguous {
		return time.Time{}, ErrAmbiguousMMDD
	}
	return r.parse(loc)
}

// ParseFormat returns a Go time layout for datestr. Unix timestamps have no
// layout and return an error.
//
// The layout can be used with time.Parse on more strings in the same format,
// unless the format has parts that Go layouts cannot express. Those are
// normalized before parsing, so time.Parse rejects the original string: day
// ordinals ("17th"), "Sept" and "Thurs", one-digit offsets ("UTC+5"),
// a lowercase "z" or "utc", mixed-case "Pm", a colon before fractional seconds,
// comments in parentheses and surrounding space. Use ParseAny for these.
func ParseFormat(datestr string, opts ...ParserOption) (string, error) {
	r, err := analyze(datestr, newOptions(opts))
	if err != nil {
		return "", err
	}
	if r.unix {
		return "", fmt.Errorf("dateparse: %q is a Unix timestamp, which has no layout", datestr)
	}
	if _, err := r.parse(nil); err != nil {
		return "", err
	}
	return r.layout, nil
}

func parse(datestr string, loc *time.Location, opts []ParserOption) (time.Time, error) {
	r, err := analyze(datestr, newOptions(opts))
	if err != nil {
		return time.Time{}, err
	}
	return r.parse(loc)
}

// result is the outcome of analyzing an input: a layout and the cleaned value
// it matches, or a Unix timestamp.
type result struct {
	layout, value string
	ambiguous     bool // the order of month and day was guessed
	unix          bool
	unixTime      time.Time
}

func (r result) parse(loc *time.Location) (time.Time, error) {
	if r.unix {
		if loc == nil {
			return r.unixTime.UTC(), nil
		}
		return r.unixTime.In(loc), nil
	}
	var t time.Time
	var err error
	if loc == nil {
		t, err = time.Parse(r.layout, r.value)
	} else {
		t, err = time.ParseInLocation(r.layout, r.value, loc)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("dateparse: %w", err)
	}
	return t, nil
}

// digitsOnly parses an input made only of digits: a year, a compact date or
// date-time, or a Unix timestamp in seconds, milliseconds, microseconds or
// nanoseconds.
func digitsOnly(s string) (result, error) {
	switch len(s) {
	case 4:
		return result{layout: "2006", value: s}, nil
	case 8:
		return result{layout: "20060102", value: s}, nil
	case 12:
		return result{layout: "200601021504", value: s}, nil
	case 14:
		return result{layout: "20060102150405", value: s}, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return result{}, fmt.Errorf("dateparse: cannot parse %q", s)
	}
	var t time.Time
	switch len(s) {
	case 10:
		t = time.Unix(n, 0)
	case 13:
		t = time.UnixMilli(n)
	case 16:
		t = time.UnixMicro(n)
	case 19:
		t = time.Unix(0, n)
	default:
		return result{}, fmt.Errorf("dateparse: cannot parse %q", s)
	}
	return result{unix: true, unixTime: t}, nil
}

// unixFraction parses Unix seconds with a fraction, such as "1573583039.370".
func unixFraction(s string) (result, bool) {
	if len(s) < 12 || len(s) > 20 || s[10] != '.' || !isDigits(s[:10]) || !isDigits(s[11:]) {
		return result{}, false
	}
	sec, _ := strconv.ParseInt(s[:10], 10, 64)
	ns, _ := strconv.ParseInt((s[11:] + "00000000")[:9], 10, 64)
	return result{unix: true, unixTime: time.Unix(sec, ns)}, true
}

// unixWithOffset parses a Unix timestamp followed by a UTC offset, git's raw
// date format, such as "1112911993 -0700". The offset does not change the
// instant.
func unixWithOffset(s string) (result, bool) {
	i := len(s) - len(" -0700")
	if i < 0 || s[i] != ' ' || !isDigits(s[:i]) {
		return result{}, false
	}
	if _, err := time.Parse("-0700", s[i+1:]); err != nil {
		return result{}, false
	}
	r, err := digitsOnly(s[:i])
	return r, err == nil && r.unix
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// clean trims the input and removes parts that carry no date information:
// a trailing monotonic clock reading ("m=+0.000000001", printed by
// time.Time.String) and parenthesized comments such as "(CEST)" or
// "(GMT Daylight Time)".
func clean(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " m=+"); i >= 0 {
		s = s[:i]
	} else if i := strings.Index(s, " m=-"); i >= 0 {
		s = s[:i]
	}
	for {
		open := strings.IndexByte(s, '(')
		if open < 0 {
			break
		}
		end := strings.IndexByte(s[open:], ')')
		if end < 0 {
			break
		}
		s = strings.TrimSpace(s[:open] + s[open+end+1:])
	}
	return s
}
