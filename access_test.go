package config

import (
	"testing"
)

func TestGet_Basic(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	val, err := Get[string](cfg, "key")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "value" {
		t.Errorf("expected value, got %v", val)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	_, err := Get[string](cfg, "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent key")
	}
}

func TestGet_Default(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	val, err := Get[string](cfg, "nonexistent", "default")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "default" {
		t.Errorf("expected default, got %v", val)
	}
}

func TestGet_NilConfig(t *testing.T) {
	t.Parallel()
	_, err := Get[string](nil, "key")
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestGet_TypeCoerce(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"num": "123"}}
	val, err := Get[int](cfg, "num")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 123 {
		t.Errorf("expected 123, got %v", val)
	}
}

func TestGet_NilValue(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": nil}}
	val, err := Get[string](cfg, "key")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "" {
		t.Errorf("expected empty string, got %v", val)
	}
}

func TestMustGet_Success(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	val := MustGet[string](cfg, "key")
	if val != "value" {
		t.Errorf("expected value, got %v", val)
	}
}

func TestMustGet_Panic(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic")
		}
	}()
	MustGet[string](cfg, "nonexistent")
}

func TestUnmarshal_Success(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
		Age  int
	}
	cfg := &Config{values: map[string]any{
		"data": map[string]any{
			"name": "John",
			"age":  30,
		},
	}}
	val, err := Unmarshal[Target](cfg, "data")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val.Name != "John" {
		t.Errorf("expected John, got %v", val.Name)
	}
}

func TestUnmarshal_NotFound(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
	}
	cfg := &Config{values: map[string]any{}}
	_, err := Unmarshal[Target](cfg, "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent key")
	}
}

func TestUnmarshal_NotMap(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string
	}
	cfg := &Config{values: map[string]any{
		"data": "not a map",
	}}
	_, err := Unmarshal[Target](cfg, "data")
	if err == nil {
		t.Error("expected error for non-map value")
	}
}

func TestUnmarshal_NilConfig(t *testing.T) {
	t.Parallel()
	type Target struct{}
	_, err := Unmarshal[Target](nil, "key")
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestUnmarshal_WithConfigTag(t *testing.T) {
	t.Parallel()
	type Target struct {
		Name string `config:"name"`
	}
	cfg := &Config{values: map[string]any{
		"data": map[string]any{
			"name": "John",
		},
	}}
	val, err := Unmarshal[Target](cfg, "data")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val.Name != "John" {
		t.Errorf("expected John, got %v", val.Name)
	}
}

func TestHas_True(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	if !Has(cfg, "key") {
		t.Error("expected true for existing key")
	}
}

func TestHas_False(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	if Has(cfg, "nonexistent") {
		t.Error("expected false for nonexistent key")
	}
}

func TestHas_NilConfig(t *testing.T) {
	t.Parallel()
	if Has(nil, "key") {
		t.Error("expected false for nil config")
	}
}

func TestAll_Basic(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	result := All(cfg)
	if result["key"] != "value" {
		t.Errorf("expected value, got %v", result["key"])
	}
}

func TestAll_NilConfig(t *testing.T) {
	t.Parallel()
	result := All(nil)
	if result != nil {
		t.Error("expected nil for nil config")
	}
}

func TestAll_IndependentCopy(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	result := All(cfg)
	result["key"] = "modified"
	if cfg.values["key"] == "modified" {
		t.Error("expected independent copy")
	}
}

func TestKeys_Basic(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"a": 1,
		"b": 2,
	}}
	result := Keys(cfg)
	if len(result) != 2 {
		t.Error("expected 2 keys")
	}
}

func TestKeys_Nested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}}
	result := Keys(cfg)
	if len(result) != 1 || result[0] != "outer.inner" {
		t.Error("expected nested key path")
	}
}

func TestKeys_NilConfig(t *testing.T) {
	t.Parallel()
	result := Keys(nil)
	if result != nil {
		t.Error("expected nil for nil config")
	}
}

func TestKeys_Sorted(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"z": 1,
		"a": 2,
		"m": 3,
	}}
	result := Keys(cfg)
	if result[0] != "a" || result[2] != "z" {
		t.Error("expected sorted keys")
	}
}

func TestGet_Nested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}}
	val, err := Get[string](cfg, "outer.inner")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "value" {
		t.Errorf("expected value, got %v", val)
	}
}

func TestGet_DefaultNested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	val, err := Get[string](cfg, "outer.inner", "default")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "default" {
		t.Errorf("expected default, got %v", val)
	}
}

func TestGet_Interface(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": "value"}}
	val, err := Get[any](cfg, "key")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "value" {
		t.Errorf("expected value, got %v", val)
	}
}

func TestUnmarshal_Nested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"data": map[string]any{
			"nested": map[string]any{
				"value": "test",
			},
		},
	}}
	type Inner struct {
		Value string
	}
	type Target struct {
		Nested Inner
	}
	val, err := Unmarshal[Target](cfg, "data")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val.Nested.Value != "test" {
		t.Errorf("expected nested value, got %v", val.Nested.Value)
	}
}

func TestGet_Bool(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"flag": true}}
	val, err := Get[bool](cfg, "flag")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != true {
		t.Errorf("expected true, got %v", val)
	}
}

func TestGet_Float(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"num": 3.14}}
	val, err := Get[float64](cfg, "num")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 3.14 {
		t.Errorf("expected 3.14, got %v", val)
	}
}

func TestGet_Duration(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"duration": "1s"}}
	_, err := Get[interface{}](cfg, "duration")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestHas_Nested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}}
	if !Has(cfg, "outer.inner") {
		t.Error("expected true for nested key")
	}
}

func TestAll_Empty(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	result := All(cfg)
	if len(result) != 0 {
		t.Error("expected empty map")
	}
}

func TestGet_EmptyValue(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{"key": ""}}
	val, err := Get[string](cfg, "key")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != "" {
		t.Errorf("expected empty string, got %v", val)
	}
}

func TestUnmarshal_NonStruct(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"data": "not a struct",
	}}
	_, err := Unmarshal[string](cfg, "data")
	if err == nil {
		t.Error("expected error for non-struct target")
	}
}
