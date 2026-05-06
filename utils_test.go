package config

import (
	"reflect"
	"testing"
	"time"
)

func TestDeepMerge_Empty(t *testing.T) {
	t.Parallel()
	result := deepMerge(make(map[string]any), make(map[string]any))
	if result == nil {
		t.Error("expected empty map result")
	}
}

func TestDeepMerge_Simple(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"a": 1}
	src := map[string]any{"b": 2}
	result := deepMerge(dest, src)
	if result["a"] != 1 || result["b"] != 2 {
		t.Error("expected merged values")
	}
}

func TestDeepMerge_Nested(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"x": map[string]any{"a": 1}}
	src := map[string]any{"x": map[string]any{"b": 2}}
	result := deepMerge(dest, src)
	nested := result["x"].(map[string]any)
	if nested["a"] != 1 || nested["b"] != 2 {
		t.Error("expected deeply merged nested maps")
	}
}

func TestDeepMerge_Override(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"a": 1}
	src := map[string]any{"a": 2}
	result := deepMerge(dest, src)
	if result["a"] != 2 {
		t.Error("expected src value to override")
	}
}

func TestDeepMerge_NilDest(t *testing.T) {
	t.Parallel()
	src := map[string]any{"b": 2}
	result := deepMerge(nil, src)
	if result["b"] != 2 {
		t.Error("expected src values")
	}
}

func TestDeepMerge_NilSrc(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"a": 1}
	result := deepMerge(dest, nil)
	if result["a"] != 1 {
		t.Error("expected dest values")
	}
}

func TestDeepMerge_DeepNestedOverride(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"a": map[string]any{"b": map[string]any{"c": 1}}}
	src := map[string]any{"a": map[string]any{"b": map[string]any{"d": 2}}}
	result := deepMerge(dest, src)
	val := result["a"].(map[string]any)["b"].(map[string]any)
	if val["c"] != 1 || val["d"] != 2 {
		t.Error("expected deep nested merge")
	}
}

func TestDeepMerge_SrcNotMap(t *testing.T) {
	t.Parallel()
	dest := map[string]any{"a": map[string]any{"b": 1}}
	src := map[string]any{"a": "string"}
	result := deepMerge(dest, src)
	if result["a"] != "string" {
		t.Error("expected src value override")
	}
}

func TestNormalizeKeys_Basic(t *testing.T) {
	t.Parallel()
	m := map[string]any{"Key": "value"}
	result := normalizeKeys(m)
	if result["key"] != "value" {
		t.Error("expected lowercase key")
	}
}

func TestNormalizeKeys_Nested(t *testing.T) {
	t.Parallel()
	m := map[string]any{"Key": map[string]any{"NestedKey": "value"}}
	result := normalizeKeys(m)
	nested := result["key"].(map[string]any)
	if nested["nestedkey"] != "value" {
		t.Error("expected nested lowercase keys")
	}
}

func TestNormalizeKeys_NilValue(t *testing.T) {
	t.Parallel()
	m := map[string]any{"Key": nil}
	result := normalizeKeys(m)
	if result["key"] != nil {
		t.Error("expected nil value preserved")
	}
}

func TestNormalizeKeys_EmptyMap(t *testing.T) {
	t.Parallel()
	result := normalizeKeys(make(map[string]any))
	if result == nil {
		t.Error("expected empty map for empty input")
	}
}

func TestDeepCopyMap_Basic(t *testing.T) {
	t.Parallel()
	m := map[string]any{"a": 1}
	result := deepCopyMap(m)
	result["a"] = 2
	if m["a"] != 1 {
		t.Error("expected independent copy")
	}
}

func TestDeepCopyMap_Nested(t *testing.T) {
	t.Parallel()
	m := map[string]any{"a": map[string]any{"b": 1}}
	result := deepCopyMap(m)
	result["a"].(map[string]any)["b"] = 2
	if m["a"].(map[string]any)["b"] != 1 {
		t.Error("expected deep copy")
	}
}

func TestDeepCopyMap_Slice(t *testing.T) {
	t.Parallel()
	m := map[string]any{"a": []any{1, 2, 3}}
	result := deepCopyMap(m)
	result["a"].([]any)[0] = 99
	if m["a"].([]any)[0] == 99 {
		t.Error("expected deep copy of slice")
	}
}

func TestDeepCopyMap_Nil(t *testing.T) {
	t.Parallel()
	result := deepCopyMap(nil)
	if result != nil {
		t.Error("expected nil for nil input")
	}
}

func TestDeepCopySlice_Basic(t *testing.T) {
	t.Parallel()
	s := []any{1, 2, 3}
	result := deepCopySlice(s)
	result[0] = 99
	if s[0] == 99 {
		t.Error("expected independent copy")
	}
}

func TestDeepCopySlice_Nested(t *testing.T) {
	t.Parallel()
	s := []any{map[string]any{"a": 1}, map[string]any{"b": 2}}
	result := deepCopySlice(s)
	result[0].(map[string]any)["a"] = 99
	if s[0].(map[string]any)["a"] == 99 {
		t.Error("expected deep copy of nested maps")
	}
}

func TestDeepCopySlice_Nil(t *testing.T) {
	t.Parallel()
	result := deepCopySlice(nil)
	if result != nil {
		t.Error("expected nil for nil input")
	}
}

func TestFlattenMap_Basic(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": "value"}
	result := flattenMap(m, "")
	if result["key"] != "value" {
		t.Error("expected value in flat map")
	}
}

func TestFlattenMap_Nested(t *testing.T) {
	t.Parallel()
	m := map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}
	result := flattenMap(m, "")
	if result["outer_inner"] != "value" {
		t.Error("expected flattened key")
	}
}

func TestFlattenMap_WithPrefix(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": "value"}
	result := flattenMap(m, "app")
	if result["app_key"] != "value" {
		t.Error("expected prefixed key")
	}
}

func TestFlattenMap_DeepNested(t *testing.T) {
	t.Parallel()
	m := map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": "value",
			},
		},
	}
	result := flattenMap(m, "")
	if result["a_b_c"] != "value" {
		t.Error("expected deep flattened key")
	}
}

func TestFlattenMap_EmptyMap(t *testing.T) {
	t.Parallel()
	result := flattenMap(nil, "")
	if result == nil {
		t.Error("expected empty map for nil input")
	}
}

func TestInterpolateRecursive_StringValue(t *testing.T) {
	t.Parallel()
	data := map[string]any{"key": "value"}
	result, err := interpolateRecursive(data, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result["key"] != "value" {
		t.Error("expected value preserved")
	}
}

func TestInterpolateRecursive_Nested(t *testing.T) {
	t.Parallel()
	data := map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}
	result, err := interpolateRecursive(data, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result["outer"] == nil {
		t.Error("expected nested preserved")
	}
}

func TestCoerce_NilValue(t *testing.T) {
	t.Parallel()
	result, err := coerce(nil, reflect.TypeFor[int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != 0 {
		t.Error("expected zero value")
	}
}

func TestCoerce_Assignable(t *testing.T) {
	t.Parallel()
	result, err := coerce(42, reflect.TypeFor[int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != 42 {
		t.Error("expected same value")
	}
}

func TestCoerce_Convertible(t *testing.T) {
	t.Parallel()
	result, err := coerce(int64(42), reflect.TypeFor[int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != 42 {
		t.Error("expected converted value")
	}
}

func TestCoerce_StringToNumeric(t *testing.T) {
	t.Parallel()
	result, err := coerce("123", reflect.TypeFor[int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != 123 {
		t.Error("expected converted value")
	}
}

func TestCoerce_DurationString(t *testing.T) {
	t.Parallel()
	result, err := coerce("1s", reflect.TypeFor[time.Duration]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Second {
		t.Error("expected 1s duration")
	}
}

func TestCoerce_DurationInt(t *testing.T) {
	t.Parallel()
	result, err := coerce(1, reflect.TypeFor[time.Duration]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Duration(1) {
		t.Error("expected duration from int")
	}
}

func TestCoerce_DurationFloat(t *testing.T) {
	t.Parallel()
	result, err := coerce(float64(1), reflect.TypeFor[time.Duration]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Duration(1) {
		t.Error("expected duration from float")
	}
}

func TestCoerce_MapToStruct(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
		Age  int `config:"age"`
	}
	m := map[string]any{"name": "John", "age": 30}
	result, err := coerce(m, reflect.TypeFor[Target]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface().(Target).Name != "John" {
		t.Error("expected struct with name")
	}
}

func TestCoerce_Slice(t *testing.T) {
	t.Parallel()
	result, err := coerce([]any{1, 2, 3}, reflect.TypeFor[[]int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(result.Interface().([]int)) != 3 {
		t.Error("expected slice with 3 elements")
	}
}

func TestCoerce_InvalidSlice(t *testing.T) {
	t.Parallel()
	_, err := coerce("not a slice", reflect.TypeFor[[]int]())
	if err == nil {
		t.Error("expected error for invalid slice")
	}
}

func TestParseNumericString_Int(t *testing.T) {
	t.Parallel()
	result, err := parseNumericString("123", reflect.Int)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != int64(123) {
		t.Error("expected int64 value")
	}
}

func TestParseNumericString_Uint(t *testing.T) {
	t.Parallel()
	result, err := parseNumericString("123", reflect.Uint)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != uint64(123) {
		t.Error("expected uint64 value")
	}
}

func TestParseNumericString_Float(t *testing.T) {
	t.Parallel()
	result, err := parseNumericString("3.14", reflect.Float64)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != 3.14 {
		t.Error("expected float64 value")
	}
}

func TestParseNumericString_Invalid(t *testing.T) {
	t.Parallel()
	_, err := parseNumericString("abc", reflect.Int)
	if err == nil {
		t.Error("expected error for invalid number")
	}
}

func TestIsNumericKind_Int(t *testing.T) {
	t.Parallel()
	if !isNumericKind(reflect.Int) {
		t.Error("expected true for Int")
	}
}

func TestIsNumericKind_Uint(t *testing.T) {
	t.Parallel()
	if !isNumericKind(reflect.Uint) {
		t.Error("expected true for Uint")
	}
}

func TestIsNumericKind_Float(t *testing.T) {
	t.Parallel()
	if !isNumericKind(reflect.Float64) {
		t.Error("expected true for Float64")
	}
}

func TestIsNumericKind_String(t *testing.T) {
	t.Parallel()
	if isNumericKind(reflect.String) {
		t.Error("expected false for String")
	}
}

func TestFlattenKeyPaths_Basic(t *testing.T) {
	t.Parallel()
	m := map[string]any{"key": "value"}
	result := flattenKeyPaths(m, "")
	if len(result) != 1 || result[0] != "key" {
		t.Error("expected single key")
	}
}

func TestFlattenKeyPaths_Nested(t *testing.T) {
	t.Parallel()
	m := map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}
	result := flattenKeyPaths(m, "")
	if len(result) != 1 || result[0] != "outer.inner" {
		t.Error("expected nested key path")
	}
}

func TestFlattenKeyPaths_Deep(t *testing.T) {
	t.Parallel()
	m := map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": "value",
			},
		},
	}
	result := flattenKeyPaths(m, "")
	if len(result) != 1 || result[0] != "a.b.c" {
		t.Error("expected deep key path")
	}
}

func TestFlattenKeyPaths_Multiple(t *testing.T) {
	t.Parallel()
	m := map[string]any{
		"key1": "val1",
		"key2": "val2",
	}
	result := flattenKeyPaths(m, "")
	if len(result) != 2 {
		t.Error("expected two keys")
	}
}

func TestResolveTemplate_NoTemplate(t *testing.T) {
	t.Parallel()
	result, err := resolveTemplate("plain text", nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != "plain text" {
		t.Error("expected unchanged text")
	}
}

func TestResolveTemplate_WithTemplate(t *testing.T) {
	t.Parallel()
	data := map[string]any{"HOST": "localhost", "PORT": 8080}
	result, err := resolveTemplate("{{ .HOST }}:{{ .PORT }}", data)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != "localhost:8080" {
		t.Errorf("expected resolved template, got %q", result)
	}
}

func TestResolveTemplate_Default(t *testing.T) {
	t.Parallel()
	data := map[string]any{"PORT": nil}
	result, err := resolveTemplate("{{ .PORT | default \"8080\" }}", data)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != "8080" {
		t.Errorf("expected default value, got %q", result)
	}
}

func TestResolveTemplate_InvalidTemplate(t *testing.T) {
	t.Parallel()
	_, err := resolveTemplate("{{ .INVALID", nil)
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

func TestCoerceMapToStruct_Basic(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
		Age  int `config:"age"`
	}
	m := map[string]any{"name": "John", "age": 30}
	_, err := coerceMapToStruct(m, reflect.TypeFor[Target]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCoerceMapToStruct_Unexported(t *testing.T) {
	t.Parallel()
	type Target struct {
		name string
	}
	m := map[string]any{"name": "John"}
	result, err := coerceMapToStruct(m, reflect.TypeFor[Target]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.FieldByName("Name").IsValid() {
		t.Error("expected unexported field skipped")
	}
}

func TestCoerceMapToStruct_FieldNotInMap(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
		Age  int
	}
	m := map[string]any{}
	result, err := coerceMapToStruct(m, reflect.TypeFor[Target]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.FieldByName("Name").Interface() != "" {
		t.Error("expected zero value")
	}
}

func TestCoerceMapToStruct_WithConfigTag(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string `config:"name"`
	}
	m := map[string]any{"name": "John"}
	result, err := coerceMapToStruct(m, reflect.TypeFor[Target]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.FieldByName("Name").Interface() != "John" {
		t.Error("expected John")
	}
}

func TestCoerceMapToStruct_CoerceError(t *testing.T) {
	t.Parallel()
	type Target struct {
		Age int
	}
	m := map[string]any{"age": "not a number"}
	_, err := coerceMapToStruct(m, reflect.TypeFor[Target]())
	if err == nil {
		t.Error("expected error for coerce failure")
	}
}

func TestCoerceToSlice_Basic(t *testing.T) {
	t.Parallel()
	src := []any{1, 2, 3}
	result, err := coerceToSlice(src, reflect.TypeFor[[]int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(result.Interface().([]int)) != 3 {
		t.Error("expected slice with 3 elements")
	}
}

func TestCoerceToSlice_NotSlice(t *testing.T) {
	t.Parallel()
	_, err := coerceToSlice("not slice", reflect.TypeFor[[]int]())
	if err == nil {
		t.Error("expected error for non-slice")
	}
}

func TestCoerceToSlice_Nested(t *testing.T) {
	t.Parallel()
	src := []any{map[string]any{"a": 1}, map[string]any{"b": 2}}
	_, err := coerceToSlice(src, reflect.TypeFor[[]map[string]any]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCoerceToDuration_String(t *testing.T) {
	t.Parallel()
	result, err := coerceToDuration("1s")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Second {
		t.Error("expected 1 second")
	}
}

func TestCoerceToDuration_Direct(t *testing.T) {
	t.Parallel()
	result, err := coerceToDuration(time.Second)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Second {
		t.Error("expected same duration")
	}
}

func TestCoerceToDuration_Int64(t *testing.T) {
	t.Parallel()
	result, err := coerceToDuration(int64(1000))
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.Interface() != time.Duration(1000) {
		t.Error("expected duration from int64")
	}
}

func TestCoerceToDuration_InvalidString(t *testing.T) {
	t.Parallel()
	_, err := coerceToDuration("invalid")
	if err == nil {
		t.Error("expected error for invalid duration")
	}
}

func TestCoerce_NonConvertible(t *testing.T) {
	t.Parallel()
	_, err := coerce("string", reflect.TypeFor[map[string]int]())
	if err == nil {
		t.Error("expected error for non-convertible")
	}
}

func TestCoerceStringToNumeric_Basic(t *testing.T) {
	t.Parallel()
	_, err := coerceStringToNumeric("123", reflect.TypeFor[int]())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
