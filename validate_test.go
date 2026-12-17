package validate

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
)

type nilReceiverError struct{}

func (*nilReceiverError) Error() string { return "typed nil error" }

type formattingProbe struct {
	calls int
}

func (p *formattingProbe) String() string {
	p.calls++

	return "formatted"
}

func TestErrorsAggregate(t *testing.T) {
	var errs Errors

	errs.Add(nil) // ignored
	errs.Add(errors.New("first"))
	errs.Addf("second %d", 2)
	errs.Require(false, "third %s", "x")
	errs.Require(true, "not added")

	err := errs.Err()
	if err == nil {
		t.Fatal("Err() = nil, want aggregated error")
	}

	msg := err.Error()
	for _, want := range []string{"first", "second 2", "third x"} {
		if !strings.Contains(msg, want) {
			t.Errorf("aggregated error %q does not contain %q", msg, want)
		}
	}
	if strings.Contains(msg, "not added") {
		t.Errorf("satisfied Require must not add an error: %q", msg)
	}
}

func TestEmptyIsNil(t *testing.T) {
	var errs Errors

	if err := errs.Err(); err != nil {
		t.Fatalf("empty Err() = %v, want nil", err)
	}
}

func TestErrorsIsCompatible(t *testing.T) {
	errSentinel := errors.New("sentinel")

	var errs Errors

	errs.Add(errSentinel)
	errs.Addf("other")

	if !errors.Is(errs.Err(), errSentinel) {
		t.Fatal("errors.Is should find the recorded sentinel")
	}
}

func TestErrorsPreserveCauses(t *testing.T) {
	errCause := &strconv.NumError{
		Func: "ParseInt",
		Num:  "invalid",
		Err:  strconv.ErrSyntax,
	}

	var errs Errors

	errs.Addf("port: %w", errCause)
	errs.Require(false, "nested: %w", io.EOF)

	err := errs.Err()

	var errGot *strconv.NumError

	if !errors.As(err, &errGot) || errGot != errCause {
		t.Fatal("typed cause was lost")
	}

	if !errors.Is(err, strconv.ErrSyntax) || !errors.Is(err, io.EOF) {
		t.Fatal("wrapped causes were lost")
	}
}

func TestErrorsSnapshots(t *testing.T) {
	var errs Errors

	errs.Addf("first")
	errs.Addf("second")

	errFirst := errs.Err()
	if errFirst.Error() != "first\nsecond" || errs.Err().Error() != errFirst.Error() {
		t.Fatal("order changed or Err consumed errors")
	}

	errs.Addf("third")
	if errFirst.Error() != "first\nsecond" {
		t.Fatal("previous result changed after Add")
	}

	if errs.Err().Error() != "first\nsecond\nthird" {
		t.Fatal("new error missing")
	}
}

func TestAddNilLeavesEmpty(t *testing.T) {
	var errs Errors

	errs.Add(nil)
	if err := errs.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
}

func TestAddPreservesTypedNil(t *testing.T) {
	var (
		errCause *nilReceiverError
		errs     Errors
	)

	errs.Add(errCause)
	err := errs.Err()
	if err == nil {
		t.Fatal("typed nil error was discarded")
	}

	var errGot *nilReceiverError

	if !errors.As(err, &errGot) || errGot != nil {
		t.Fatal("typed nil cause was not preserved")
	}
	if err.Error() != "typed nil error" {
		t.Fatalf("unexpected message: %q", err.Error())
	}
}

func TestErrorsKeepDuplicates(t *testing.T) {
	var errs Errors

	errCause := errors.New("repeated")
	errs.Add(errCause)
	errs.Add(errCause)

	if err := errs.Err(); err == nil || err.Error() != "repeated\nrepeated" {
		t.Fatalf("duplicate errors: %v", err)
	}
}

func TestErrorsJoinSingleCause(t *testing.T) {
	var errs Errors

	errCause := errors.New("single")
	errs.Add(errCause)

	joined, ok := errs.Err().(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("single error does not support Unwrap() []error")
	}

	causes := joined.Unwrap()
	if len(causes) != 1 || causes[0] != errCause {
		t.Fatalf("unexpected direct causes: %v", causes)
	}
}

func TestAddfMultipleCauses(t *testing.T) {
	var errs Errors

	errs.Addf("read: %w, close: %w", io.EOF, io.ErrClosedPipe)
	err := errs.Err()
	if !errors.Is(err, io.EOF) || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("missing wrapped cause: %v", err)
	}
}

func TestErrorsAsFirstMatch(t *testing.T) {
	var (
		errs   Errors
		errGot *strconv.NumError
	)

	errFirst := &strconv.NumError{Func: "ParseInt", Num: "x", Err: strconv.ErrSyntax}
	errs.Addf("port: %w", errFirst)
	errs.Add(&strconv.NumError{Func: "ParseInt", Num: "y", Err: strconv.ErrSyntax})

	if !errors.As(errs.Err(), &errGot) || errGot != errFirst {
		t.Fatalf("first matching cause: got %v, want %v", errGot, errFirst)
	}
}

func TestFormatting(t *testing.T) {
	tests := []struct {
		name   string
		format string
		args   []any
	}{
		{name: "escaped percent", format: "progress: 100%%"},
		{name: "missing argument", format: "port: %d"},
		{name: "extra argument", format: "invalid port", args: []any{42}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var added, required Errors

			want := fmt.Errorf(tt.format, tt.args...).Error()
			added.Addf(tt.format, tt.args...)
			required.Require(false, tt.format, tt.args...)

			if err := added.Err(); err == nil || err.Error() != want {
				t.Errorf("Addf: got %v, want %q", err, want)
			}
			if err := required.Err(); err == nil || err.Error() != want {
				t.Errorf("Require: got %v, want %q", err, want)
			}
		})
	}
}

func TestRequireSkipsFormatting(t *testing.T) {
	var (
		errs  Errors
		probe formattingProbe
	)

	errs.Require(true, "value: %s", &probe)
	if probe.calls != 0 || errs.Err() != nil {
		t.Fatal("a passing check formatted its argument or recorded an error")
	}

	errs.Require(false, "value: %s", &probe)
	if probe.calls != 1 {
		t.Fatalf("String calls = %d, want 1", probe.calls)
	}
}
