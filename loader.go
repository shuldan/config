package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

type Loader interface {
	Load() (map[string]any, error)
}

type YAMLLoader struct {
	path string
}

func FromYAML(path string) Loader {
	return &YAMLLoader{path: path}
}

func (l *YAMLLoader) Load() (map[string]any, error) {
	data, err := os.ReadFile(l.path)
	if err != nil {
		return nil, fmt.Errorf("reading YAML file %q: %w", l.path, err)
	}
	var result map[string]any
	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing YAML file %q: %w", l.path, err)
	}
	return result, nil
}

type JSONLoader struct {
	path string
}

func FromJSON(path string) Loader {
	return &JSONLoader{path: path}
}

func (l *JSONLoader) Load() (map[string]any, error) {
	data, err := os.ReadFile(l.path)
	if err != nil {
		return nil, fmt.Errorf("reading JSON file %q: %w", l.path, err)
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing JSON file %q: %w", l.path, err)
	}
	return result, nil
}

type ENVLoader struct {
	prefix    string
	separator string
}

func FromENV(prefix string) Loader {
	return FromENVWithSeparator(prefix, "_")
}

func FromENVWithSeparator(prefix, separator string) Loader {
	if prefix == "" {
		prefix = "APP_"
	}
	if !strings.HasSuffix(prefix, "_") {
		prefix += "_"
	}
	if separator == "" {
		separator = "_"
	}
	return &ENVLoader{prefix: prefix, separator: separator}
}

func (l *ENVLoader) Load() (map[string]any, error) {
	result := make(map[string]any)

	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := parts[0], parts[1]

		after, ok := strings.CutPrefix(key, l.prefix)
		if !ok {
			continue
		}
		if after == "" {
			continue
		}

		keyParts := strings.Split(after, l.separator)
		nested := buildNestedMap(keyParts, value)
		result = deepMerge(result, nested)
	}

	return result, nil
}

func buildNestedMap(parts []string, value string) map[string]any {
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return map[string]any{parts[0]: value}
	}
	return map[string]any{parts[0]: buildNestedMap(parts[1:], value)}
}

type MapLoader struct {
	data map[string]any
}

func FromMap(data map[string]any) Loader {
	return &MapLoader{data: deepCopyMap(data)}
}

func (l *MapLoader) Load() (map[string]any, error) {
	return deepCopyMap(l.data), nil
}
