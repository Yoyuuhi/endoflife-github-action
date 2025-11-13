package extractor

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Yoyuuhi/endoflife-github-action/internal/config"
	"gopkg.in/yaml.v3"
)

// Extractor extracts version strings from various sources
type Extractor interface {
	Extract(source config.Source) (string, error)
}

// Factory creates an appropriate extractor based on source type
func Factory(sourceType string) (Extractor, error) {
	switch sourceType {
	case "regex":
		return &RegexExtractor{}, nil
	case "yaml":
		return &YamlExtractor{}, nil
	case "json":
		return &JsonExtractor{}, nil
	case "direct":
		return &DirectExtractor{}, nil
	default:
		return nil, fmt.Errorf("unknown source type: %s", sourceType)
	}
}

// RegexExtractor extracts version using regular expression
type RegexExtractor struct{}

func (e *RegexExtractor) Extract(source config.Source) (string, error) {
	content, err := os.ReadFile(source.Path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", source.Path, err)
	}

	re, err := regexp.Compile(source.Pattern)
	if err != nil {
		return "", fmt.Errorf("invalid regex pattern %s: %w", source.Pattern, err)
	}

	matches := re.FindStringSubmatch(string(content))
	if len(matches) == 0 {
		return "", fmt.Errorf("pattern %s not found in file %s", source.Pattern, source.Path)
	}

	// If there's a capture group, use it; otherwise use the whole match
	if len(matches) > 1 {
		return matches[1], nil
	}
	return matches[0], nil
}

// YamlExtractor extracts version from YAML file using key path
type YamlExtractor struct{}

func (e *YamlExtractor) Extract(source config.Source) (string, error) {
	content, err := os.ReadFile(source.Path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", source.Path, err)
	}

	var data map[string]interface{}
	if err := yaml.Unmarshal(content, &data); err != nil {
		return "", fmt.Errorf("failed to parse YAML file %s: %w", source.Path, err)
	}

	value, err := extractByKeyPath(data, source.Key)
	if err != nil {
		return "", fmt.Errorf("failed to extract key %s from %s: %w", source.Key, source.Path, err)
	}

	return fmt.Sprintf("%v", value), nil
}

// JsonExtractor extracts version from JSON file using key path
type JsonExtractor struct{}

func (e *JsonExtractor) Extract(source config.Source) (string, error) {
	content, err := os.ReadFile(source.Path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", source.Path, err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(content, &data); err != nil {
		return "", fmt.Errorf("failed to parse JSON file %s: %w", source.Path, err)
	}

	value, err := extractByKeyPath(data, source.Key)
	if err != nil {
		return "", fmt.Errorf("failed to extract key %s from %s: %w", source.Key, source.Path, err)
	}

	return fmt.Sprintf("%v", value), nil
}

// DirectExtractor returns the version directly from config
type DirectExtractor struct{}

func (e *DirectExtractor) Extract(source config.Source) (string, error) {
	if source.Version == "" {
		return "", fmt.Errorf("version is empty")
	}
	return source.Version, nil
}

// extractByKeyPath extracts a value from nested map using dot-notation key path
// e.g., "image.tag" extracts data["image"]["tag"]
func extractByKeyPath(data map[string]interface{}, keyPath string) (interface{}, error) {
	keys := strings.Split(keyPath, ".")
	var current interface{} = data

	for i, key := range keys {
		currentMap, ok := current.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("cannot traverse key path at '%s': not a map", strings.Join(keys[:i], "."))
		}

		value, exists := currentMap[key]
		if !exists {
			return nil, fmt.Errorf("key '%s' not found in path '%s'", key, strings.Join(keys[:i+1], "."))
		}

		current = value
	}

	return current, nil
}
