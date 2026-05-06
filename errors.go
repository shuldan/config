package config

import (
	"fmt"
	"reflect"
)

type KeyNotFoundError struct {
	Key string
}

func (e *KeyNotFoundError) Error() string {
	return fmt.Sprintf("key not found: %s", e.Key)
}

type ConversionError struct {
	Key    string
	Value  any
	ToType reflect.Type
	Cause  error
}

func (e *ConversionError) Error() string {
	return fmt.Sprintf("cannot convert key %q (value %v of type %T) to %v: %v",
		e.Key, e.Value, e.Value, e.ToType, e.Cause)
}

func (e *ConversionError) Unwrap() error {
	return e.Cause
}

type InterpolationError struct {
	Key   string
	Cause error
}

func (e *InterpolationError) Error() string {
	return fmt.Sprintf("interpolation failed for key %q: %v", e.Key, e.Cause)
}

func (e *InterpolationError) Unwrap() error {
	return e.Cause
}
