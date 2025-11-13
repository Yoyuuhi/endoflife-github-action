package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL        = "https://endoflife.date/api"
	defaultTimeout = 10 * time.Second
	userAgent      = "endoflife-github-action/v1.0"
)

// Client handles communication with endoflife.date API
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// CycleInfo represents information about a product cycle from endoflife.date
type CycleInfo struct {
	Cycle             string      `json:"cycle"`
	ReleaseDate       string      `json:"releaseDate,omitempty"`
	EOL               interface{} `json:"eol"` // can be bool or string (date)
	Latest            string      `json:"latest,omitempty"`
	Link              string      `json:"link,omitempty"`
	LTS               interface{} `json:"lts,omitempty"`
	Support           interface{} `json:"support,omitempty"`
	Discontinued      interface{} `json:"discontinued,omitempty"`
	LatestReleaseDate string      `json:"latestReleaseDate,omitempty"`
}

// NewClient creates a new API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		baseURL: baseURL,
	}
}

// GetAllCycles fetches all release cycles for a product
func (c *Client) GetAllCycles(product string) ([]CycleInfo, error) {
	url := fmt.Sprintf("%s/%s.json", c.baseURL, product)

	var cycles []CycleInfo
	if err := c.doRequest(url, &cycles); err != nil {
		return nil, fmt.Errorf("failed to get cycles for %s: %w", product, err)
	}

	return cycles, nil
}

// GetCycleInfo fetches information for a specific product version
func (c *Client) GetCycleInfo(product, version string) (*CycleInfo, error) {
	url := fmt.Sprintf("%s/%s/%s.json", c.baseURL, product, version)

	var cycle CycleInfo
	if err := c.doRequest(url, &cycle); err != nil {
		return nil, fmt.Errorf("failed to get cycle info for %s %s: %w", product, version, err)
	}

	return &cycle, nil
}

// GetLatestSupported returns the latest supported version for a product
func (c *Client) GetLatestSupported(product string) (string, error) {
	cycles, err := c.GetAllCycles(product)
	if err != nil {
		return "", err
	}

	if len(cycles) == 0 {
		return "", fmt.Errorf("no cycles found for %s", product)
	}

	now := time.Now()

	// Find the first cycle that is not EOL
	for _, cycle := range cycles {
		if !c.isEOL(cycle.EOL, now) {
			return cycle.Cycle, nil
		}
	}

	// If all are EOL, return the first one (most recent)
	return cycles[0].Cycle, nil
}

// IsEOL checks if a cycle is end-of-life
func (c *Client) IsEOL(cycle *CycleInfo) (bool, error) {
	return c.isEOL(cycle.EOL, time.Now()), nil
}

// GetEOLDate returns the EOL date as a string, or empty if not set
func (c *Client) GetEOLDate(cycle *CycleInfo) string {
	if cycle.EOL == nil {
		return ""
	}

	switch v := cycle.EOL.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	case string:
		return v
	default:
		return ""
	}
}

// isEOL checks if the EOL field indicates the product is end-of-life
func (c *Client) isEOL(eol interface{}, now time.Time) bool {
	if eol == nil {
		return false
	}

	switch v := eol.(type) {
	case bool:
		return v
	case string:
		eolDate, err := time.Parse("2006-01-02", v)
		if err != nil {
			return false
		}
		return eolDate.Before(now)
	default:
		return false
	}
}

// doRequest performs an HTTP request and decodes the JSON response
func (c *Client) doRequest(url string, result interface{}) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("failed to decode JSON response: %w", err)
	}

	return nil
}
