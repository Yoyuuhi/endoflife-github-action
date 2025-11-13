package version

import (
	"fmt"
	"strings"

	"github.com/Yoyuuhi/endoflife-github-action/internal/api"
)

// Transform applies version transformation rules
// - "major.minor": "1.17.5" -> "1.17"
// - "major": "1.17.5" -> "1"
// - nil/empty: returns original version
func Transform(version string, transform *string) string {
	if transform == nil || *transform == "" {
		return version
	}

	// Remove leading 'v' if present
	version = strings.TrimPrefix(version, "v")

	parts := strings.Split(version, ".")
	if len(parts) == 0 {
		return version
	}

	switch *transform {
	case "major.minor":
		if len(parts) >= 2 {
			return fmt.Sprintf("%s.%s", parts[0], parts[1])
		}
		return parts[0]
	case "major":
		return parts[0]
	default:
		return version
	}
}

// MatchVersionToCycle attempts to match a version to a cycle
// It tries matching in order: full version -> major.minor -> major
// This handles cases where the API uses different granularity than the version string
func MatchVersionToCycle(cycles []api.CycleInfo, version string) *api.CycleInfo {
	if len(cycles) == 0 {
		return nil
	}

	// Remove leading 'v' if present
	version = strings.TrimPrefix(version, "v")

	// Parse semantic version
	major, minor, patch := parseSemanticVersion(version)

	// Try matching in order of specificity: patch -> minor -> major
	candidates := []string{}

	if patch != "" {
		candidates = append(candidates, fmt.Sprintf("%s.%s.%s", major, minor, patch))
	}
	if minor != "" {
		candidates = append(candidates, fmt.Sprintf("%s.%s", major, minor))
	}
	if major != "" {
		candidates = append(candidates, major)
	}

	// Try each candidate
	for _, candidate := range candidates {
		for i := range cycles {
			if cycles[i].Cycle == candidate {
				return &cycles[i]
			}
		}
	}

	return nil
}

// parseSemanticVersion splits a version string into major, minor, patch
func parseSemanticVersion(version string) (major, minor, patch string) {
	parts := strings.Split(version, ".")

	if len(parts) >= 1 {
		major = parts[0]
	}
	if len(parts) >= 2 {
		minor = parts[1]
	}
	if len(parts) >= 3 {
		patch = parts[2]
	}

	return major, minor, patch
}

// GetVersionParts returns the major, minor, and patch components of a version
func GetVersionParts(version string) (major, minor, patch string) {
	version = strings.TrimPrefix(version, "v")
	return parseSemanticVersion(version)
}
