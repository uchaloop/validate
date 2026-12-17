// Package validate collects validation errors in insertion order.
// The zero value of Errors is ready to use. Errors.Err combines errors with
// [errors.Join], preserving their causes for [errors.Is] and [errors.As].
//
// Keep sensitive values out of messages and wrapped errors.
package validate

import (
	"errors"
	"fmt"
)

// Validator is implemented by values that check their own validity.
type Validator interface {
	// Validate returns nil if the value is valid, or an error describing the problems.
	Validate() error
}

// Errors collects validation errors in insertion order. The zero value is ready
// to use. Do not copy an Errors after first use. Calls that access the same
// accumulator must be synchronized when any caller may add errors.
type Errors struct {
	errs []error
}

// Add records err when the error interface is non-nil. An interface containing
// a typed nil pointer is recorded; its Error method must support that receiver
// if the joined result is formatted. No reflection-based nil filtering is done.
func (e *Errors) Add(err error) {
	if err != nil {
		e.errs = append(e.errs, err)
	}
}

// Addf records a new formatted error using fmt.Errorf, including %w wrapping.
func (e *Errors) Addf(format string, args ...any) {
	e.errs = append(e.errs, fmt.Errorf(format, args...))
}

// Require calls [Errors.Addf] when isValid is false. Arguments are evaluated
// before the call, so guard dependent or expensive expressions with an if.
func (e *Errors) Require(isValid bool, format string, args ...any) {
	if !isValid {
		e.Addf(format, args...)
	}
}

// Err returns nil if no errors were recorded. Otherwise it uses [errors.Join]
// even for one error. Later additions leave earlier results unchanged.
// The underlying error values are shared.
func (e *Errors) Err() error {
	return errors.Join(e.errs...)
}
