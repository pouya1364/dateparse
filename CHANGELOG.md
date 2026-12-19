# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `ParseAny`, `ParseIn`, `ParseLocal`, `MustParse`, `ParseStrict` and
  `ParseFormat`, with the same signatures as `github.com/araddon/dateparse`.
- `PreferMonthFirst` and `RetryAmbiguousDateWithSwap` options.
- The 321 parse cases from araddon/dateparse as a compatibility test suite,
  regression tests for its open issues, and a fuzz test.
