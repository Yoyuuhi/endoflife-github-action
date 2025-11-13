# End-of-Life GitHub Action

A reusable GitHub Action that checks package versions against [endoflife.date](https://endoflife.date) API using YAML configuration. Written in Go for performance and reliability.

## Features

- ✅ **Configuration-based**: Define all packages to check in a single YAML file
- ✅ **Multiple extraction methods**: Regex, YAML, JSON, or direct version input
- ✅ **Version transformation**: Normalize versions (e.g., `1.20.5` → `1.20`)
- ✅ **Markdown reports**: Generate beautiful, informative reports
- ✅ **GitHub Actions integration**: Outputs for workflow automation
- ✅ **Fast and reliable**: Written in Go, packaged as Docker action

## Quick Start

### 1. Create Configuration File

Create `.github/eol-config.yaml` in your repository:

```yaml
packages:
  - name: "Go (go.mod)"
    product: "go"
    source:
      type: "regex"
      path: "go.mod"
      pattern: '^go ([0-9.]+)'

  - name: "Debian"
    product: "debian"
    source:
      type: "regex"
      path: "Dockerfile"
      pattern: 'FROM.*debian([0-9]+)'
```

### 2. Add Workflow

Create `.github/workflows/eol-check.yml`:

```yaml
name: End-of-Life Check

on:
  schedule:
    - cron: '0 9 * * 1'  # Every Monday at 9:00 UTC
  workflow_dispatch:

jobs:
  check-eol:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Run EOL Check
        id: eol-check
        uses: Yoyuuhi/endoflife-github-action@v0.0.1
        with:
          config_file: '.github/eol-config.yaml'
      
      - name: Upload Report
        uses: actions/upload-artifact@v4
        with:
          name: eol-report
          path: eol-report.md
```

## Configuration Reference

### Package Definition

```yaml
packages:
  - name: string              # Display name for the package
    product: string           # Product ID from endoflife.date
    source:                   # Where to extract version
      type: string            # "regex", "yaml", "json", or "direct"
      path: string            # File path (for regex/yaml/json)
      pattern: string         # Regex pattern (for regex type)
      key: string             # Key path (for yaml/json type)
      version: string         # Version string (for direct type)
    version_transform: string # Optional: "major.minor" or "major"
```

### Source Types

#### 1. Regex Extraction

Extract version from any text file using regular expressions:

```yaml
source:
  type: "regex"
  path: "go.mod"
  pattern: '^go ([0-9.]+)'
```

Use capture groups `()` to extract specific parts. Without capture groups, the entire match is used.

#### 2. YAML Extraction

Extract from YAML files using dot-notation key paths:

```yaml
source:
  type: "yaml"
  path: "helm/values.yaml"
  key: "image.tag"
```

For this YAML file:
```yaml
image:
  repository: myapp
  tag: "v1.2.3"
```

#### 3. JSON Extraction

Extract from JSON files using dot-notation key paths:

```yaml
source:
  type: "json"
  path: "package.json"
  key: "engines.node"
```

#### 4. Direct Version

Specify version directly in configuration:

```yaml
source:
  type: "direct"
  version: "3.11"
```

### Version Transformation

Normalize versions to match endoflife.date cycle format:

```yaml
version_transform: "major.minor"  # 1.20.5 → 1.20
version_transform: "major"        # 1.20.5 → 1
```

## Action Inputs

| Input | Required | Default | Description |
|-------|----------|---------|-------------|
| `config_file` | No | `.github/eol-config.yaml` | Path to YAML configuration file |
| `output_file` | No | `eol-report.md` | Output markdown report file path |

## Action Outputs

| Output | Description |
|--------|-------------|
| `has_eol` | Whether any package is EOL (`true`/`false`) |
| `report_path` | Path to generated report file |
| `eol_packages` | JSON array of EOL package names |

## Usage Examples

### Example 1: Basic Check with Report

```yaml
- name: Run EOL Check
  id: eol-check
  uses: Yoyuuhi/endoflife-github-action@v0.0.1

- name: Show Report
  run: cat eol-report.md >> $GITHUB_STEP_SUMMARY
```

### Example 2: Create Issue on EOL

```yaml
- name: Run EOL Check
  id: eol-check
  uses: Yoyuuhi/endoflife-github-action@v0.0.1

- name: Create Issue
  if: steps.eol-check.outputs.has_eol == 'true'
  uses: actions/github-script@v7
  with:
    script: |
      const fs = require('fs');
      const body = fs.readFileSync('eol-report.md', 'utf8');
      
      await github.rest.issues.create({
        owner: context.repo.owner,
        repo: context.repo.repo,
        title: '🚨 Packages are End-of-Life',
        body: body,
        labels: ['eol', 'security']
      });
```

### Example 3: Fail on EOL

```yaml
- name: Run EOL Check
  id: eol-check
  uses: Yoyuuhi/endoflife-github-action@v0.0.1

- name: Fail if EOL
  if: steps.eol-check.outputs.has_eol == 'true'
  run: |
    echo "::error::Some packages are end-of-life"
    exit 1
```

### Example 4: Slack Notification

```yaml
- name: Run EOL Check
  id: eol-check
  uses: Yoyuuhi/endoflife-github-action@v0.0.1

- name: Notify Slack
  if: steps.eol-check.outputs.has_eol == 'true'
  env:
    PACKAGES: ${{ steps.eol-check.outputs.eol_packages }}
  run: |
    curl -X POST ${{ secrets.SLACK_WEBHOOK }} \
      -H 'Content-Type: application/json' \
      -d "{\"text\":\"⚠️ EOL packages detected: $PACKAGES\"}"
```

## Report Format

The action generates a markdown report with:

- Generation timestamp
- Latest supported versions for each product
- Per-package details:
  - Current version
  - EOL date
  - Latest version in the cycle
  - Status emoji (🚨 EOL, ✅ Supported, ❓ Unknown)
- Reference links to endoflife.date

Example output:

```markdown
# End-of-Life チェックレポート

生成日時: 2024-01-15 10:30:00 UTC

---

**現在サポート中の最新バージョン**
- go: 1.21
- debian: 12

---

## Go (go.mod)

- **現在のバージョン**: 1.20.5
- **EOL 日付**: 2024-08-01
- **この系列の最終版**: 1.20.12
- **ステータス**: ✅ サポート中

## Debian

- **現在のバージョン**: 11
- **EOL 日付**: 2024-06-30
- **この系列の最終版**: 11.9
- **ステータス**: 🚨 EOL

## 参考リンク

- [Go Releases](https://endoflife.date/go)
- [Debian Releases](https://endoflife.date/debian)
```

## Development

### Prerequisites

- Go 1.25 or later
- Docker (for building action)

### Build

```bash
# Build binary
make build

# Run tests
make test

# Build Docker image
make docker-build
```

### Local Testing

```bash
# Run locally
./bin/eol-checker --config examples/eol-config.yaml --output report.md

# Test with Docker
make docker-test
```

### Running Tests

```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v -cover ./...

# Run specific package tests
go test -v ./internal/config
```

## Migration from Existing Workflows

If you have an existing EOL check workflow with bash scripts:

**Before**: Multiple steps with duplicated code
```yaml
- name: Check Go
  run: |
    # 50 lines of bash...

- name: Check Debian
  run: |
    # 50 lines of bash...
```

**After**: Single action call with config
```yaml
- uses: Yoyuuhi/endoflife-github-action@v0.0.1
  with:
    config_file: '.github/eol-config.yaml'
```

Benefits:
- ✅ No code duplication
- ✅ Easy to add new packages
- ✅ Reusable across repositories
- ✅ Maintainable and testable

## Supported Products

This action supports all products available on [endoflife.date](https://endoflife.date), including:

- Programming languages: Go, Python, Ruby, Node.js, Java, etc.
- Operating systems: Debian, Ubuntu, Alpine, CentOS, etc.
- Databases: PostgreSQL, MySQL, MongoDB, Redis, etc.
- Web servers: Nginx, Apache, etc.
- Frameworks: Django, Rails, Laravel, etc.
- And many more...

Check the [endoflife.date website](https://endoflife.date) for the complete list.

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Related Projects

- [endoflife.date](https://endoflife.date) - The API this action uses
- [sindrel/endoflife-github-action](https://github.com/sindrel/endoflife-github-action) - Python-based action

## Support

If you encounter any issues or have questions, please [open an issue](https://github.com/Yoyuuhi/endoflife-github-action/issues).

