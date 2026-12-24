# dateparse

[![Go Reference](https://pkg.go.dev/badge/github.com/pouya1364/dateparse.svg)](https://pkg.go.dev/github.com/pouya1364/dateparse)
[![CI](https://github.com/pouya1364/dateparse/actions/workflows/ci.yml/badge.svg)](https://github.com/pouya1364/dateparse/actions/workflows/ci.yml)

Parse date strings in formats you don't know ahead of time, with zero
dependencies.

It is a drop-in replacement for
[araddon/dateparse](https://github.com/araddon/dateparse), which has had no
release since 2021. The API is the same, so switching means changing the import
path. It passes araddon/dateparse's own test cases, and it fixes bugs that are
still open in that project.

```sh
go get github.com/pouya1364/dateparse
```

## Usage

```go
t, err := dateparse.ParseAny("Mon Jan  2 15:04:05 MST 2006")
t, err = dateparse.ParseAny("2014-04-26 17:24:37.123")
t, err = dateparse.ParseAny("06/May/2008:08:11:17 -0700")
t, err = dateparse.ParseAny("1332151919") // Unix seconds; ms, µs and ns work too

// A string with no zone is read in loc instead of UTC.
denver, _ := time.LoadLocation("America/Denver")
t, err = dateparse.ParseIn("2013-02-01 00:00:00", denver) // 07:00 UTC

// 04/02/2014 is April 2 by default. Ask for day first:
t, err = dateparse.ParseAny("04/02/2014", dateparse.PreferMonthFirst(false))

// Or refuse to guess:
_, err = dateparse.ParseStrict("04/02/2014") // errors.Is(err, dateparse.ErrAmbiguousMMDD)

// Get a Go layout you can reuse with time.Parse:
layout, err := dateparse.ParseFormat("2013-02-01 00:00:00") // "2006-01-02 15:04:05"
```

| Function | Strings with no zone are read in |
|---|---|
| `ParseAny` | UTC |
| `ParseIn(s, loc)` | `loc` |
| `ParseLocal` | `time.Local` |

The parser works out a Go layout for the input and hands it to `time.Parse` or
`time.ParseInLocation`. So zone abbreviations such as `MST` follow the time
package's rules: they are looked up in `time.Local` (or `loc`) and become a
fixed zone with offset 0 if unknown there. A numeric offset in the string
always wins.

Formats covered include RFC 3339/ISO 8601, RFC 1123/822/850, ANSIC, Unix
`date`, JavaScript `Date.toString()`, nginx and Apache logs, `mm/dd/yyyy`,
`dd-Mon-yy`, `yyyymmdd`, written dates like "oct 7, 1970" and
"September 17th, 2012 at 5:00pm", Chinese `2014年04月08日`, and Unix
timestamps. See [compat_test.go](compat_test.go) for the full list.

## Differences from araddon/dateparse

- **Dates that can only be read one way parse.** `13/02/2014` and
  `29-06-2016` are 13 February and 29 June, not an error.
  `RetryAmbiguousDateWithSwap` is kept for compatibility but does nothing.
- **An offset after `UTC` counts.** `5:00pm UTC-05` is 22:00 UTC; upstream
  ignores the offset and returns 17:00 UTC
  ([#158](https://github.com/araddon/dateparse/issues/158)).
- **JavaScript dates with `GMT+0000` parse**
  ([#157](https://github.com/araddon/dateparse/issues/157)).
- **Leading and trailing whitespace is ignored**, and no-break spaces count as
  spaces.
- **An hour can stand alone.** `2014-04-02 5PM` is 17:00; upstream returns
  12:00:05.
- **A bare `-15` after a date is an error.** In `2014-04-02-15` it could be an
  hour or a UTC offset. `2014-04-02-05:00` is read as an offset.
- **`ParseFormat` returns `Z07:00` for a trailing `Z`**, which formats
  non-UTC times correctly, where upstream returns a literal `Z`. It returns an
  error for Unix timestamps, which have no layout.

Also fixed from upstream's open issues: `13-02-2015`
([#155](https://github.com/araddon/dateparse/issues/155)), `31-Oct-22`
([#152](https://github.com/araddon/dateparse/issues/152)) and
`01-02-2006 15:04:05`
([#166](https://github.com/araddon/dateparse/issues/166)).

Not supported: Unix timestamps of fewer than 10 digits. An 8-digit number is
read as `yyyymmdd`
([#153](https://github.com/araddon/dateparse/issues/153)).

## Credits

The test cases in [compat_test.go](compat_test.go) come from
araddon/dateparse by Aaron Raddon, MIT licensed. The parser is a new
implementation.

## License

[MIT](LICENSE)
