# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.7.0] - 2026-12-30

### Added

- Times with no date, such as `16:14:43` and `5PM`, parse on January 1 of year
  0, like `time.Parse`. They were errors before. Input that may not be a time of
  day, such as `16:9`, `09:00-11:00` or `Mon 16:14`, is still an error.

## [0.6.0] - 2026-12-30

### Added

- `ParseStrictIn`, which is `ParseStrict` for strings read in a given location.

## [0.5.0] - 2026-12-30

### Fixed

- `2019-10-21 23:56:20 -0700 UTC` and `23:56:20 UTC -0700` were read as UTC,
  ignoring the offset. The offset now wins.

### Added

- RabbitMQ log times (`8-Mar-2018::14:09:27`), Chinese and Japanese times
  (`19时17分22秒`), git's raw dates (`1112911993 -0700`), and lowercase `utc`
  and `gmt`.

## [0.4.0] - 2026-12-25

### Added

- Compact dates before a time (`20140601 10:11:12`), compact timestamps with
  fractional seconds (`20140722105203.364`) and Unix seconds with a fraction
  (`1573583039.370`).
- Dates with no year, such as syslog's `Jan 20 21:17:01`, parse in year 0,
  like upstream and `time.Parse`. A numeric month and day such as `4/2` is
  still an error.

## [0.3.0] - 2026-12-24

### Changed

- Parsing is about 2.5 times faster and makes far fewer allocations. Results
  are unchanged.
- The minimum Go version is now 1.18, down from 1.26.

## [0.2.0] - 2026-12-24

### Fixed

- `5:30 PMZ` was read as 05:30, with `PMZ` taken for a time zone.
- `2014-04-02-15` was read as midnight at UTC-15. It is now an error, because
  the `15` could also be the hour.
- The `ParseFormat` documentation now lists the formats whose layout cannot
  parse the original string.

### Added

- Hours without minutes (`5PM`), one-digit offsets after UTC or GMT (`UTC+5`),
  `Tues`, `Weds`, `Thur` and `Thurs`, lowercase `t` and `z`, and no-break
  spaces.

## [0.1.0] - 2026-12-19

### Added

- `ParseAny`, `ParseIn`, `ParseLocal`, `MustParse`, `ParseStrict` and
  `ParseFormat`, with the same signatures as `github.com/araddon/dateparse`.
- `PreferMonthFirst` and `RetryAmbiguousDateWithSwap` options.
- The 321 parse cases from araddon/dateparse as a compatibility test suite,
  regression tests for its open issues, and a fuzz test.

[Unreleased]: https://github.com/pouya1364/dateparse/compare/v0.7.0...HEAD
[0.7.0]: https://github.com/pouya1364/dateparse/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/pouya1364/dateparse/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/pouya1364/dateparse/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/pouya1364/dateparse/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/pouya1364/dateparse/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/pouya1364/dateparse/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/pouya1364/dateparse/releases/tag/v0.1.0
