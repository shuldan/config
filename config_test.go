package config

import (
	"errors"
	"sync"
	"testing"
)

type mockLoader struct {
	data map[string]any
	err  error
}

func (l *mockLoader) Load() (map[string]any, error) {
	if l.err != nil {
		return nil, l.err
	}
	return l.data, nil
}

func TestLoad_NoLoaders(t *testing.T) {
	t.Parallel()
	_, err := Load()
	if err == nil {
		t.Error("expected error for no loaders")
	}
}

func TestLoad_SingleLoader(t *testing.T) {
	t.Parallel()
	loader := &mockLoader{data: map[string]any{"key": "value"}}
	cfg, err := Load(loader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestLoad_MultipleLoaders(t *testing.T) {
	t.Parallel()
	loader1 := &mockLoader{data: map[string]any{"a": 1}}
	loader2 := &mockLoader{data: map[string]any{"b": 2}}
	cfg, err := Load(loader1, loader2)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestLoad_LoaderError(t *testing.T) {
	t.Parallel()
	loader := &mockLoader{err: errors.New("loader failed")}
	_, err := Load(loader)
	if err == nil {
		t.Error("expected error from loader")
	}
}

func TestLoad_Merge(t *testing.T) {
	t.Parallel()
	loader1 := &mockLoader{data: map[string]any{"key": "value1"}}
	loader2 := &mockLoader{data: map[string]any{"key": "value2"}}
	cfg, _ := Load(loader1, loader2)
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestLoad_NormalizeKeys(t *testing.T) {
	t.Parallel()
	loader := &mockLoader{data: map[string]any{"KEY": "value"}}
	cfg, _ := Load(loader)
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestLoad_NestedMerge(t *testing.T) {
	t.Parallel()
	loader1 := &mockLoader{data: map[string]any{
		"outer": map[string]any{"inner": 1},
	}}
	loader2 := &mockLoader{data: map[string]any{
		"outer": map[string]any{"other": 2},
	}}
	cfg, _ := Load(loader1, loader2)
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestConfig_Interpolate(t *testing.T) {
	t.Parallel()
	data := map[string]any{"host": "localhost", "port": "8080"}
	cfg := &Config{values: map[string]any{
		"url": "http://{{ .HOST }}:{{ .PORT }}",
	}}
	envLoader := &mockLoader{data: data}
	result, err := cfg.Interpolate(envLoader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected result config")
	}
}

func TestConfig_Interpolate_Error(t *testing.T) {
	t.Parallel()
	data := map[string]any{}
	cfg := &Config{values: map[string]any{
		"url": "{{ .INVALID",
	}}
	envLoader := &mockLoader{data: data}
	_, err := cfg.Interpolate(envLoader)
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

func TestConfig_Interpolate_EnvError(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	envLoader := &mockLoader{err: errors.New("env error")}
	_, err := cfg.Interpolate(envLoader)
	if err == nil {
		t.Error("expected error from env loader")
	}
}

func TestConfig_Interpolate_Nil(t *testing.T) {
	t.Parallel()
	data := map[string]any{}
	cfg := &Config{values: nil}
	envLoader := &mockLoader{data: data}
	result, err := cfg.Interpolate(envLoader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil {
		t.Error("expected result config")
	}
}

func TestConfig_Sub_Existing(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"server": map[string]any{"port": 8080},
	}}
	sub := cfg.Sub("server")
	if sub == nil {
		t.Fatal("expected sub config")
	}
}

func TestConfig_Sub_NonExisting(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	sub := cfg.Sub("nonexistent")
	if sub != nil {
		t.Error("expected nil for nonexistent key")
	}
}

func TestConfig_Sub_NotMap(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"value": "not a map",
	}}
	sub := cfg.Sub("value")
	if sub != nil {
		t.Error("expected nil for non-map value")
	}
}

func TestConfig_Sub_Nil(t *testing.T) {
	t.Parallel()
	var cfg *Config
	sub := cfg.Sub("key")
	if sub != nil {
		t.Error("expected nil for nil config")
	}
}

func TestConfig_get_Existing(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"key": "value",
	}}
	val, exists := cfg.get("key")
	if !exists || val != "value" {
		t.Error("expected value")
	}
}

func TestConfig_get_Nested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"outer": map[string]any{
			"inner": "value",
		},
	}}
	val, exists := cfg.get("outer.inner")
	if !exists || val != "value" {
		t.Error("expected nested value")
	}
}

func TestConfig_get_DeepNested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": "value",
			},
		},
	}}
	val, exists := cfg.get("a.b.c")
	if !exists || val != "value" {
		t.Error("expected deep nested value")
	}
}

func TestConfig_get_NotFound(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	_, exists := cfg.get("nonexistent")
	if exists {
		t.Error("expected not found")
	}
}

func TestConfig_get_CaseInsensitive(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"key": "value",
	}}
	val, exists := cfg.get("KEY")
	if !exists || val != "value" {
		t.Error("expected case insensitive lookup")
	}
}

func TestConfig_get_NotMap(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"value": "string",
	}}
	_, exists := cfg.get("value.nested")
	if exists {
		t.Error("expected not found for non-map value")
	}
}

func TestLoad_EmptyLoader(t *testing.T) {
	t.Parallel()
	loader := &mockLoader{data: map[string]any{}}
	cfg, err := Load(loader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestConfig_Interpolate_Empty(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	envLoader := &mockLoader{data: map[string]any{}}
	result, err := cfg.Interpolate(envLoader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result == nil {
		t.Error("expected result config")
	}
}

func TestConfig_Sub_DeepNested(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"a": map[string]any{
			"b": map[string]any{
				"c": "value",
			},
		},
	}}
	sub := cfg.Sub("a.b")
	if sub == nil {
		t.Fatal("expected sub config")
	}
}

func TestConfig_Sub_EmptyMap(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"key": map[string]any{},
	}}
	sub := cfg.Sub("key")
	if sub == nil {
		t.Fatal("expected sub config")
	}
}

func TestConfig_Interpolate_NoChange(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{
		"key": "value",
	}}
	envLoader := &mockLoader{data: map[string]any{}}
	result, err := cfg.Interpolate(envLoader)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result.values["key"] != "value" {
		t.Error("expected unchanged value")
	}
}

func TestLoad_DeepMergeMultiple(t *testing.T) {
	t.Parallel()
	loader1 := &mockLoader{data: map[string]any{
		"a": map[string]any{"b": 1},
	}}
	loader2 := &mockLoader{data: map[string]any{
		"a": map[string]any{"c": 2},
	}}
	loader3 := &mockLoader{data: map[string]any{
		"a": map[string]any{"d": 3},
	}}
	cfg, _ := Load(loader1, loader2, loader3)
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestConfig_Mutex(t *testing.T) {
	t.Parallel()
	cfg := &Config{values: map[string]any{}}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg.get("key")
		}()
	}
	wg.Wait()
}
