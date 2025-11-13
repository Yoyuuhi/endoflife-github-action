package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetAllCycles(t *testing.T) {
	cycles := []CycleInfo{
		{Cycle: "1.21", EOL: "2024-08-01", Latest: "1.21.5"},
		{Cycle: "1.20", EOL: "2024-02-01", Latest: "1.20.12"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/go.json" {
			t.Errorf("Expected path /api/go.json, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cycles)
	}))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL + "/api"

	result, err := client.GetAllCycles("go")
	if err != nil {
		t.Fatalf("GetAllCycles() error = %v", err)
	}

	if len(result) != 2 {
		t.Errorf("GetAllCycles() returned %d cycles, want 2", len(result))
	}

	if result[0].Cycle != "1.21" {
		t.Errorf("GetAllCycles() first cycle = %s, want 1.21", result[0].Cycle)
	}
}

func TestGetCycleInfo(t *testing.T) {
	cycle := CycleInfo{
		Cycle:  "1.21",
		EOL:    "2024-08-01",
		Latest: "1.21.5",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/go/1.21.json" {
			t.Errorf("Expected path /api/go/1.21.json, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cycle)
	}))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL + "/api"

	result, err := client.GetCycleInfo("go", "1.21")
	if err != nil {
		t.Fatalf("GetCycleInfo() error = %v", err)
	}

	if result.Cycle != "1.21" {
		t.Errorf("GetCycleInfo() cycle = %s, want 1.21", result.Cycle)
	}

	if result.Latest != "1.21.5" {
		t.Errorf("GetCycleInfo() latest = %s, want 1.21.5", result.Latest)
	}
}

func TestGetLatestSupported(t *testing.T) {
	tests := []struct {
		name   string
		cycles []CycleInfo
		want   string
	}{
		{
			name: "first is supported",
			cycles: []CycleInfo{
				{Cycle: "1.22", EOL: false},
				{Cycle: "1.21", EOL: "2020-01-01"},
			},
			want: "1.22",
		},
		{
			name: "second is supported",
			cycles: []CycleInfo{
				{Cycle: "1.21", EOL: "2020-01-01"},
				{Cycle: "1.20", EOL: false},
			},
			want: "1.20",
		},
		{
			name: "all EOL, return first",
			cycles: []CycleInfo{
				{Cycle: "1.21", EOL: "2020-01-01"},
				{Cycle: "1.20", EOL: "2019-01-01"},
			},
			want: "1.21",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(tt.cycles)
			}))
			defer server.Close()

			client := NewClient()
			client.baseURL = server.URL + "/api"

			result, err := client.GetLatestSupported("test")
			if err != nil {
				t.Fatalf("GetLatestSupported() error = %v", err)
			}

			if result != tt.want {
				t.Errorf("GetLatestSupported() = %s, want %s", result, tt.want)
			}
		})
	}
}

func TestIsEOL(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name  string
		cycle *CycleInfo
		want  bool
	}{
		{
			name:  "EOL is false",
			cycle: &CycleInfo{EOL: false},
			want:  false,
		},
		{
			name:  "EOL is true",
			cycle: &CycleInfo{EOL: true},
			want:  true,
		},
		{
			name:  "EOL date in past",
			cycle: &CycleInfo{EOL: "2020-01-01"},
			want:  true,
		},
		{
			name:  "EOL date in future",
			cycle: &CycleInfo{EOL: time.Now().Add(365 * 24 * time.Hour).Format("2006-01-02")},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := client.IsEOL(tt.cycle)
			if err != nil {
				t.Fatalf("IsEOL() error = %v", err)
			}

			if result != tt.want {
				t.Errorf("IsEOL() = %v, want %v", result, tt.want)
			}
		})
	}
}

func TestGetEOLDate(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name  string
		cycle *CycleInfo
		want  string
	}{
		{
			name:  "EOL is false",
			cycle: &CycleInfo{EOL: false},
			want:  "false",
		},
		{
			name:  "EOL is true",
			cycle: &CycleInfo{EOL: true},
			want:  "true",
		},
		{
			name:  "EOL is date string",
			cycle: &CycleInfo{EOL: "2024-08-01"},
			want:  "2024-08-01",
		},
		{
			name:  "EOL is nil",
			cycle: &CycleInfo{EOL: nil},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.GetEOLDate(tt.cycle)
			if result != tt.want {
				t.Errorf("GetEOLDate() = %s, want %s", result, tt.want)
			}
		})
	}
}

func TestAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Product not found"))
	}))
	defer server.Close()

	client := NewClient()
	client.baseURL = server.URL + "/api"

	_, err := client.GetAllCycles("nonexistent")
	if err == nil {
		t.Error("GetAllCycles() expected error for 404 response")
	}
}
