# Changelog

All notable changes to this module are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this module adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-17

This is the first stable release of `validate`. The public API and behavior
of `Errors` and `Validator` are unchanged from v0.2.0. The module still
requires Go 1.20 or later.

### Added

- CI now checks public API compatibility with `apidiff`.

## [0.2.0] - 2026-12-17

### Added

- Add `Validator` for values that implement `Validate() error`. Existing types
  with this method already satisfy the interface.

## [0.1.2] - 2026-12-17

### Changed

- Lower the minimum Go version from 1.27 to 1.20. The public API and error
  aggregation behavior are unchanged.
- Clarify how `Require` evaluates arguments and how `Err` preserves wrapped
  causes in the package documentation and README.

### Added

- Regression tests for duplicate errors, multiple `%w` operands, first-match
  behavior in `errors.As` and formatting in `Require`.
- Benchmarks for `Require`, `Addf` and error aggregation.

## [0.1.1] - 2026-11-09

### Changed

- Clarify insertion order, repeatable Err results, shared error objects and
  synchronization requirements in GoDoc and README.
- Document typed nil errors, eager Require argument evaluation and sensitive
  diagnostics. Preserve Require as a public naming exception; behavior and
  signatures are unchanged.
- Rename the internal boolean parameter to isValid.

### Added

- Tests for wrapped causes, earlier result stability, Add(nil) and typed nil
  errors, plus a complete README quick start.

## [0.1.0] - 2026-09-01

Previously distributed as `github.com/uchaloop/confmaker/validate`. Update the
import path; the API is unchanged.

### Added

- `Errors`, an accumulator whose zero value is ready to use: `Add` records a
  non-nil error, `Addf` formats one, `Require` records one when a condition does
  not hold, and `Err` joins them or returns nil. `errors.Is` and `errors.As`
  reach each recorded error.
- Runnable examples, compiled by `go test`.

[Unreleased]: https://github.com/uchaloop/validate/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/uchaloop/validate/compare/v0.2.0...v1.0.0
[0.2.0]: https://github.com/uchaloop/validate/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/uchaloop/validate/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/uchaloop/validate/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/uchaloop/validate/releases/tag/v0.1.0
