package dateparse

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type tokenKind uint8

const (
	tNum   tokenKind = iota // a run of ASCII digits
	tWord                   // a run of letters
	tSpace                  // a run of spaces, including no-break spaces, and tabs
	tSep                    // any other single character
)

type token struct {
	kind tokenKind
	s    string
}

// tokenize appends the tokens of s to toks. It splits s into digit runs, letter runs, space runs and single
// separator characters. The CJK date and time markers, such as 年 and 时, are separators.
func tokenize(toks []token, s string) []token {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		var kind tokenKind
		var in func(rune) bool
		switch {
		case r >= '0' && r <= '9':
			kind, in = tNum, func(r rune) bool { return r >= '0' && r <= '9' }
		case isSpace(r):
			kind, in = tSpace, isSpace
		case unicode.IsLetter(r) && !isCJKMarker(r):
			kind, in = tWord, func(r rune) bool { return unicode.IsLetter(r) && !isCJKMarker(r) }
		default:
			toks = append(toks, token{tSep, s[i : i+size]})
			i += size
			continue
		}
		j := i + size
		for j < len(s) {
			r, size := utf8.DecodeRuneInString(s[j:])
			if !in(r) {
				break
			}
			j += size
		}
		if w := s[i:j]; kind == tWord && isAMPMWithZone(w) {
			toks = append(toks, token{tWord, w[:2]}, token{tWord, w[2:]})
		} else {
			toks = append(toks, token{kind, w})
		}
		i = j
	}
	return toks
}

func isSpace(r rune) bool { return r == '\t' || unicode.Is(unicode.Zs, r) }

func isAMPM(w string) bool { return strings.EqualFold(w, "am") || strings.EqualFold(w, "pm") }

// isAMPMWithZone reports whether w is AM or PM run together with a UTC zone,
// as in "5:30PMZ". Other letters may be a zone of their own, such as AMT.
func isAMPMWithZone(w string) bool {
	if len(w) < 3 || !isAMPM(w[:2]) {
		return false
	}
	z := w[2:]
	return z == "Z" || z == "z" || z == "UTC" || z == "GMT"
}

func isCJKMarker(r rune) bool { return strings.ContainsRune("年月日时時分秒", r) }

var monthNames = []string{
	"january", "february", "march", "april", "may", "june",
	"july", "august", "september", "october", "november", "december",
}

// month reports whether w names a month, and returns the layout for it and
// the value Go's parser accepts for it ("Sept" is not one Go knows).
func month(w string) (layout, value string, ok bool) {
	if equalFold(w, "sept") {
		return "Jan", w[:3], true
	}
	for _, m := range monthNames {
		if equalFold(w, m[:3]) {
			return "Jan", w, true
		}
		if equalFold(w, m) {
			return "January", w, true
		}
	}
	return "", "", false
}

var weekdayNames = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// weekday reports whether w names a weekday, and returns the layout for it and
// the value Go's parser accepts for it ("Thurs" is not one Go knows).
func weekday(w string) (layout, value string, ok bool) {
	for _, d := range weekdayNames {
		if equalFold(w, d) {
			return "Monday", w, true
		}
		if equalFold(w, d[:3]) {
			return "Mon", w, true
		}
	}
	for _, d := range []string{"tues", "weds", "thur", "thurs"} {
		if equalFold(w, d) {
			return "Mon", w[:3], true
		}
	}
	return "", "", false
}

// equalFold reports whether w is lower, which is lowercase ASCII, ignoring
// ASCII case.
func equalFold(w, lower string) bool {
	if len(w) != len(lower) {
		return false
	}
	for i := 0; i < len(w); i++ {
		c := w[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// isZoneAbbr reports whether w looks like a time zone abbreviation such as
// UTC, MST or CEST. Go's parser decides whether it is acceptable.
func isZoneAbbr(w string) bool {
	if len(w) < 3 || len(w) > 5 {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < 'A' || w[i] > 'Z' {
			return false
		}
	}
	return w != "AM" && w != "PM"
}

func isOrdinal(w string) bool {
	switch strings.ToLower(w) {
	case "st", "nd", "rd", "th":
		return true
	}
	return false
}

// analyzer walks the tokens of one input and builds a layout and a cleaned
// value that time.Parse accepts.
type analyzer struct {
	toks          []token
	i             int
	opts          options
	layout, value []byte

	year, month, day, clock, ampm, offset, zone bool
	ambiguous                                   bool
	offsetNotUTC                                bool // the offset is not zero
	seconds                                     bool
	needsDate                                   bool // the time is unclear without a date
}

// analyzers reuses the buffers of finished analyzers.
var analyzers = sync.Pool{New: func() any { return new(analyzer) }}

func (a *analyzer) emit(layout, value string) {
	a.layout = append(a.layout, layout...)
	a.value = append(a.value, value...)
}

func (a *analyzer) peek(k int) (token, bool) {
	if a.i+k < len(a.toks) {
		return a.toks[a.i+k], true
	}
	return token{}, false
}

func (a *analyzer) errorf(format string, args ...any) error {
	return fmt.Errorf("dateparse: "+format, args...)
}

func analyze(datestr string, opts options) (result, error) {
	s := clean(datestr)
	if s == "" {
		return result{}, fmt.Errorf("dateparse: empty input")
	}
	if isDigits(s) {
		return digitsOnly(s)
	}
	if r, ok := unixFraction(s); ok {
		return r, nil
	}
	if r, ok := unixWithOffset(s); ok {
		return r, nil
	}
	a := analyzers.Get().(*analyzer)
	defer analyzers.Put(a)
	*a = analyzer{toks: tokenize(a.toks[:0], s), opts: opts, layout: a.layout[:0], value: a.value[:0]}
	for a.i < len(a.toks) {
		if err := a.step(); err != nil {
			return result{}, fmt.Errorf("%w in %q", err, datestr)
		}
	}
	timeOnly := a.clock && !a.year && !a.month && !a.day
	switch {
	case timeOnly && a.needsDate:
		return result{}, fmt.Errorf("dateparse: no date in %q", datestr)
	case timeOnly:
		// Like time.Parse, "16:14:43" is on January 1 of year 0.
	case !a.year && !(a.month && a.day):
		// Like upstream and time.Parse, "Jan 20 21:17:01" is in year 0.
		return result{}, fmt.Errorf("dateparse: no year in %q", datestr)
	case !a.month:
		return result{}, fmt.Errorf("dateparse: no month in %q", datestr)
	case a.ampm && !a.clock:
		return result{}, fmt.Errorf("dateparse: AM/PM without a time in %q", datestr)
	}
	// A dropped trailing part, such as the "+03" in "+0300 +03", leaves a space.
	r := result{layout: strings.TrimRightFunc(string(a.layout), isSpace), value: s, ambiguous: a.ambiguous}
	if string(a.value) != s {
		r.value = strings.TrimRightFunc(string(a.value), isSpace)
	}
	return r, nil
}

func (a *analyzer) step() error {
	t := a.toks[a.i]
	switch t.kind {
	case tSpace:
		a.emit(t.s, t.s)
		a.i++
		return nil
	case tNum:
		return a.number()
	case tWord:
		return a.word()
	}
	return a.separator()
}

func (a *analyzer) word() error {
	w := a.toks[a.i].s
	if equalFold(w, "utc") || equalFold(w, "gmt") {
		w = strings.ToUpper(w)
		a.toks[a.i].s = w
	}
	if !a.month {
		if l, v, ok := month(w); ok {
			if ok, err := a.dateGroup(); ok || err != nil {
				return err
			}
			a.month = true
			a.emit(l, v)
			a.i++
			return nil
		}
	}
	if l, v, ok := weekday(w); ok && !a.year && !a.day {
		a.needsDate = true // "Mon 16:14" is not on January 1
		a.emit(l, v)
		a.i++
		return nil
	}
	switch {
	case strings.EqualFold(w, "at") && a.month && !a.clock:
		a.emit(w, w) // "September 17, 2012 at 5:00pm"; no layout element starts with "a"
		a.i++
		return nil
	case (w == "T" || w == "t") && a.day && !a.clock:
		a.emit(w, w)
		a.i++
		return nil
	case (w == "Z" || w == "z") && a.clock && !a.offset && !a.zone:
		a.offset = true
		a.emit("Z07:00", "Z")
		a.i++
		return nil
	case a.clock && !a.ampm && isAMPM(w):
		a.ampm = true
		if w == "am" || w == "pm" {
			a.emit("pm", w)
		} else {
			a.emit("PM", strings.ToUpper(w))
		}
		a.i++
		return nil
	case (w == "GMT" || w == "UTC") && !a.zone && (a.followedByOffset() || a.offsetNotUTC):
		// time.Parse prefers the zone name UTC over an offset and reads
		// "GMT+0" as one name, so match these as literal text and let the
		// offset set the zone.
		a.zone = true
		a.emit(w, w)
		a.i++
		return nil
	case isZoneAbbr(w) && !a.zone && (a.clock || a.day):
		a.zone = true
		a.emit("MST", w)
		a.i++
		return nil
	}
	return a.errorf("unexpected %q", w)
}

func (a *analyzer) followedByOffset() bool {
	n, ok := a.peek(1)
	if ok && n.kind == tSpace {
		n, ok = a.peek(2)
	}
	return ok && (n.s == "+" || n.s == "-")
}

func (a *analyzer) separator() error {
	s := a.toks[a.i].s
	switch s {
	case ",":
		a.emit(s, s)
		a.i++
		return nil
	case ".":
		// The dot after an abbreviated month, as in "Oct. 7".
		if a.i > 0 && a.toks[a.i-1].kind == tWord {
			a.emit(s, s)
			a.i++
			return nil
		}
	case "'":
		// A two-digit year such as '70.
		if n, ok := a.peek(1); ok && n.kind == tNum && len(n.s) == 2 && !a.year && a.month {
			a.year = true
			a.emit("'06", "'"+n.s)
			a.i += 2
			return nil
		}
	case "+", "-":
		if a.clock || a.day {
			return a.offsetOrIgnore()
		}
	case ":":
		// "06/May/2008:08:11:17", the colon between date and time in web
		// server logs, or two of them in RabbitMQ's.
		if a.day && a.year && !a.clock {
			if n, ok := a.peek(2); ok && n.kind == tNum && a.toks[a.i+1].s == ":" {
				a.emit("::", "::")
				a.i += 2
				return nil
			}
			if n, ok := a.peek(1); ok && n.kind == tNum {
				a.emit(s, s)
				a.i++
				return nil
			}
		}
	}
	return a.errorf("unexpected %q", s)
}

// offsetOrIgnore reads a numeric UTC offset such as +0700, +07:00 or -07, or
// +7 after UTC or GMT. A second offset, as in Go's "+0300 +03" output, is a
// zone name and is dropped.
func (a *analyzer) offsetOrIgnore() error {
	sign := a.toks[a.i].s
	n, ok := a.peek(1)
	if !ok || n.kind != tNum {
		return a.errorf("unexpected %q", sign)
	}
	var prev token
	if a.i > 0 {
		prev = a.toks[a.i-1]
	}
	digits := n.s
	if len(digits) == 1 && (prev.s == "UTC" || prev.s == "GMT") {
		digits = "0" + digits
	}
	var layout, value string
	consumed := 2
	switch len(digits) {
	case 4:
		layout, value = "-0700", sign+digits
	case 2:
		layout, value = "-07", sign+digits
		if c, ok := a.peek(2); ok && c.s == ":" {
			if m, ok := a.peek(3); ok && m.kind == tNum && len(m.s) == 2 {
				layout, value = "-07:00", sign+digits+":"+m.s
				consumed = 4
			}
		}
	default:
		return a.errorf("bad UTC offset %q", sign+n.s)
	}
	if !a.clock && sign == "-" && prev.kind == tNum && consumed == 2 {
		// In "2014-04-02-15" the 15 could as well be the hour.
		return a.errorf("ambiguous %q after a date", sign+n.s)
	}
	if sign == "-" && !a.seconds && !a.zone {
		a.needsDate = true // "09:00-11:00" is a range
	}
	if !a.offset {
		a.offset = true
		a.offsetNotUTC = strings.Trim(value, "+-:0") != ""
		a.emit(layout, value)
	} else if !a.zone {
		a.zone = true // dropped, see above
	} else {
		return a.errorf("unexpected %q", sign+n.s)
	}
	a.i += consumed
	return nil
}

func (a *analyzer) number() error {
	n := a.toks[a.i].s
	next, _ := a.peek(1)

	if !a.clock && len(n) <= 2 && a.ampmFollows() {
		a.clock = true
		layout := "3"
		if len(n) == 2 {
			layout = "03"
		}
		a.emit(layout, n) // "5PM", an hour without minutes
		a.i++
		return nil
	}
	if next.kind == tSep && next.s == ":" && !a.clock {
		if ok, err := a.dateGroup(); ok || err != nil {
			return err
		}
		return a.timeOfDay()
	}
	if ok, err := a.dateGroup(); ok || err != nil {
		return err
	}
	if next.kind == tSep && isCJKMarker([]rune(next.s)[0]) {
		return a.cjk()
	}

	// "171113 14:14:20" or "20140601 10:11:12", a compact date before a
	// time (MySQL logs).
	if (len(n) == 6 || len(n) == 8) && !a.year && !a.month && next.kind == tSpace {
		if after, ok := a.peek(3); ok && after.s == ":" {
			a.year, a.month, a.day = true, true, true
			a.emit("20060102"[8-len(n):], n)
			a.i++
			return nil
		}
	}

	// "20140722105203.364", yyyymmddhhmmss with fractional seconds.
	if len(n) == 14 && a.i == 0 && next.s == "." {
		if frac, ok := a.peek(2); ok && frac.kind == tNum && len(frac.s) <= 9 && a.i+3 == len(a.toks) {
			a.year, a.month, a.day, a.clock = true, true, true, true
			a.emit("20060102150405."+strings.Repeat("0", len(frac.s)), n+"."+frac.s)
			a.i += 3
			return nil
		}
	}

	switch {
	case len(n) == 4 && !a.year:
		a.year = true
		a.emit("2006", n)
	case len(n) <= 2 && !a.day && (a.month || a.monthFollows()):
		a.day = true
		a.emit(dayLayout(n), n)
		if next.kind == tWord && isOrdinal(next.s) {
			a.i++ // "17th"
		}
	case len(n) == 2 && a.month && a.day && !a.year:
		a.year = true
		a.emit("06", n)
	default:
		return a.errorf("unexpected number %q", n)
	}
	a.i++
	return nil
}

// ampmFollows reports whether the next token, after an optional space, is AM
// or PM.
func (a *analyzer) ampmFollows() bool {
	t, ok := a.peek(1)
	if ok && t.kind == tSpace {
		t, ok = a.peek(2)
	}
	return ok && t.kind == tWord && isAMPM(t.s)
}

// monthFollows reports whether the next token after a space names a month,
// as in "7 Oct 1970".
func (a *analyzer) monthFollows() bool {
	sp, ok := a.peek(1)
	if !ok || sp.kind != tSpace {
		return false
	}
	w, ok := a.peek(2)
	if !ok || w.kind != tWord {
		return false
	}
	_, _, ok = month(w.s)
	return ok
}

func dayLayout(n string) string {
	if len(n) == 1 {
		return "2"
	}
	return "02"
}

func monthLayout(n string) string {
	if len(n) == 1 {
		return "1"
	}
	return "01"
}

func yearLayout(n string) (string, bool) {
	switch len(n) {
	case 4:
		return "2006", true
	case 2:
		return "06", true
	}
	return "", false
}

// timeOfDay reads h:mm[:ss[.fff]] with one or two digits in each field. The
// fraction may follow a dot, a comma or a colon.
func (a *analyzer) timeOfDay() error {
	var buf [4]string
	parts := buf[:0]
	var fracSep string
	j := a.i
	for {
		t := a.toks[j]
		if t.kind != tNum || len(t.s) > 2 && len(parts) < 3 {
			return a.errorf("bad time %q", t.s)
		}
		parts = append(parts, t.s)
		if j+2 >= len(a.toks) || a.toks[j+2].kind != tNum {
			break
		}
		sep := a.toks[j+1].s
		if len(parts) < 3 && sep == ":" {
			j += 2
			continue
		}
		if len(parts) == 3 && (sep == "." || sep == "," || sep == ":") {
			fracSep = sep
			j += 2
			parts = append(parts, a.toks[j].s)
			break
		}
		break
	}
	if len(parts) < 2 {
		return a.errorf("bad time")
	}
	a.clock = true
	a.seconds = len(parts) >= 3
	if len(parts[1]) == 1 || a.seconds && len(parts[2]) == 1 || fracSep == ":" {
		a.needsDate = true // "16:9" is a ratio, "10:20:30:12" a video timecode
	}
	hourLayout := "15"
	if a.hasAMPMAhead(j + 1) {
		hourLayout = "3"
		if len(parts[0]) == 2 {
			hourLayout = "03"
		}
	}
	a.emit(hourLayout, parts[0])
	a.emit(":", ":")
	a.emit(padLayout(parts[1], "4", "04"), parts[1])
	if len(parts) >= 3 {
		a.emit(":", ":")
		a.emit(padLayout(parts[2], "5", "05"), parts[2])
	}
	if len(parts) == 4 {
		frac := parts[3]
		if len(frac) > 9 {
			return a.errorf("fraction %q has more than 9 digits", frac)
		}
		sep := fracSep
		if sep == ":" {
			sep = "." // "18:31:59:257", which Go cannot parse as is
		}
		a.emit(sep, sep)
		a.emit("000000000"[:len(frac)], frac)
	}
	a.i = j + 1
	return nil
}

func (a *analyzer) hasAMPMAhead(j int) bool {
	for ; j < len(a.toks) && j <= a.i+12; j++ {
		if t := a.toks[j]; t.kind == tWord && isAMPM(t.s) {
			return true
		}
	}
	return false
}

func padLayout(n, short, long string) string {
	if len(n) == 1 {
		return short
	}
	return long
}

// cjk reads a date or time written with the markers 年 (year), 月 (month),
// 日 (day), 时 or 時 (hour), 分 (minute) and 秒 (second), as in
// 2014年04月08日 19时17分22秒.
func (a *analyzer) cjk() error {
	n, marker := a.toks[a.i].s, a.toks[a.i+1].s
	switch {
	case marker == "年" && !a.year && len(n) == 4:
		a.year = true
		a.emit("2006年", n+marker)
	case marker == "月" && !a.month && len(n) <= 2:
		a.month = true
		a.emit(monthLayout(n)+marker, n+marker)
	case marker == "日" && !a.day && len(n) <= 2:
		a.day = true
		a.emit(dayLayout(n)+marker, n+marker)
	case (marker == "时" || marker == "時") && !a.clock && len(n) <= 2:
		a.clock = true
		a.emit("15"+marker, n+marker)
		a.cjkPart("分", "4", "04")
		a.cjkPart("秒", "5", "05")
	default:
		return a.errorf("unexpected %q", n+marker)
	}
	a.i += 2
	return nil
}

// cjkPart reads the number and marker after the pair at a.i, if they are the
// given part of a time, such as 17分.
func (a *analyzer) cjkPart(marker, short, long string) {
	n, _ := a.peek(2)
	m, _ := a.peek(3)
	if n.kind == tNum && len(n.s) <= 2 && m.s == marker {
		a.emit(padLayout(n.s, short, long)+marker, n.s+marker)
		a.i += 2
	}
}

// dateGroup reads a date written as two or three parts joined by one
// separator, such as 2014-04-02, 3/31/2014, 07-Feb-2004 or 2014.05. It reports
// false, without consuming anything, when the tokens at a.i are not one.
func (a *analyzer) dateGroup() (bool, error) {
	if a.year || a.month || a.day {
		return false, nil
	}
	var buf [3]token
	items := buf[:0]
	var sep string
	j := a.i
	for {
		t := a.toks[j]
		if t.kind != tNum && (t.kind != tWord || !isMonth(t.s)) {
			return false, nil
		}
		items = append(items, t)
		if len(items) == 3 || j+2 >= len(a.toks) {
			break
		}
		s, next := a.toks[j+1], a.toks[j+2]
		if s.kind != tSep || !strings.Contains("/-.:", s.s) || (sep != "" && s.s != sep) ||
			(next.kind != tNum && (next.kind != tWord || !isMonth(next.s))) {
			break
		}
		sep = s.s
		j += 2
	}
	if len(items) < 2 {
		return false, nil
	}
	if sep == ":" && len(items[0].s) != 4 && (len(items) < 3 || len(items[2].s) != 4) {
		return false, nil // a time, not a date such as 04:02:2014
	}

	roles, ok, err := a.dateRoles(items)
	if err != nil || !ok {
		return false, err
	}
	for k, it := range items {
		if k > 0 {
			a.emit(sep, sep)
		}
		l, v := roles[k], it.s
		if it.kind == tWord {
			l, v, _ = month(it.s)
		}
		a.emit(l, v)
	}
	a.i = j + 1
	if t, ok := a.peek(0); ok && t.kind == tWord && isOrdinal(t.s) && a.day {
		a.i++
	}
	return true, nil
}

func isMonth(w string) bool {
	_, _, ok := month(w)
	return ok
}

// dateRoles returns the layout element for each item of a date group, or false
// if the items do not form a date.
func (a *analyzer) dateRoles(items []token) (roles [3]string, ok bool, err error) {
	monthAt := -1
	for k, it := range items {
		if it.kind == tWord {
			if monthAt >= 0 {
				return roles, false, nil
			}
			monthAt = k
		}
	}

	if monthAt >= 0 {
		// One month name and one or two numbers: four digits is the year, and
		// of the others the first is the day and a later one a 2-digit year.
		a.month = true
		for k, it := range items {
			switch {
			case k == monthAt:
			case len(it.s) == 4 && !a.year:
				a.year = true
				roles[k] = "2006"
			case len(it.s) <= 2 && !a.day:
				a.day = true
				roles[k] = dayLayout(it.s)
			case len(it.s) == 2 && !a.year:
				a.year = true
				roles[k] = "06"
			default:
				return roles, false, a.errorf("unexpected number %q", it.s)
			}
		}
		return roles, true, nil
	}

	first, second := items[0].s, items[1].s
	if len(first) == 4 {
		// Year first: 2014-04-02, 2014/4/2, 2014.05.
		if len(second) > 2 || len(items) == 3 && len(items[2].s) > 2 {
			return roles, false, a.errorf("bad date")
		}
		a.year, a.month = true, true
		roles[0], roles[1] = "2006", monthLayout(second)
		if len(items) == 3 {
			a.day = true
			roles[2] = dayLayout(items[2].s)
		}
		return roles, true, nil
	}
	if len(items) != 3 || len(first) > 2 || len(second) > 2 {
		return roles, false, nil
	}
	yl, ok := yearLayout(items[2].s)
	if !ok {
		return roles, false, a.errorf("bad year %q", items[2].s)
	}
	monthFirst, err := a.monthFirst(atoi(first), atoi(second))
	if err != nil {
		return roles, false, err
	}
	a.year, a.month, a.day = true, true, true
	roles[2] = yl
	if monthFirst {
		roles[0], roles[1] = monthLayout(first), dayLayout(second)
	} else {
		roles[0], roles[1] = dayLayout(first), monthLayout(second)
	}
	return roles, true, nil
}

// monthFirst decides whether a numeric date x/y/year has the month first. A
// part above 12 can only be the day; otherwise the preference decides.
func (a *analyzer) monthFirst(x, y int) (bool, error) {
	switch {
	case x > 12 && y > 12:
		return false, a.errorf("no month in %d/%d", x, y)
	case x > 12:
		return false, nil
	case y > 12:
		return true, nil
	}
	a.ambiguous = true
	return a.opts.preferMonthFirst, nil
}

func atoi(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}
