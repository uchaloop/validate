package validate_test

import (
	"errors"
	"testing"

	"github.com/uchaloop/validate"
)

var benchmarkErr error

func BenchmarkRequireValid(b *testing.B) {
	benchmarkRequire(b, true)
}

func BenchmarkRequireInvalid(b *testing.B) {
	benchmarkRequire(b, false)
}

func benchmarkRequire(b *testing.B, isValid bool) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		var errs validate.Errors

		errs.Require(isValid, "timeout must be positive")
		benchmarkErr = errs.Err()
	}
}

func BenchmarkAddf(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		var errs validate.Errors

		errs.Addf("invalid port: %d", 42)
		benchmarkErr = errs.Err()
	}
}

func BenchmarkErrorsAggregate(b *testing.B) {
	errHost := errors.New("host is required")
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var errs validate.Errors

		errs.Add(errHost)
		errs.Require(true, "timeout must be positive")
		errs.Require(false, "interval must be positive")
		errs.Addf("invalid port: %d", 42)
		benchmarkErr = errs.Err()
	}
}
