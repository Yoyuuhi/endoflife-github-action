package report

import (
	"strings"
	"testing"
	"time"
)

func TestGenerate(t *testing.T) {
	report := &Report{
		Timestamp: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		LatestSupported: map[string]string{
			"go":     "1.21",
			"debian": "12",
		},
		Results: []PackageResult{
			{
				Name:          "Go (go.mod)",
				Product:       "go",
				CurrentVer:    "1.20.5",
				EOLDate:       "2024-08-01",
				LatestInCycle: "1.20.12",
				IsEOL:         false,
				IsUnknown:     false,
			},
			{
				Name:          "Debian",
				Product:       "debian",
				CurrentVer:    "11",
				EOLDate:       "2023-01-01",
				LatestInCycle: "11.9",
				IsEOL:         true,
				IsUnknown:     false,
			},
		},
	}

	result := Generate(report)

	// Check for required sections
	requiredStrings := []string{
		"# End-of-Life チェックレポート",
		"生成日時: 2024-01-15 10:30:00 UTC",
		"現在サポート中の最新バージョン",
		"## Go (go.mod)",
		"## Debian",
		"参考リンク",
		"✅ サポート中",
		"🚨 EOL",
	}

	for _, required := range requiredStrings {
		if !strings.Contains(result, required) {
			t.Errorf("Generate() missing required string: %s", required)
		}
	}
}

func TestGenerateWithUnknown(t *testing.T) {
	report := &Report{
		Timestamp:       time.Now(),
		LatestSupported: map[string]string{},
		Results: []PackageResult{
			{
				Name:      "Unknown Package",
				Product:   "test",
				IsUnknown: true,
			},
		},
	}

	result := Generate(report)

	if !strings.Contains(result, "❓ 不明") {
		t.Error("Generate() should include unknown status emoji")
	}
}

func TestHasEOL(t *testing.T) {
	tests := []struct {
		name    string
		results []PackageResult
		want    bool
	}{
		{
			name: "has EOL",
			results: []PackageResult{
				{IsEOL: false},
				{IsEOL: true},
			},
			want: true,
		},
		{
			name: "no EOL",
			results: []PackageResult{
				{IsEOL: false},
				{IsEOL: false},
			},
			want: false,
		},
		{
			name:    "empty results",
			results: []PackageResult{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasEOL(tt.results)
			if got != tt.want {
				t.Errorf("HasEOL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEOLPackages(t *testing.T) {
	results := []PackageResult{
		{Name: "Package A", IsEOL: true},
		{Name: "Package B", IsEOL: false},
		{Name: "Package C", IsEOL: true},
	}

	eolPackages := GetEOLPackages(results)

	if len(eolPackages) != 2 {
		t.Errorf("GetEOLPackages() returned %d packages, want 2", len(eolPackages))
	}

	expectedPackages := map[string]bool{"Package A": true, "Package C": true}
	for _, pkg := range eolPackages {
		if !expectedPackages[pkg] {
			t.Errorf("GetEOLPackages() returned unexpected package: %s", pkg)
		}
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1.20.5", "1.20.5"},
		{"", "unknown"},
		{"false", "false"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := formatValue(tt.input)
			if got != tt.want {
				t.Errorf("formatValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetStatusEmoji(t *testing.T) {
	tests := []struct {
		name   string
		result PackageResult
		want   string
	}{
		{
			name:   "unknown",
			result: PackageResult{IsUnknown: true},
			want:   "❓ 不明",
		},
		{
			name:   "EOL",
			result: PackageResult{IsEOL: true},
			want:   "🚨 EOL",
		},
		{
			name:   "supported",
			result: PackageResult{IsEOL: false, IsUnknown: false},
			want:   "✅ サポート中",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getStatusEmoji(tt.result)
			if got != tt.want {
				t.Errorf("getStatusEmoji() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetUniqueProducts(t *testing.T) {
	results := []PackageResult{
		{Product: "go"},
		{Product: "debian"},
		{Product: "go"},
		{Product: "python"},
	}

	products := getUniqueProducts(results)

	if len(products) != 3 {
		t.Errorf("getUniqueProducts() returned %d products, want 3", len(products))
	}

	seen := make(map[string]bool)
	for _, product := range products {
		if seen[product] {
			t.Errorf("getUniqueProducts() returned duplicate product: %s", product)
		}
		seen[product] = true
	}
}

func TestGenerateSummary(t *testing.T) {
	tests := []struct {
		name    string
		results []PackageResult
		want    string
	}{
		{
			name: "has EOL",
			results: []PackageResult{
				{IsEOL: true},
				{IsEOL: false},
			},
			want: "⚠️ 1 package(s) are end-of-life",
		},
		{
			name: "multiple EOL",
			results: []PackageResult{
				{IsEOL: true},
				{IsEOL: true},
			},
			want: "⚠️ 2 package(s) are end-of-life",
		},
		{
			name: "has unknown",
			results: []PackageResult{
				{IsUnknown: true},
				{IsEOL: false},
			},
			want: "❓ 1 package(s) have unknown status",
		},
		{
			name: "all supported",
			results: []PackageResult{
				{IsEOL: false},
				{IsEOL: false},
			},
			want: "✅ All packages are supported",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateSummary(tt.results)
			if got != tt.want {
				t.Errorf("GenerateSummary() = %v, want %v", got, tt.want)
			}
		})
	}
}
