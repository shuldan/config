package config

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
)

func Get[T any](cfg *Config, key string, defaultVal ...T) (T, error) {
	var zero T

	if cfg == nil {
		return zero, errors.New("config is nil")
	}

	cfg.mu.RLock()
	defer cfg.mu.RUnlock()

	val, exists := cfg.get(key)
	if !exists {
		if len(defaultVal) > 0 {
			return defaultVal[0], nil
		}
		return zero, &KeyNotFoundError{Key: key}
	}

	targetType := reflect.TypeFor[T]()

	if targetType.Kind() == reflect.Interface {
		if result, ok := val.(T); ok {
			return result, nil
		}
		return zero, &ConversionError{Key: key, Value: val, ToType: targetType, Cause: errors.New("not assignable to interface")}
	}

	coerced, err := coerce(val, targetType)
	if err != nil {
		return zero, &ConversionError{Key: key, Value: val, ToType: targetType, Cause: err}
	}

	return coerced.Interface().(T), nil
}

func MustGet[T any](cfg *Config, key string) T {
	val, err := Get[T](cfg, key)
	if err != nil {
		panic(fmt.Sprintf("config: %v", err))
	}
	return val
}

func Unmarshal[T any](cfg *Config, key string) (T, error) {
	var zero T

	if cfg == nil {
		return zero, errors.New("config is nil")
	}

	cfg.mu.RLock()
	defer cfg.mu.RUnlock()

	val, exists := cfg.get(key)
	if !exists {
		return zero, &KeyNotFoundError{Key: key}
	}

	m, ok := val.(map[string]any)
	if !ok {
		return zero, fmt.Errorf("key %q is not a map (got %T), cannot unmarshal to struct", key, val)
	}

	targetType := reflect.TypeOf(zero)
	if targetType.Kind() != reflect.Struct {
		return zero, fmt.Errorf("Unmarshal target must be a struct, got %v", targetType.Kind())
	}

	result, err := coerceMapToStruct(m, targetType)
	if err != nil {
		return zero, fmt.Errorf("unmarshal key %q: %w", key, err)
	}
	return result.Interface().(T), nil
}

func Has(cfg *Config, key string) bool {
	if cfg == nil {
		return false
	}
	cfg.mu.RLock()
	defer cfg.mu.RUnlock()
	_, exists := cfg.get(key)
	return exists
}

func All(cfg *Config) map[string]any {
	if cfg == nil {
		return nil
	}
	cfg.mu.RLock()
	defer cfg.mu.RUnlock()
	return deepCopyMap(cfg.values)
}

func Keys(cfg *Config) []string {
	if cfg == nil {
		return nil
	}
	cfg.mu.RLock()
	defer cfg.mu.RUnlock()
	keys := flattenKeyPaths(cfg.values, "")
	sort.Strings(keys)
	return keys
}
