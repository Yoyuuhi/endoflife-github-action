package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Yoyuuhi/endoflife-github-action/internal/api"
	"github.com/Yoyuuhi/endoflife-github-action/internal/config"
	"github.com/Yoyuuhi/endoflife-github-action/internal/extractor"
	"github.com/Yoyuuhi/endoflife-github-action/internal/report"
	"github.com/Yoyuuhi/endoflife-github-action/internal/version"
)

func main() {
	configPath := flag.String("config", ".github/eol-config.yaml", "Path to configuration file")
	outputPath := flag.String("output", "eol-report.md", "Path to output report file")
	flag.Parse()

	if err := run(*configPath, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, outputPath string) error {
	// 1. Parse configuration
	cfg, err := config.Parse(configPath)
	if err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	fmt.Printf("Loaded configuration with %d package(s)\n", len(cfg.Packages))

	// 2. Initialize API client
	apiClient := api.NewClient()

	// 3. Process each package
	results := []report.PackageResult{}
	latestSupported := make(map[string]string)

	for _, pkg := range cfg.Packages {
		fmt.Printf("\nChecking: %s\n", pkg.Name)
		result := checkPackage(pkg, apiClient)
		results = append(results, result)

		// Get latest supported version for this product (once per product)
		if _, exists := latestSupported[pkg.Product]; !exists {
			if latest, err := apiClient.GetLatestSupported(pkg.Product); err == nil {
				latestSupported[pkg.Product] = latest
				fmt.Printf("  Latest supported %s: %s\n", pkg.Product, latest)
			} else {
				fmt.Printf("  Warning: Could not get latest supported %s: %v\n", pkg.Product, err)
			}
		}
	}

	// 4. Generate report
	rpt := &report.Report{
		Timestamp:       time.Now().UTC(),
		LatestSupported: latestSupported,
		Results:         results,
	}

	reportContent := report.Generate(rpt)

	// 5. Write report to file
	if err := os.WriteFile(outputPath, []byte(reportContent), 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	fmt.Printf("\n✅ Report written to: %s\n", outputPath)

	// 6. Write GitHub Actions outputs
	if err := writeGitHubOutputs(results, outputPath); err != nil {
		fmt.Printf("Warning: Failed to write GitHub outputs: %v\n", err)
	}

	// 7. Print summary
	fmt.Printf("\n%s\n", report.GenerateSummary(results))

	return nil
}

func checkPackage(pkg config.Package, apiClient *api.Client) report.PackageResult {
	result := report.PackageResult{
		Name:    pkg.Name,
		Product: pkg.Product,
	}

	// Extract version
	ext, err := extractor.Factory(pkg.Source.Type)
	if err != nil {
		fmt.Printf("  ❌ Failed to create extractor: %v\n", err)
		result.IsUnknown = true
		return result
	}

	extractedVersion, err := ext.Extract(pkg.Source)
	if err != nil {
		fmt.Printf("  ❌ Failed to extract version: %v\n", err)
		result.IsUnknown = true
		return result
	}

	fmt.Printf("  Extracted version: %s\n", extractedVersion)

	// Transform version if needed
	transformedVersion := version.Transform(extractedVersion, pkg.VersionTransform)
	if transformedVersion != extractedVersion {
		fmt.Printf("  Transformed to: %s\n", transformedVersion)
	}

	result.CurrentVer = extractedVersion

	// Get all cycles to match version
	cycles, err := apiClient.GetAllCycles(pkg.Product)
	if err != nil {
		fmt.Printf("  ❌ Failed to get cycles: %v\n", err)
		result.IsUnknown = true
		return result
	}

	// Match version to cycle
	cycle := version.MatchVersionToCycle(cycles, transformedVersion)
	if cycle == nil {
		fmt.Printf("  ⚠️  No matching cycle found for version %s\n", transformedVersion)
		result.IsUnknown = true
		return result
	}

	fmt.Printf("  Matched to cycle: %s\n", cycle.Cycle)

	// Check EOL status
	isEOL, err := apiClient.IsEOL(cycle)
	if err != nil {
		fmt.Printf("  ❌ Failed to check EOL: %v\n", err)
		result.IsUnknown = true
		return result
	}

	result.IsEOL = isEOL
	result.EOLDate = apiClient.GetEOLDate(cycle)
	result.LatestInCycle = cycle.Latest

	if isEOL {
		fmt.Printf("  🚨 EOL (End date: %s)\n", result.EOLDate)
	} else {
		fmt.Printf("  ✅ Supported (EOL date: %s)\n", result.EOLDate)
	}

	return result
}

func writeGitHubOutputs(results []report.PackageResult, reportPath string) error {
	outputFile := os.Getenv("GITHUB_OUTPUT")
	if outputFile == "" {
		// Not running in GitHub Actions, skip
		return nil
	}

	f, err := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// has_eol
	hasEOL := report.HasEOL(results)
	fmt.Fprintf(f, "has_eol=%t\n", hasEOL)

	// report_path
	fmt.Fprintf(f, "report_path=%s\n", reportPath)

	// eol_packages (JSON array) - using multiline format for safety
	eolPackages := report.GetEOLPackages(results)
	eolPackagesJSON, err := json.Marshal(eolPackages)
	if err != nil {
		return err
	}
	fmt.Fprintf(f, "eol_packages<<%s\n%s\n%s\n", "EOF", string(eolPackagesJSON), "EOF")

	return nil
}
