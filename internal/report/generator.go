package report

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PackageResult represents the EOL check result for a single package
type PackageResult struct {
	Name          string
	Product       string
	CurrentVer    string
	EOLDate       string
	LatestInCycle string
	IsEOL         bool
	IsUnknown     bool
}

// Report represents the complete EOL check report
type Report struct {
	Timestamp       time.Time
	LatestSupported map[string]string // product -> latest supported version
	Results         []PackageResult
}

// Generate creates a markdown report from the results
func Generate(report *Report) string {
	var sb strings.Builder

	// Header
	sb.WriteString("# End-of-Life チェックレポート\n\n")
	sb.WriteString(fmt.Sprintf("生成日時: %s\n\n", report.Timestamp.Format("2006-01-02 15:04:05 UTC")))
	sb.WriteString("---\n\n")

	// Latest supported versions
	if len(report.LatestSupported) > 0 {
		sb.WriteString("**現在サポート中の最新バージョン**\n")
		for product, version := range report.LatestSupported {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", product, version))
		}
		sb.WriteString("\n---\n\n")
	}

	// Package results
	for _, result := range report.Results {
		sb.WriteString(fmt.Sprintf("## %s\n\n", result.Name))
		sb.WriteString(fmt.Sprintf("- **現在のバージョン**: %s\n", formatValue(result.CurrentVer)))
		sb.WriteString(fmt.Sprintf("- **EOL 日付**: %s\n", formatValue(result.EOLDate)))
		sb.WriteString(fmt.Sprintf("- **この系列の最終版**: %s\n", formatValue(result.LatestInCycle)))
		sb.WriteString(fmt.Sprintf("- **ステータス**: %s\n\n", getStatusEmoji(result)))
	}

	// Reference links
	sb.WriteString("## 参考リンク\n\n")
	uniqueProducts := getUniqueProducts(report.Results)
	titleCaser := cases.Title(language.English)
	for _, product := range uniqueProducts {
		sb.WriteString(fmt.Sprintf("- [%s Releases](https://endoflife.date/%s)\n",
			titleCaser.String(product), product))
	}

	return sb.String()
}

// HasEOL checks if any package in the report is EOL
func HasEOL(results []PackageResult) bool {
	for _, result := range results {
		if result.IsEOL {
			return true
		}
	}
	return false
}

// GetEOLPackages returns a list of package names that are EOL
func GetEOLPackages(results []PackageResult) []string {
	var eolPackages []string
	for _, result := range results {
		if result.IsEOL {
			eolPackages = append(eolPackages, result.Name)
		}
	}
	return eolPackages
}

// formatValue returns "unknown" for empty values
func formatValue(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

// getStatusEmoji returns the appropriate status emoji
func getStatusEmoji(result PackageResult) string {
	if result.IsUnknown {
		return "❓ 不明"
	}
	if result.IsEOL {
		return "🚨 EOL"
	}
	return "✅ サポート中"
}

// getUniqueProducts returns a list of unique products from results
func getUniqueProducts(results []PackageResult) []string {
	seen := make(map[string]bool)
	var products []string

	for _, result := range results {
		if !seen[result.Product] {
			seen[result.Product] = true
			products = append(products, result.Product)
		}
	}

	return products
}

// GenerateSummary creates a brief text summary
func GenerateSummary(results []PackageResult) string {
	eolCount := 0
	unknownCount := 0

	for _, result := range results {
		if result.IsEOL {
			eolCount++
		} else if result.IsUnknown {
			unknownCount++
		}
	}

	if eolCount > 0 {
		return fmt.Sprintf("⚠️ %d package(s) are end-of-life", eolCount)
	}
	if unknownCount > 0 {
		return fmt.Sprintf("❓ %d package(s) have unknown status", unknownCount)
	}
	return "✅ All packages are supported"
}
