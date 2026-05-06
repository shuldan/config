package config

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"
	"text/template"
	"time"
)

func deepMerge(dest, src map[string]any) map[string]any {
	result := make(map[string]any, len(dest)+len(src))
	maps.Copy(result, dest)
	for k, v := range src {
		if destNested, ok := result[k].(map[string]any); ok {
			if srcNested, ok := v.(map[string]any); ok {
				result[k] = deepMerge(destNested, srcNested)
				continue
			}
		}
		result[k] = v
	}
	return result
}

func normalizeKeys(m map[string]any) map[string]any {
	result := make(map[string]any, len(m))
	for k, v := range m {
		key := strings.ToLower(k)
		if nested, ok := v.(map[string]any); ok {
			result[key] = normalizeKeys(nested)
		} else {
			result[key] = v
		}
	}
	return result
}

func deepCopyMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	result := make(map[string]any, len(m))
	for k, v := range m {
		switch val := v.(type) {
		case map[string]any:
			result[k] = deepCopyMap(val)
		case []any:
			result[k] = deepCopySlice(val)
		default:
			result[k] = v
		}
	}
	return result
}

func deepCopySlice(s []any) []any {
	if s == nil {
		return nil
	}
	result := make([]any, len(s))
	for i, v := range s {
		switch val := v.(type) {
		case map[string]any:
			result[i] = deepCopyMap(val)
		case []any:
			result[i] = deepCopySlice(val)
		default:
			result[i] = v
		}
	}
	return result
}

func flattenMap(m map[string]any, prefix string) map[string]any {
	result := make(map[string]any)
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "_" + k
		}
		if nested, ok := v.(map[string]any); ok {
			maps.Copy(result, flattenMap(nested, key))
		} else {
			result[strings.ToLower(key)] = v
		}
	}
	return result
}

func interpolateRecursive(data map[string]any, env map[string]any) (map[string]any, error) {
	result := make(map[string]any, len(data))
	for key, value := range data {
		switch v := value.(type) {
		case string:
			resolved, err := resolveTemplate(v, env)
			if err != nil {
				return nil, &InterpolationError{Key: key, Cause: err}
			}
			result[key] = resolved
		case map[string]any:
			nested, err := interpolateRecursive(v, env)
			if err != nil {
				return nil, err
			}
			result[key] = nested
		default:
			result[key] = value
		}
	}
	return result, nil
}

var templateFuncs = template.FuncMap{
	"default": func(fallback string, val any) string {
		if val == nil {
			return fallback
		}
		s := fmt.Sprintf("%v", val)
		if s == "" {
			return fallback
		}
		return s
	},
}

func resolveTemplate(s string, data map[string]any) (string, error) {
	if !strings.Contains(s, "{{") {
		return s, nil
	}

	tmpl, err := template.New("").
		Option("missingkey=zero").
		Funcs(templateFuncs).
		Parse(s)
	if err != nil {
		return "", fmt.Errorf("invalid template %q: %w", s, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("template execution failed for %q: %w", s, err)
	}
	return buf.String(), nil
}

func coerce(val any, targetType reflect.Type) (reflect.Value, error) {
	if val == nil {
		return reflect.Zero(targetType), nil
	}

	valReflect := reflect.ValueOf(val)

	if targetType == durationType {
		return coerceToDuration(val)
	}

	if valReflect.Type().AssignableTo(targetType) {
		return valReflect, nil
	}

	if valReflect.Type().ConvertibleTo(targetType) {
		return valReflect.Convert(targetType), nil
	}

	if isNumericKind(targetType.Kind()) {
		if str, ok := val.(string); ok {
			return coerceStringToNumeric(str, targetType)
		}
	}

	if m, ok := val.(map[string]any); ok && targetType.Kind() == reflect.Struct {
		return coerceMapToStruct(m, targetType)
	}

	if targetType.Kind() == reflect.Slice {
		return coerceToSlice(val, targetType)
	}

	return reflect.Value{}, fmt.Errorf("cannot convert %T to %v", val, targetType)
}

var durationType = reflect.TypeFor[time.Duration]()

func coerceToDuration(val any) (reflect.Value, error) {
	switch v := val.(type) {
	case string:
		d, err := time.ParseDuration(v)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("cannot parse %q as duration: %w", v, err)
		}
		return reflect.ValueOf(d), nil
	case time.Duration:
		return reflect.ValueOf(v), nil
	case int64:
		return reflect.ValueOf(time.Duration(v)), nil
	case int:
		return reflect.ValueOf(time.Duration(v)), nil
	case float64:
		return reflect.ValueOf(time.Duration(int64(v))), nil
	default:
		return reflect.Value{}, fmt.Errorf("cannot convert %T to time.Duration", val)
	}
}

func coerceStringToNumeric(str string, targetType reflect.Type) (reflect.Value, error) {
	n, err := parseNumericString(str, targetType.Kind())
	if err != nil {
		return reflect.Value{}, fmt.Errorf("cannot parse %q as %v: %w", str, targetType.Kind(), err)
	}
	return reflect.ValueOf(n).Convert(targetType), nil
}

func coerceMapToStruct(m map[string]any, t reflect.Type) (reflect.Value, error) {
	v := reflect.New(t).Elem()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get("config")
		if tag == "" {
			tag = strings.ToLower(field.Name)
		}

		val, ok := m[tag]
		if !ok {
			continue
		}

		coerced, err := coerce(val, field.Type)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("field %q: %w", field.Name, err)
		}
		v.Field(i).Set(coerced)
	}

	return v, nil
}

func coerceToSlice(val any, targetType reflect.Type) (reflect.Value, error) {
	srcSlice, ok := val.([]any)
	if !ok {
		return reflect.Value{}, fmt.Errorf("cannot convert %T to slice", val)
	}

	elemType := targetType.Elem()
	result := reflect.MakeSlice(targetType, 0, len(srcSlice))

	for i, item := range srcSlice {
		coerced, err := coerce(item, elemType)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("slice element [%d]: %w", i, err)
		}
		result = reflect.Append(result, coerced)
	}

	return result, nil
}

func parseNumericString(str string, kind reflect.Kind) (any, error) {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(str, 10, 64)
		return n, err
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(str, 10, 64)
		return n, err
	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(str, 64)
		return n, err
	}
	return nil, fmt.Errorf("unsupported numeric kind: %v", kind)
}

func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func flattenKeyPaths(m map[string]any, prefix string) []string {
	var keys []string
	for k, v := range m {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}
		if nested, ok := v.(map[string]any); ok {
			keys = append(keys, flattenKeyPaths(nested, fullKey)...)
		} else {
			keys = append(keys, fullKey)
		}
	}
	return keys
}
