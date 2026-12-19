# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-19

### Added

- `ParseAny`, `ParseIn`, `ParseLocal`, `MustParse`, `ParseStrict` and
  `ParseFormat`, with the same signatures as `github.com/araddon/dateparse`.
- `PreferMonthFirst` and `RetryAmbiguousDateWithSwap` options.
- The 321 parse cases from araddon/dateparse as a compatibility test suite,
  regression tests for its open issues, and a fuzz test.

[Unreleased]: https://github.com/pouya1364/dateparse/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/pouya1364/dateparse/releases/tag/v0.1.0
