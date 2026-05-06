package config

import (
	"errors"
	"reflect"
	"testing"
)

func TestKeyNotFoundError_Error(t *testing.T) {
	t.Parallel()
	e := KeyNotFoundError{Key: "test.key"}
	expected := "key not found: test.key"
	if e.Error() != expected {
		t.Errorf("expected %q, got %q", expected, e.Error())
	}
}

func TestKeyNotFoundError_EmptyKey(t *testing.T) {
	t.Parallel()
	e := KeyNotFoundError{Key: ""}
	if e.Error() != "key not found: " {
		t.Errorf("expected %q, got %q", "key not found: ", e.Error())
	}
}

func TestConversionError_Error(t *testing.T) {
	t.Parallel()
	cause := errors.New("invalid value")
	e := ConversionError{
		Key:    "port",
		Value:  "abc",
		ToType: reflect.TypeFor[int](),
		Cause:  cause,
	}
	msg := e.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
}

func TestConversionError_Unwrap(t *testing.T) {
	t.Parallel()
	cause := errors.New("invalid value")
	e := ConversionError{Key: "test", Value: nil, ToType: nil, Cause: cause}
	if !errors.Is(&e, cause) {
		t.Error("expected unwrap to return cause")
	}
}

func TestConversionError_NilCause(t *testing.T) {
	t.Parallel()
	e := ConversionError{Key: "test", Value: nil, ToType: nil, Cause: nil}
	if e.Unwrap() != nil {
		t.Error("expected nil unwrap")
	}
}

func TestInterpolationError_Error(t *testing.T) {
	t.Parallel()
	cause := errors.New("template error")
	e := InterpolationError{Key: "host", Cause: cause}
	msg := e.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
}

func TestInterpolationError_Unwrap(t *testing.T) {
	t.Parallel()
	cause := errors.New("template error")
	e := InterpolationError{Key: "host", Cause: cause}
	if !errors.Is(&e, cause) {
		t.Error("expected unwrap to return cause")
	}
}

func TestInterpolationError_NilCause(t *testing.T) {
	t.Parallel()
	e := InterpolationError{Key: "host", Cause: nil}
	if e.Unwrap() != nil {
		t.Error("expected nil unwrap")
	}
}

func TestErrorFormatting_WithFormat(t *testing.T) {
	t.Parallel()
	e := KeyNotFoundError{Key: "server.port"}
	expected := "key not found: server.port"
	if expected != e.Error() {
		t.Errorf("expected %q, got %q", expected, e.Error())
	}
}

func TestErrorFormatting_WithSpecialChars(t *testing.T) {
	t.Parallel()
	e := KeyNotFoundError{Key: "key.with.special/chars"}
	if e.Error() == "" {
		t.Error("expected non-empty error message")
	}
}
