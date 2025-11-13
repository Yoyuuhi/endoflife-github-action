package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		yaml      string
		wantErr   bool
		errSubstr string
	}{
		{
			name: "valid config with regex source",
			yaml: `packages:
  - name: "Go"
    product: "go"
    source:
      type: "regex"
      path: "go.mod"
      pattern: '^go ([0-9.]+)'`,
			wantErr: false,
		},
		{
			name: "valid config with yaml source",
			yaml: `packages:
  - name: "App"
    product: "app"
    source:
      type: "yaml"
      path: "values.yaml"
      key: "image.tag"`,
			wantErr: false,
		},
		{
			name: "valid config with version transform",
			yaml: `packages:
  - name: "Go"
    product: "go"
    source:
      type: "direct"
      version: "1.20.5"
    version_transform: "major.minor"`,
			wantErr: false,
		},
		{
			name:      "empty packages",
			yaml:      `packages: []`,
			wantErr:   true,
			errSubstr: "no packages defined",
		},
		{
			name: "missing product",
			yaml: `packages:
  - name: "Go"
    source:
      type: "regex"
      path: "go.mod"
      pattern: '^go'`,
			wantErr:   true,
			errSubstr: "product is required",
		},
		{
			name: "invalid source type",
			yaml: `packages:
  - name: "Go"
    product: "go"
    source:
      type: "invalid"
      path: "go.mod"`,
			wantErr:   true,
			errSubstr: "invalid source type",
		},
		{
			name: "regex without pattern",
			yaml: `packages:
  - name: "Go"
    product: "go"
    source:
      type: "regex"
      path: "go.mod"`,
			wantErr:   true,
			errSubstr: "source.pattern is required",
		},
		{
			name: "yaml without key",
			yaml: `packages:
  - name: "App"
    product: "app"
    source:
      type: "yaml"
      path: "values.yaml"`,
			wantErr:   true,
			errSubstr: "source.key is required",
		},
		{
			name: "direct without version",
			yaml: `packages:
  - name: "App"
    product: "app"
    source:
      type: "direct"`,
			wantErr:   true,
			errSubstr: "source.version is required",
		},
		{
			name: "invalid version transform",
			yaml: `packages:
  - name: "Go"
    product: "go"
    source:
      type: "direct"
      version: "1.20"
    version_transform: "invalid"`,
			wantErr:   true,
			errSubstr: "invalid version_transform",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "config.yaml")
			if err := os.WriteFile(configPath, []byte(tt.yaml), 0644); err != nil {
				t.Fatalf("Failed to create temp config: %v", err)
			}

			// Parse
			config, err := Parse(configPath)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Parse() expected error but got none")
				} else if tt.errSubstr != "" && !containsString(err.Error(), tt.errSubstr) {
					t.Errorf("Parse() error = %v, want error containing %q", err, tt.errSubstr)
				}
			} else {
				if err != nil {
					t.Errorf("Parse() unexpected error = %v", err)
				}
				if config == nil {
					t.Error("Parse() returned nil config")
				}
			}
		})
	}
}

func TestParseFileNotFound(t *testing.T) {
	_, err := Parse("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("Parse() expected error for nonexistent file")
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
