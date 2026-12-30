# dateparse

[![Go Reference](https://pkg.go.dev/badge/github.com/pouya1364/dateparse.svg)](https://pkg.go.dev/github.com/pouya1364/dateparse)
[![CI](https://github.com/pouya1364/dateparse/actions/workflows/ci.yml/badge.svg)](https://github.com/pouya1364/dateparse/actions/workflows/ci.yml)

Parse date strings in formats you don't know ahead of time, with zero
dependencies.

It is a drop-in replacement for
[araddon/dateparse](https://github.com/araddon/dateparse), which has had no
release since 2021. The API is the same, so switching means changing the import
path.

**Why switch?** araddon/dateparse can return the wrong time without an error. It
reads `2014-04-02 5PM` as 12:00:05; this package returns 17:00:00. See
[all differences](#differences-from-araddondateparse).

This package passes 316 of araddon/dateparse's 321 parse test cases. The other
five expect the wrong time, because upstream ignores the offset in strings such
as `5:00pm UTC-05`.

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
t, err = dateparse.ParseStrictIn("2013-02-01 00:00:00", denver) // 07:00 UTC

// Get a Go layout you can reuse with time.Parse:
layout, err := dateparse.ParseFormat("2013-02-01 00:00:00") // "2006-01-02 15:04:05"
```

| Function | Strings with no zone are read in |
|---|---|
| `ParseAny` | UTC |
| `ParseIn(s, loc)` | `loc` |
| `ParseLocal` | `time.Local` |
| `ParseStrict` | UTC |
| `ParseStrictIn(s, loc)` | `loc` |

A date with no year, such as syslog's `Jan 20 21:17:01`, is in year 0, as
with `time.Parse`. A time with no date, such as `16:14:43` or `5PM`, is on
January 1 of year 0. In a location such as `America/Denver`, a time that long
ago has the local mean time offset (-06:59:56), so use `Clock()` to get the
time of day.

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

## Switching from araddon/dateparse

Change the import path. The function names, signatures and options are the same.

```diff
-import "github.com/araddon/dateparse"
+import "github.com/pouya1364/dateparse"
```

To try it without changing any code, or if one of your dependencies imports
araddon/dateparse, add a `replace` to your main module's `go.mod` and run
`go mod tidy`:

```
replace github.com/araddon/dateparse => github.com/pouya1364/dateparse v0.6.0
```

The `replace` applies to the whole build, so every dependency that imports
araddon/dateparse switches too.

Before you switch, check the differences below. If you store or compare parsed
dates, some values will change.

## Differences from araddon/dateparse

Compared with its latest commit, `6b43995` from April 2021.

**Upstream returns the wrong time, without an error:**

| Input | araddon/dateparse | This package |
|---|---|---|
| `2014-04-02 5PM` | 12:00:05 | 17:00:00 |
| `2014-04-02 05:30:15 PM -0500` | 17:30:05 UTC | 17:30:15 -05:00 |
| `2014-04-02 10:00:00 UTC+5` | 10:00:05 UTC | 10:00:00 +05:00 |
| `2014-04-02 10:00:00 UTC-05` | 10:00:00 UTC | 10:00:00 -05:00 |
| `2019-10-21 23:56:20 -0700 UTC` | 23:56:20 UTC | 23:56:20 -07:00 |
| `Miami, Florida` | 0000-01-01 00:00:00 UTC | error |

**Upstream returns an error, this package parses:**

- dates that can only be day first: `13/02/2014`, `24.12.2026`, `13-02-2015`
- a comma before the time: `4/2/2014, 5:00 PM`
- JavaScript dates: `Thu Jan 28 2021 15:28:21 GMT+0000 (Coordinated Universal Time)`
- a month and year: `Apr 2014`
- a compact date before a time: `20140601 10:11:12`
- compact timestamps with fractional seconds: `20140722105203.364`
- Unix seconds with a fraction: `1573583039.370`
- a time with no date: `16:14:43`, `5:30 PM`
- RabbitMQ log times: `8-Mar-2018::14:09:27`
- Chinese and Japanese times: `2014年04月08日 19时17分22秒`
- git's raw dates: `1112911993 -0700`
- leading and trailing spaces, and no-break spaces
- `ParseStrict` with a month name, such as `31-Oct-22`

**Upstream parses, this package returns an error:**

- `2014-04-02-15`: the `15` could be an hour or a UTC offset.
  `2014-04-02-05:00` is read as an offset.
- `2014-04-02 17:30 PM`: 17:30 is not a 12-hour time
- `1/1/1`: a one-digit year
- a numeric month and day with no year, such as `4/2`
- fractions of a second with more than 9 digits, which upstream cuts off
- `ParseIn` with a nil location, which upstream treats as UTC

**Upstream issues this package handles:**

| Issue | Input | Result |
|---|---|---|
| [#77](https://github.com/araddon/dateparse/issues/77) | `16:14:43` | 0000-01-01 16:14:43 |
| [#96](https://github.com/araddon/dateparse/issues/96) | `2019-10-21 23:56:20 -0700 UTC` | 2019-10-21 23:56:20 -07:00 |
| [#99](https://github.com/araddon/dateparse/issues/99) | `20140601 10:11:12` | 2014-06-01 10:11:12 |
| [#121](https://github.com/araddon/dateparse/issues/121) | `1573583039.370` | 2019-11-12 18:23:59.37 |
| [#129](https://github.com/araddon/dateparse/issues/129) | `15.07.2021 05:37:00` | 2021-07-15 05:37:00 |
| [#141](https://github.com/araddon/dateparse/issues/141) | `2013 May 02 11:37:55` | 2013-05-02 11:37:55 |
| [#143](https://github.com/araddon/dateparse/issues/143) | `20140722105203.364` | 2014-07-22 10:52:03.364 |
| [#150](https://github.com/araddon/dateparse/issues/150) | `Feb 8, 2009 12:57:51 am` | 2009-02-08 00:57:51 |
| [#152](https://github.com/araddon/dateparse/issues/152) | `31-Oct-22` | 2022-10-31 00:00:00 |
| [#155](https://github.com/araddon/dateparse/issues/155) | `13-02-2015` | 2015-02-13 00:00:00 |
| [#157](https://github.com/araddon/dateparse/issues/157) | `Thu Jan 28 2021 15:28:21 GMT+0000 (Coordinated Universal Time)` | 2021-01-28 15:28:21 |
| [#158](https://github.com/araddon/dateparse/issues/158) | `September 17, 2012 at 5:00pm UTC-05` | 2012-09-17 17:00:00 -05:00 |
| [#166](https://github.com/araddon/dateparse/issues/166) | `01-02-2006 15:04:05` | 2006-01-02 15:04:05 |

Each one is covered by a test. Results are in UTC unless an offset is shown.

**Other changes:**

- `ParseStrictIn` is new: strict parsing in a location
  ([#114](https://github.com/araddon/dateparse/issues/114)).
- `ParseFormat` returns `Z07:00` for a trailing `Z`, which also formats times
  outside UTC correctly. It returns an error for Unix timestamps, which have no
  layout.
- `RetryAmbiguousDateWithSwap` is accepted but does nothing, because dates that
  can only be read one way always parse.
- Error messages differ. `errors.Is(err, dateparse.ErrAmbiguousMMDD)` still
  works.

**Speed:** parsing five typical dates takes 2.1 µs, compared with 1.3 µs
upstream. It uses 6 allocations and 136 bytes, compared with 16 and 1,528.

Not supported: times with no date that may be something else, such as the ratio
`16:9` or the range `09:00-11:00`, and Unix timestamps with fewer than 10
digits. An 8-digit number is read as `yyyymmdd`.

## Other forks

[itlightning/dateparse](https://github.com/itlightning/dateparse) is an actively
maintained fork of the original code, with many community fixes, stricter
validation and performance work. Look at it too if you want to stay close to the
original parser.

This package is a new implementation with the same API. One difference in
behavior: a date that can only be day first, such as `31/03/2023`, parses here
by default. In that fork it needs the `RetryAmbiguousDateWithSwap` option,
according to its README.

## Credits

The test cases in [compat_test.go](compat_test.go) come from
araddon/dateparse by Aaron Raddon, MIT licensed. The parser is a new
implementation.

## License

[MIT](LICENSE)
