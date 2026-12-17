# validate

[![Go Reference](https://pkg.go.dev/badge/github.com/uchaloop/validate.svg)](https://pkg.go.dev/github.com/uchaloop/validate) [![CI](https://github.com/uchaloop/validate/actions/workflows/ci.yml/badge.svg)](https://github.com/uchaloop/validate/actions/workflows/ci.yml) [![License: MIT](https://img.shields.io/github/license/uchaloop/validate)](LICENSE)

**Collect validation errors and report every problem in one pass.**
The zero value is ready to use. The package depends only on the standard library
and preserves error causes for `errors.Is` and `errors.As`.

[Install](#installation) · [Quick start](#quick-start) · [Contract](#how-it-works) · [Reference](#reference)

This branch supports Go 1.20 or later.

## Installation

```sh
go get github.com/uchaloop/validate
```

## Quick start

Save this program as `main.go` in an application module after installation:

```go
package main

import (
	"fmt"
	"time"

	"github.com/uchaloop/validate"
)

var _ validate.Validator = Config{}

type Config struct {
	Host    string
	Timeout time.Duration
}

func (c Config) Validate() error {
	var errs validate.Errors

	errs.Require(c.Timeout > 0, "timeout must be positive, got %s", c.Timeout)
	errs.Require(len(c.Host) != 0, "host is required")

	return errs.Err()
}

func main() {
	if err := (Config{Timeout: -time.Second}).Validate(); err != nil {
		fmt.Println(err)
	}
}
```

Run `go run .`. Expected output:

```text
timeout must be positive, got -1s
host is required
```

## How it works

`validate.Validator` requires a single method, `Validate() error`. Return nil
for a valid value. The declaration above checks at compile time that `Config`
implements the interface. If you define `Validate` on `*Config`, use
`var _ validate.Validator = (*Config)(nil)` instead.

Implementations can use `validate.Errors` to report multiple problems.

| Method | Behavior |
|---|---|
| `Add(err)` | Record a non-nil error interface |
| `Addf(format, args...)` | Record a formatted error, including `%w` wrapping |
| `Require(isValid, format, args...)` | Record a formatted error when the condition is false |
| `Err()` | Join recorded errors in order, or return nil if empty |

`Err()` does not clear the accumulator. Later additions do not change the list
of errors in an earlier result. The underlying error objects remain shared;
they are not deep-copied. Do not copy an Errors after first use. Synchronize
access to an accumulator when any caller may add errors; there is no internal lock.

## Errors and safe checks

- Go evaluates all arguments before calling `Require`. Guard field access and
  expensive expressions with an `if` when needed.
- `Add(nil)` is ignored. A typed nil pointer in an error interface is recorded.
  Its `Error` method must handle a nil receiver if the result is formatted.
- Use `errors.Is` and `errors.As` to inspect causes, including those wrapped
  with `%w`. Keep secrets out of messages and wrapped errors. Sanitize external
  errors before exposing diagnostics.

## Reference

- [API reference](https://pkg.go.dev/github.com/uchaloop/validate)
- [Runnable examples](example_test.go)
- [CHANGELOG](CHANGELOG.md)

## License

[MIT](LICENSE)
