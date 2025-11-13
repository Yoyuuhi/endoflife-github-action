package extractor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Yoyuuhi/endoflife-github-action/internal/config"
)

func TestRegexExtractor(t *testing.T) {
	tests := []struct {
		name    string
		content string
		pattern string
		want    string
		wantErr bool
	}{
		{
			name:    "extract with capture group",
			content: "go 1.20.5\n",
			pattern: `^go ([0-9.]+)`,
			want:    "1.20.5",
			wantErr: false,
		},
		{
			name:    "extract without capture group",
			content: "version: v1.2.3\n",
			pattern: `v[0-9.]+`,
			want:    "v1.2.3",
			wantErr: false,
		},
		{
			name:    "extract from Dockerfile",
			content: "FROM golang:1.21.3-alpine\n",
			pattern: `FROM golang:([0-9.]+)`,
			want:    "1.21.3",
			wantErr: false,
		},
		{
			name:    "pattern not found",
			content: "go 1.20\n",
			pattern: `python [0-9.]+`,
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			filePath := filepath.Join(tmpDir, "test.txt")
			if err := os.WriteFile(filePath, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			extractor := &RegexExtractor{}
			source := config.Source{
				Type:    "regex",
				Path:    filePath,
				Pattern: tt.pattern,
			}

			got, err := extractor.Extract(source)
			if (err != nil) != tt.wantErr {
				t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Extract() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestYamlExtractor(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		key     string
		want    string
		wantErr bool
	}{
		{
			name:    "simple key",
			yaml:    `version: "1.2.3"`,
			key:     "version",
			want:    "1.2.3",
			wantErr: false,
		},
		{
			name: "nested key",
			yaml: `image:
  tag: "v2.5.1"`,
			key:     "image.tag",
			want:    "v2.5.1",
			wantErr: false,
		},
		{
			name: "deep nested key",
			yaml: `app:
  config:
    version: "3.0.0"`,
			key:     "app.config.version",
			want:    "3.0.0",
			wantErr: false,
		},
		{
			name:    "key not found",
			yaml:    `version: "1.2.3"`,
			key:     "nonexistent",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			filePath := filepath.Join(tmpDir, "test.yaml")
			if err := os.WriteFile(filePath, []byte(tt.yaml), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			extractor := &YamlExtractor{}
			source := config.Source{
				Type: "yaml",
				Path: filePath,
				Key:  tt.key,
			}

			got, err := extractor.Extract(source)
			if (err != nil) != tt.wantErr {
				t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Extract() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJsonExtractor(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		key     string
		want    string
		wantErr bool
	}{
		{
			name:    "simple key",
			json:    `{"version": "1.2.3"}`,
			key:     "version",
			want:    "1.2.3",
			wantErr: false,
		},
		{
			name:    "nested key",
			json:    `{"image": {"tag": "v2.5.1"}}`,
			key:     "image.tag",
			want:    "v2.5.1",
			wantErr: false,
		},
		{
			name:    "key not found",
			json:    `{"version": "1.2.3"}`,
			key:     "nonexistent",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			filePath := filepath.Join(tmpDir, "test.json")
			if err := os.WriteFile(filePath, []byte(tt.json), 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			extractor := &JsonExtractor{}
			source := config.Source{
				Type: "json",
				Path: filePath,
				Key:  tt.key,
			}

			got, err := extractor.Extract(source)
			if (err != nil) != tt.wantErr {
				t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Extract() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDirectExtractor(t *testing.T) {
	extractor := &DirectExtractor{}

	source := config.Source{
		Type:    "direct",
		Version: "1.2.3",
	}

	got, err := extractor.Extract(source)
	if err != nil {
		t.Errorf("Extract() unexpected error = %v", err)
	}
	if got != "1.2.3" {
		t.Errorf("Extract() = %v, want 1.2.3", got)
	}
}

func TestFactory(t *testing.T) {
	tests := []struct {
		sourceType string
		wantType   string
		wantErr    bool
	}{
		{"regex", "*extractor.RegexExtractor", false},
		{"yaml", "*extractor.YamlExtractor", false},
		{"json", "*extractor.JsonExtractor", false},
		{"direct", "*extractor.DirectExtractor", false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.sourceType, func(t *testing.T) {
			got, err := Factory(tt.sourceType)
			if (err != nil) != tt.wantErr {
				t.Errorf("Factory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got == nil {
				t.Error("Factory() returned nil extractor")
			}
		})
	}
}
