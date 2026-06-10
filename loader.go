package kployconfig

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Load parses raw YAML bytes into a Config and validates it.
//
// Unknown fields are rejected (KnownFields(true)) so typos surface
// loudly rather than silently parsing to zero values.
//
// Returns:
//   - (cfg, nil) on success
//   - (nil, ValidationErrors) when the YAML parses but fails validation
//   - (nil, wrapped error)    when YAML parsing itself fails
func Load(data []byte) (*Config, error) {
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parsing kploy.yaml: %w", err)
	}
	if err := Validate(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
