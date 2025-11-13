package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the root configuration structure
type Config struct {
	Packages []Package `yaml:"packages"`
}

// Package represents a single package to check
type Package struct {
	Name             string  `yaml:"name"`
	Product          string  `yaml:"product"`
	Source           Source  `yaml:"source"`
	VersionTransform *string `yaml:"version_transform,omitempty"`
}

// Source represents where and how to extract the version
type Source struct {
	Type    string `yaml:"type"`              // "regex", "yaml", "json", "direct"
	Path    string `yaml:"path,omitempty"`    // file path for regex/yaml/json
	Pattern string `yaml:"pattern,omitempty"` // regex pattern
	Key     string `yaml:"key,omitempty"`     // key path for yaml/json (e.g., "image.tag")
	Version string `yaml:"version,omitempty"` // direct version string
}

// Parse reads and parses the YAML configuration file
func Parse(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config YAML: %w", err)
	}

	if err := validate(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// validate checks if the configuration is valid
func validate(config *Config) error {
	if len(config.Packages) == 0 {
		return fmt.Errorf("no packages defined")
	}

	for i, pkg := range config.Packages {
		if pkg.Name == "" {
			return fmt.Errorf("package[%d]: name is required", i)
		}
		if pkg.Product == "" {
			return fmt.Errorf("package[%d]: product is required", i)
		}

		if err := validateSource(&pkg.Source, i); err != nil {
			return err
		}

		if pkg.VersionTransform != nil {
			transform := *pkg.VersionTransform
			if transform != "major.minor" && transform != "major" {
				return fmt.Errorf("package[%d]: invalid version_transform, must be 'major.minor' or 'major'", i)
			}
		}
	}

	return nil
}

// validateSource checks if the source configuration is valid
func validateSource(source *Source, pkgIndex int) error {
	validTypes := []string{"regex", "yaml", "json", "direct"}
	validType := false
	for _, vt := range validTypes {
		if source.Type == vt {
			validType = true
			break
		}
	}
	if !validType {
		return fmt.Errorf("package[%d]: invalid source type '%s', must be one of: %v", pkgIndex, source.Type, validTypes)
	}

	switch source.Type {
	case "regex":
		if source.Path == "" {
			return fmt.Errorf("package[%d]: source.path is required for type 'regex'", pkgIndex)
		}
		if source.Pattern == "" {
			return fmt.Errorf("package[%d]: source.pattern is required for type 'regex'", pkgIndex)
		}
	case "yaml", "json":
		if source.Path == "" {
			return fmt.Errorf("package[%d]: source.path is required for type '%s'", pkgIndex, source.Type)
		}
		if source.Key == "" {
			return fmt.Errorf("package[%d]: source.key is required for type '%s'", pkgIndex, source.Type)
		}
	case "direct":
		if source.Version == "" {
			return fmt.Errorf("package[%d]: source.version is required for type 'direct'", pkgIndex)
		}
	}

	return nil
}
