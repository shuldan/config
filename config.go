package config

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

type Config struct {
	mu     sync.RWMutex
	values map[string]any
}

func Load(loaders ...Loader) (*Config, error) {
	if len(loaders) == 0 {
		return nil, errors.New("no loaders provided")
	}

	merged := make(map[string]any)
	for _, loader := range loaders {
		data, err := loader.Load()
		if err != nil {
			return nil, fmt.Errorf("loader failed: %w", err)
		}
		merged = deepMerge(merged, data)
	}

	return &Config{values: normalizeKeys(merged)}, nil
}

func (c *Config) Interpolate(loader Loader) (*Config, error) {
	envData, err := loader.Load()
	if err != nil {
		return nil, fmt.Errorf("interpolation loader failed: %w", err)
	}

	flatEnv := flattenMap(envData, "")

	c.mu.RLock()
	valuesCopy := deepCopyMap(c.values)
	c.mu.RUnlock()

	resolved, err := interpolateRecursive(valuesCopy, flatEnv)
	if err != nil {
		return nil, err
	}

	return &Config{values: resolved}, nil
}

func (c *Config) Sub(key string) *Config {
	if c == nil {
		return nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	val, exists := c.get(key)
	if !exists {
		return nil
	}

	m, ok := val.(map[string]any)
	if !ok {
		return nil
	}

	return &Config{values: deepCopyMap(m)}
}

func (c *Config) get(key string) (any, bool) {
	key = strings.ToLower(key)
	var current any = c.values

	for {
		part, rest, hasMore := strings.Cut(key, ".")
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = m[part]
		if !ok {
			return nil, false
		}
		if !hasMore {
			return current, true
		}
		key = rest
	}
}
