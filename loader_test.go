package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromYAML_CreatesLoader(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "test.yaml")
	os.WriteFile(path, []byte("key: value"), 0644)
	loader := FromYAML(path)
	if _, ok := loader.(*YAMLLoader); !ok {
		t.Error("expected YAMLLoader type")
	}
}

func TestFromJSON_CreatesLoader(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "test.json")
	os.WriteFile(path, []byte("{}"), 0644)
	loader := FromJSON(path)
	if _, ok := loader.(*JSONLoader); !ok {
		t.Error("expected JSONLoader type")
	}
}

func TestFromENV_CreatesLoader(t *testing.T) {
	t.Parallel()
	loader := FromENV("TEST_")
	if _, ok := loader.(*ENVLoader); !ok {
		t.Error("expected ENVLoader type")
	}
}

func TestFromENVWithSeparator_Custom(t *testing.T) {
	t.Parallel()
	loader := FromENVWithSeparator("PREFIX_", "__")
	if _, ok := loader.(*ENVLoader); !ok {
		t.Error("expected ENVLoader type")
	}
}

func TestFromENVWithSeparator_Empty(t *testing.T) {
	t.Parallel()
	loader := FromENVWithSeparator("", "")
	if loader == nil {
		t.Error("expected loader")
	}
}

func TestFromENVWithSeparator_NoSeparator(t *testing.T) {
	t.Parallel()
	loader := FromENVWithSeparator("APP_", "")
	if loader == nil {
		t.Error("expected loader")
	}
}

func TestENVLoader_CustomPrefix(t *testing.T) {
	t.Parallel()
	os.Setenv("MYAPP_TEST", "123")
	t.Cleanup(func() { os.Unsetenv("MYAPP_TEST") })

	loader := FromENVWithSeparator("MYAPP_", "_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Error("expected config")
	}
}

func TestENVLoader_EmptyValue(t *testing.T) {
	t.Parallel()
	os.Setenv("APP_EMPTY", "")
	t.Cleanup(func() { os.Unsetenv("APP_EMPTY") })

	loader := FromENV("APP_")
	_, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestENVLoader_NoKeyMatch(t *testing.T) {
	t.Parallel()
	os.Setenv("APP_", "")
	t.Cleanup(func() { os.Unsetenv("APP_") })

	loader := FromENV("APP_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Error("expected empty config")
	}
}

func TestFromMap_CreatesLoader(t *testing.T) {
	t.Parallel()
	loader := FromMap(map[string]any{})
	if _, ok := loader.(*MapLoader); !ok {
		t.Error("expected MapLoader type")
	}
}

func TestBuildNestedMap_Single(t *testing.T) {
	t.Parallel()
	result := buildNestedMap([]string{"key"}, "value")
	if result["key"] != "value" {
		t.Errorf("expected value, got %v", result["key"])
	}
}

func TestBuildNestedMap_Multiple(t *testing.T) {
	t.Parallel()
	result := buildNestedMap([]string{"a", "b", "c"}, "value")
	if result["a"] == nil || result["a"].(map[string]any)["b"] == nil {
		t.Error("expected nested map")
	}
}

func TestBuildNestedMap_Empty(t *testing.T) {
	t.Parallel()
	result := buildNestedMap(nil, "value")
	if result != nil {
		t.Error("expected nil for empty parts")
	}
}

func TestLoaderInterface(t *testing.T) {
	t.Parallel()
	var l Loader = FromMap(map[string]any{"key": "val"})
	if _, err := l.Load(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestYAMLLoader_Load(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.yaml")
	content := "port: 8080\nhost: localhost\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromYAML(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["port"] == nil {
		t.Error("expected port key")
	}
}

func TestYAMLLoader_FileNotFound(t *testing.T) {
	t.Parallel()
	loader := FromYAML("/nonexistent/path.yaml")
	_, err := loader.Load()
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestYAMLLoader_InvalidYAML(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "invalid.yaml")
	if err := os.WriteFile(path, []byte(": invalid: yaml:"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromYAML(path)
	_, err := loader.Load()
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestYAMLLoader_EmptyFile(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "empty.yaml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromYAML(path)
	_, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestYAMLLoader_Array(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "array.yaml")
	content := "ports:\n  - 8080\n  - 8081\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromYAML(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["ports"] == nil {
		t.Error("expected ports key")
	}
}

func TestYAMLLoader_Unicode(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "unicode.yaml")
	content := "key: значение\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromYAML(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["key"] != "значение" {
		t.Error("expected unicode preserved")
	}
}

func TestJSONLoader_Load(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	content := `{"port": 8080, "host": "localhost"}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromJSON(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["port"] == nil {
		t.Error("expected port key")
	}
}

func TestJSONLoader_FileNotFound(t *testing.T) {
	t.Parallel()
	loader := FromJSON("/nonexistent/path.json")
	_, err := loader.Load()
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestJSONLoader_InvalidJSON(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "invalid.json")
	if err := os.WriteFile(path, []byte("{invalid json}"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromJSON(path)
	_, err := loader.Load()
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestJSONLoader_Array(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "array.json")
	content := `{"ports": [8080, 8081]}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromJSON(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["ports"] == nil {
		t.Error("expected ports key")
	}
}

func TestJSONLoader_Unicode(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "unicode.json")
	content := `{"key": "значение"}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	loader := FromJSON(path)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["key"] != "значение" {
		t.Error("expected unicode preserved")
	}
}

func TestMapLoader_Load(t *testing.T) {
	t.Parallel()
	data := map[string]any{"port": 8080, "host": "localhost"}
	loader := FromMap(data)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["port"] == nil {
		t.Error("expected port key")
	}
}

func TestMapLoader_IndependentCopies(t *testing.T) {
	t.Parallel()
	data := map[string]any{"key": "value"}
	loader := FromMap(data)
	cfg1, _ := loader.Load()
	cfg2, _ := loader.Load()
	cfg1["key"] = "modified"
	if cfg2["key"] == "modified" {
		t.Error("expected independent copies")
	}
}

func TestMapLoader_NilMap(t *testing.T) {
	t.Parallel()
	loader := FromMap(nil)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg != nil {
		t.Errorf("expected nil map, got %v", cfg)
	}
}

func TestMapLoader_EmptyMap(t *testing.T) {
	t.Parallel()
	loader := FromMap(map[string]any{})
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(cfg) != 0 {
		t.Errorf("expected empty map, got %v", cfg)
	}
}

func TestMapLoader_StructWithNil(t *testing.T) {
	t.Parallel()
	data := map[string]any{
		"key": nil,
	}
	loader := FromMap(data)
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg["key"] != nil {
		t.Error("expected nil value preserved")
	}
}

func TestMapLoader_DeepCopyNested(t *testing.T) {
	t.Parallel()
	data := map[string]any{
		"outer": map[string]any{
			"inner": []any{1, 2, 3},
		},
	}
	loader := FromMap(data)
	cfg, _ := loader.Load()
	cfg["outer"].(map[string]any)["inner"] = nil
	dataCopy, _ := loader.Load()
	if dataCopy["outer"] == nil {
		t.Error("expected data to be deep copied")
	}
}

func TestENVLoader_Basic(t *testing.T) {
	t.Parallel()
	key := "APP_TEST_KEY"
	val := "localhost"
	os.Setenv(key, val)
	t.Cleanup(func() { os.Unsetenv(key) })

	loader := FromENV("APP_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestENVLoader_Nested(t *testing.T) {
	t.Parallel()
	os.Setenv("APP_SERVER_PORT", "8080")
	os.Setenv("APP_DATABASE_HOST", "db.local")
	t.Cleanup(func() {
		os.Unsetenv("APP_SERVER_PORT")
		os.Unsetenv("APP_DATABASE_HOST")
	})

	loader := FromENV("APP_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestENVLoader_WithSeparator(t *testing.T) {
	t.Parallel()
	os.Setenv("APP_TEST__VALUE", "123")
	t.Cleanup(func() { os.Unsetenv("APP_TEST__VALUE") })

	loader := FromENVWithSeparator("APP_", "__")
	_, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestENVLoader_NoPrefixMatch(t *testing.T) {
	t.Parallel()
	os.Setenv("OTHER_VAR", "value")
	t.Cleanup(func() { os.Unsetenv("OTHER_VAR") })

	loader := FromENV("APP_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}

func TestENVLoader_DefaultPrefix(t *testing.T) {
	t.Parallel()
	os.Setenv("APP_A", "1")
	os.Setenv("APP_B", "2")
	os.Setenv("OTHER_C", "3")
	t.Cleanup(func() {
		os.Unsetenv("APP_A")
		os.Unsetenv("APP_B")
		os.Unsetenv("OTHER_C")
	})

	loader := FromENV("APP_")
	cfg, err := loader.Load()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config")
	}
}
