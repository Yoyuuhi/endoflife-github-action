package version

import (
	"testing"

	"github.com/Yoyuuhi/endoflife-github-action/internal/api"
)

func TestTransform(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		transform *string
		want      string
	}{
		{
			name:      "no transform",
			version:   "1.20.5",
			transform: nil,
			want:      "1.20.5",
		},
		{
			name:      "major.minor transform",
			version:   "1.20.5",
			transform: stringPtr("major.minor"),
			want:      "1.20",
		},
		{
			name:      "major transform",
			version:   "1.20.5",
			transform: stringPtr("major"),
			want:      "1",
		},
		{
			name:      "major.minor with v prefix",
			version:   "v1.20.5",
			transform: stringPtr("major.minor"),
			want:      "1.20",
		},
		{
			name:      "major with v prefix",
			version:   "v1.20.5",
			transform: stringPtr("major"),
			want:      "1",
		},
		{
			name:      "major.minor with only two parts",
			version:   "1.20",
			transform: stringPtr("major.minor"),
			want:      "1.20",
		},
		{
			name:      "major.minor with only one part",
			version:   "1",
			transform: stringPtr("major.minor"),
			want:      "1",
		},
		{
			name:      "unknown transform type",
			version:   "1.20.5",
			transform: stringPtr("unknown"),
			want:      "1.20.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Transform(tt.version, tt.transform)
			if got != tt.want {
				t.Errorf("Transform() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatchVersionToCycle(t *testing.T) {
	cycles := []api.CycleInfo{
		{Cycle: "1.21"},
		{Cycle: "1.20"},
		{Cycle: "1.19.5"},
		{Cycle: "2"},
	}

	tests := []struct {
		name    string
		version string
		want    string // expected cycle, empty if no match
	}{
		{
			name:    "exact match major.minor",
			version: "1.20",
			want:    "1.20",
		},
		{
			name:    "match major.minor from full version",
			version: "1.20.5",
			want:    "1.20",
		},
		{
			name:    "exact match with patch",
			version: "1.19.5",
			want:    "1.19.5",
		},
		{
			name:    "match major only",
			version: "2.5.3",
			want:    "2",
		},
		{
			name:    "with v prefix",
			version: "v1.21.0",
			want:    "1.21",
		},
		{
			name:    "no match",
			version: "3.0.0",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MatchVersionToCycle(cycles, tt.version)

			if tt.want == "" {
				if result != nil {
					t.Errorf("MatchVersionToCycle() = %v, want nil", result.Cycle)
				}
			} else {
				if result == nil {
					t.Errorf("MatchVersionToCycle() = nil, want %v", tt.want)
				} else if result.Cycle != tt.want {
					t.Errorf("MatchVersionToCycle() = %v, want %v", result.Cycle, tt.want)
				}
			}
		})
	}
}

func TestMatchVersionToCycleEmpty(t *testing.T) {
	result := MatchVersionToCycle([]api.CycleInfo{}, "1.20")
	if result != nil {
		t.Errorf("MatchVersionToCycle() with empty cycles should return nil")
	}
}

func TestGetVersionParts(t *testing.T) {
	tests := []struct {
		version   string
		wantMajor string
		wantMinor string
		wantPatch string
	}{
		{
			version:   "1.20.5",
			wantMajor: "1",
			wantMinor: "20",
			wantPatch: "5",
		},
		{
			version:   "v1.20.5",
			wantMajor: "1",
			wantMinor: "20",
			wantPatch: "5",
		},
		{
			version:   "1.20",
			wantMajor: "1",
			wantMinor: "20",
			wantPatch: "",
		},
		{
			version:   "1",
			wantMajor: "1",
			wantMinor: "",
			wantPatch: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			major, minor, patch := GetVersionParts(tt.version)
			if major != tt.wantMajor {
				t.Errorf("major = %v, want %v", major, tt.wantMajor)
			}
			if minor != tt.wantMinor {
				t.Errorf("minor = %v, want %v", minor, tt.wantMinor)
			}
			if patch != tt.wantPatch {
				t.Errorf("patch = %v, want %v", patch, tt.wantPatch)
			}
		})
	}
}

func stringPtr(s string) *string {
	return &s
}
