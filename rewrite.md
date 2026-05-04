# Implementation Plan: Visual Test Summaries for junit2md-cli
## Potential name: `Test Insights Reporter`

## Executive Summary

Your current `junit2md-cli` is a minimal Go CLI that converts JUnit XML to basic Markdown. The `dorny/test-reporter` provides rich, GitHub-native visual test reports with badges, tables, collapsible sections, and summary statistics. This plan outlines how to transform your CLI into a mature, feature-rich tool with similar visual capabilities.

---

## Current State Analysis

### What You Have Now

```junit2md-cli/main.go#L1-76
package main

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jstemmer/go-junit-report/formatter"
)

func printTest(c formatter.JUnitTestCase) {
	text := "✅"
	f := c.Failure
	if f != nil {
		text = "❌"
	}
	k := c.SkipMessage
	if k != nil {
		text = "⏩️"
	}
	fmt.Printf("### %s %s\n", c.Name, text)

	if f != nil {
		fmt.Printf("```\n%s\n```\n", f.Contents)
	} else if k != nil {
		fmt.Printf("%s\n", k.Message)
	}
	d, _ := time.ParseDuration(c.Time)
	fmt.Printf("%v\n", d)
}

func main() {
	suites := &formatter.JUnitTestSuites{}

	err := xml.NewDecoder(os.Stdin).Decode(suites)
	if err != nil {
		panic(err)
	}

	failures, total := 0, 0
	for _, s := range suites.Suites {
		failures += s.Failures
		total += len(s.TestCases)
	}
	fmt.Printf("%d of %d tests failed\n", failures, total)
	for _, s := range suites.Suites {
		if s.Failures > 0 {
			printSuiteHeader(s)
			for _, c := range s.TestCases {
				if f := c.Failure; f != nil {
					printTest(c)
				}
			}
		}
	}
	for _, s := range suites.Suites {
		printSuiteHeader(s)
		for _, c := range s.TestCases {
			if c.Failure == nil {
				printTest(c)
			}
		}
	}
}

func printSuiteHeader(s formatter.JUnitTestSuite) {
	fmt.Printf("## %s", s.Name)
	for _, p := range s.Properties {
		if strings.HasPrefix(p.Name, "coverage.") {
			v, _ := strconv.ParseFloat(p.Value, 10)
			fmt.Printf("(%.0f%%)", v)
		}
	}
	fmt.Println()
}
```

**Current Output:**
```junit2md-cli/test-report.md#L1-28
2 of 5 tests failed
## github.com/alexec/junit2md/example
### TestFailing ❌
```
    example_test.go:10: this test failed
```
0s
### TestPanic ❌
```
panic: kaboom!
/usr/local/Cellar/go/1.18.1/libexec/src/testing/testing.go:1389 +0x24e
/usr/local/Cellar/go/1.18.1/libexec/src/testing/testing.go:1392 +0x39f
/usr/local/Cellar/go/1.18.1/libexec/src/runtime/panic.go:838 +0x207
/Users/acollins8/go/src/github.com/alexec/junit2md/example/example.go:10
/Users/acollins8/go/src/github.com/alexec/junit2md/example/example_test.go:18 +0x31
/usr/local/Cellar/go/1.18.1/libexec/src/testing/testing.go:1439 +0x102
/usr/local/Cellar/go/1.18.1/libexec/src/testing/testing.go:1486 +0x35f
```
0s
## github.com/alexec/junit2md/example
### TestPassing ✅
0s
### TestSkipped ⏩️
    example_test.go:14: this test is skipped
0s
## github.com/alexec/junit2md/example/coverage(50%)
### TestCoverage ✅
0s
```

### Gaps vs. dorny/test-reporter

| Feature | Current | Target |
|---------|---------|--------|
| Summary badge | ❌ | ✅ Visual badge with pass/fail/skip counts |
| Summary table | ❌ | ✅ Table with all suites |
| Collapsible details | ❌ | ✅ Auto-collapse on success |
| Execution time formatting | Basic | Human-readable (ms/s/m) |
| Multiple input formats | JUnit only | JUnit, Go JSON, others |
| CLI flags | None | Rich configuration |
| Output formats | Markdown only | Markdown, GitHub Actions Summary |
| File-based input | stdin only | File paths with glob support |
| Anchor links | ❌ | ✅ Linkable sections |
| Test filtering | ❌ | ✅ Show only failed tests |
| Report size limits | ❌ | ✅ Auto-trim for GitHub limits |

---

## Implementation Phases

### Phase 1: Project Restructuring & Core Infrastructure

**Goal:** Transform from single-file to proper Go project structure

#### 1.1 New Directory Structure

```/dev/null/structure.txt#L1-25
junit2md-cli/
├── cmd/
│   └── junit2md/
│       └── main.go              # CLI entry point
├── internal/
│   ├── config/
│   │   └── config.go            # CLI configuration
│   ├── parser/
│   │   ├── parser.go            # Parser interface
│   │   ├── junit/
│   │   │   └── junit.go         # JUnit XML parser
│   │   └── gojson/
│   │       └── gojson.go        # Go test JSON parser
│   ├── report/
│   │   ├── report.go            # Report generator interface
│   │   ├── markdown.go          # Markdown output
│   │   └── templates/           # Embedded templates
│   ├── model/
│   │   └── results.go           # Data models
│   └── utils/
│       └── markdown.go          # Markdown utilities
├── pkg/                         # Public API (if needed)
├── testdata/                    # Test fixtures
├── .github/
│   └── workflows/
│       ├── ci.yml               # CI workflow
│       ├── goreleaser.yml       # Release workflow
│       └── test-report.yml      # Dogfooding workflow
└── ...
```

#### 1.2 CLI Framework

Use [cobra](https://github.com/spf13/cobra) for mature CLI handling:

```/dev/null/main.go#L1-50
package main

import (
    "github.com/spf13/cobra"
)

func main() {
    rootCmd := &cobra.Command{
        Use:   "junit2md",
        Short: "Convert test results to beautiful Markdown reports",
        Long:  `A CLI tool that converts JUnit XML and other test formats
into visual Markdown reports suitable for GitHub Actions summaries.`,
    }

    // Global flags
    rootCmd.PersistentFlags().StringP("output", "o", "-", "Output file (- for stdout)")
    rootCmd.PersistentFlags().StringP("format", "f", "auto", "Input format (auto|junit|go-json)")
    rootCmd.PersistentFlags().String("title", "", "Report title")
    rootCmd.PersistentFlags().String("badge-title", "tests", "Badge title")
    
    // Display flags
    rootCmd.PersistentFlags().String("list-suites", "all", "Which suites to list (all|failed|none)")
    rootCmd.PersistentFlags().String("list-tests", "all", "Which tests to list (all|failed|none)")
    rootCmd.PersistentFlags().Bool("only-summary", false, "Show only summary, no details")
    rootCmd.PersistentFlags().String("collapsed", "auto", "Collapse details (auto|always|never)")
    
    // Output flags
    rootCmd.PersistentFlags().Bool("github-summary", false, "Output for GitHub Actions summary")
    rootCmd.PersistentFlags().Int("max-length", 65535, "Maximum report length in bytes")

    rootCmd.Execute()
}
```

---

### Phase 2: Data Models

**Goal:** Create robust data structures matching dorny/test-reporter's model

#### 2.1 Core Models

```/dev/null/results.go#L1-95
package model

import "time"

// TestRunResult represents a complete test run (one input file)
type TestRunResult struct {
    Path      string
    Suites    []*TestSuiteResult
    TotalTime time.Duration
}

func (r *TestRunResult) Tests() int {
    total := 0
    for _, s := range r.Suites {
        total += s.Tests()
    }
    return total
}

func (r *TestRunResult) Passed() int {
    total := 0
    for _, s := range r.Suites {
        total += s.Passed()
    }
    return total
}

func (r *TestRunResult) Failed() int {
    total := 0
    for _, s := range r.Suites {
        total += s.Failed()
    }
    return total
}

func (r *TestRunResult) Skipped() int {
    total := 0
    for _, s := range r.Suites {
        total += s.Skipped()
    }
    return total
}

func (r *TestRunResult) Result() ExecutionResult {
    for _, s := range r.Suites {
        if s.Result() == ResultFailed {
            return ResultFailed
        }
    }
    return ResultSuccess
}

// TestSuiteResult represents a test suite
type TestSuiteResult struct {
    Name      string
    Groups    []*TestGroupResult
    TotalTime time.Duration
}

// TestGroupResult represents a group of tests (e.g., a test class)
type TestGroupResult struct {
    Name  string
    Tests []*TestCaseResult
}

// TestCaseResult represents a single test case
type TestCaseResult struct {
    Name     string
    Result   ExecutionResult
    Duration time.Duration
    Error    *TestError
}

// TestError contains error details for failed tests
type TestError struct {
    Path    string // Source file path
    Line    int    // Line number
    Message string // Error message
    Details string // Full stack trace / details
}

// ExecutionResult represents the outcome of a test
type ExecutionResult string

const (
    ResultSuccess ExecutionResult = "success"
    ResultFailed  ExecutionResult = "failed"
    ResultSkipped ExecutionResult = "skipped"
)
```

---

### Phase 3: Parser System

**Goal:** Extensible parser architecture supporting multiple formats

#### 3.1 Parser Interface

```/dev/null/parser.go#L1-30
package parser

import (
    "io"
    "github.com/kitproj/junit2md/internal/model"
)

// Parser converts test results from various formats
type Parser interface {
    // Parse reads test results from the reader
    Parse(r io.Reader) (*model.TestRunResult, error)
    
    // Name returns the parser name
    Name() string
}

// Registry holds available parsers
var registry = make(map[string]Parser)

// Register adds a parser to the registry
func Register(name string, p Parser) {
    registry[name] = p
}

// Get retrieves a parser by name
func Get(name string) (Parser, bool) {
    p, ok := registry[name]
    return p, ok
}
```

#### 3.2 Enhanced JUnit Parser

```/dev/null/junit.go#L1-80
package junit

import (
    "encoding/xml"
    "io"
    "time"
    
    "github.com/kitproj/junit2md/internal/model"
    "github.com/kitproj/junit2md/internal/parser"
)

func init() {
    parser.Register("junit", &JUnitParser{})
    parser.Register("java-junit", &JUnitParser{})  // Alias
}

type JUnitParser struct{}

func (p *JUnitParser) Name() string { return "junit" }

func (p *JUnitParser) Parse(r io.Reader) (*model.TestRunResult, error) {
    var suites junitTestSuites
    if err := xml.NewDecoder(r).Decode(&suites); err != nil {
        return nil, err
    }
    
    result := &model.TestRunResult{
        Suites: make([]*model.TestSuiteResult, 0, len(suites.Suites)),
    }
    
    for _, suite := range suites.Suites {
        testSuite := &model.TestSuiteResult{
            Name: suite.Name,
            TotalTime: parseDuration(suite.Time),
            Groups: []*model.TestGroupResult{
                {
                    Name:  suite.Name,
                    Tests: make([]*model.TestCaseResult, 0, len(suite.TestCases)),
                },
            },
        }
        
        for _, tc := range suite.TestCases {
            testCase := &model.TestCaseResult{
                Name:     tc.Name,
                Duration: parseDuration(tc.Time),
                Result:   model.ResultSuccess,
            }
            
            if tc.Failure != nil {
                testCase.Result = model.ResultFailed
                testCase.Error = &model.TestError{
                    Message: tc.Failure.Message,
                    Details: tc.Failure.Contents,
                }
                // Extract file:line from stack trace
                extractSourceLocation(testCase.Error)
            } else if tc.Skipped != nil {
                testCase.Result = model.ResultSkipped
            }
            
            testSuite.Groups[0].Tests = append(testSuite.Groups[0].Tests, testCase)
        }
        
        result.Suites = append(result.Suites, testSuite)
    }
    
    return result, nil
}
```

#### 3.3 Go Test JSON Parser (New Format Support)

```/dev/null/gojson.go#L1-60
package gojson

import (
    "bufio"
    "encoding/json"
    "io"
    
    "github.com/kitproj/junit2md/internal/model"
    "github.com/kitproj/junit2md/internal/parser"
)

func init() {
    parser.Register("go-json", &GoJSONParser{})
    parser.Register("golang-json", &GoJSONParser{})  // Alias
}

// GoJSONParser parses `go test -json` output
type GoJSONParser struct{}

type testEvent struct {
    Time    string  `json:"Time"`
    Action  string  `json:"Action"`
    Package string  `json:"Package"`
    Test    string  `json:"Test"`
    Elapsed float64 `json:"Elapsed"`
    Output  string  `json:"Output"`
}

func (p *GoJSONParser) Parse(r io.Reader) (*model.TestRunResult, error) {
    scanner := bufio.NewScanner(r)
    
    packages := make(map[string]*model.TestSuiteResult)
    tests := make(map[string]*model.TestCaseResult)
    
    for scanner.Scan() {
        var event testEvent
        if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
            continue // Skip malformed lines
        }
        
        // Process events: run, output, pass, fail, skip
        switch event.Action {
        case "run":
            // Initialize test case
        case "pass", "fail", "skip":
            // Finalize test case with result
        case "output":
            // Accumulate output for error details
        }
    }
    
    // Convert maps to result structure
    // ...
    
    return &model.TestRunResult{}, nil
}
```

---

### Phase 4: Visual Report Generator

**Goal:** Generate beautiful, GitHub-compatible Markdown reports

#### 4.1 Report Configuration

```/dev/null/config.go#L1-30
package report

// Options configures report generation
type Options struct {
    Title        string
    BadgeTitle   string
    ListSuites   ListFilter // all | failed | none
    ListTests    ListFilter // all | failed | none
    OnlySummary  bool
    Collapsed    CollapseMode // auto | always | never
    MaxLength    int
    BaseURL      string
    SlugPrefix   string
}

type ListFilter string

const (
    FilterAll    ListFilter = "all"
    FilterFailed ListFilter = "failed"
    FilterNone   ListFilter = "none"
)

type CollapseMode string

const (
    CollapseAuto   CollapseMode = "auto"
    CollapseAlways CollapseMode = "always"
    CollapseNever  CollapseMode = "never"
)
```

#### 4.2 Markdown Utilities

```/dev/null/markdown.go#L1-70
package utils

import (
    "fmt"
    "net/url"
    "strings"
    "time"
)

// Icons for test results
const (
    IconSuccess = "✅"
    IconFail    = "❌"
    IconSkip    = "⚪"
)

// Alignment for table columns
type Align string

const (
    AlignLeft   Align = ":---"
    AlignCenter Align = ":---:"
    AlignRight  Align = "---:"
)

// Table generates a Markdown table
func Table(headers []string, align []Align, rows [][]string) string {
    var sb strings.Builder
    
    // Header row
    sb.WriteString("|")
    for _, h := range headers {
        sb.WriteString(h)
        sb.WriteString("|")
    }
    sb.WriteString("\n")
    
    // Alignment row
    sb.WriteString("|")
    for _, a := range align {
        sb.WriteString(string(a))
        sb.WriteString("|")
    }
    sb.WriteString("\n")
    
    // Data rows
    for _, row := range rows {
        sb.WriteString("|")
        for _, cell := range row {
            sb.WriteString(escapeTable(cell))
            sb.WriteString("|")
        }
        sb.WriteString("\n")
    }
    
    return sb.String()
}

// FormatDuration formats duration in human-readable form
func FormatDuration(d time.Duration) string {
    if d >= time.Minute {
        return fmt.Sprintf("%.1fm", d.Minutes())
    }
    if d >= time.Second {
        return fmt.Sprintf("%.1fs", d.Seconds())
    }
    return fmt.Sprintf("%dms", d.Milliseconds())
}

// Badge generates a shields.io badge URL
func Badge(label, message, color string) string {
    l := encodeShields(label)
    m := encodeShields(message)
    return fmt.Sprintf("![%s](https://img.shields.io/badge/%s-%s-%s)", label, l, m, color)
}
```

#### 4.3 Report Generator

```/dev/null/report.go#L1-150
package report

import (
    "fmt"
    "strings"
    
    "github.com/kitproj/junit2md/internal/model"
    "github.com/kitproj/junit2md/internal/utils"
)

// Generate creates a Markdown report from test results
func Generate(results []*model.TestRunResult, opts Options) string {
    var sections []string
    
    // Title
    if opts.Title != "" {
        sections = append(sections, fmt.Sprintf("# %s", opts.Title))
    }
    
    // Summary badge
    badge := generateBadge(results, opts)
    sections = append(sections, badge)
    
    // Summary table
    summaryTable := generateSummaryTable(results, opts)
    sections = append(sections, summaryTable)
    
    // Details section (collapsible)
    if !opts.OnlySummary {
        details := generateDetails(results, opts)
        if shouldCollapse(results, opts) {
            details = wrapCollapsible(details, "Expand for details")
        }
        sections = append(sections, details)
    }
    
    report := strings.Join(sections, "\n\n")
    
    // Trim if exceeds max length
    if opts.MaxLength > 0 && len(report) > opts.MaxLength {
        report = trimReport(report, opts.MaxLength)
    }
    
    return report
}

func generateBadge(results []*model.TestRunResult, opts Options) string {
    var passed, failed, skipped int
    for _, r := range results {
        passed += r.Passed()
        failed += r.Failed()
        skipped += r.Skipped()
    }
    
    var parts []string
    if passed > 0 {
        parts = append(parts, fmt.Sprintf("%d passed", passed))
    }
    if failed > 0 {
        parts = append(parts, fmt.Sprintf("%d failed", failed))
    }
    if skipped > 0 {
        parts = append(parts, fmt.Sprintf("%d skipped", skipped))
    }
    
    message := "none"
    if len(parts) > 0 {
        message = strings.Join(parts, ", ")
    }
    
    color := "success"
    if failed > 0 {
        color = "critical"
    } else if passed == 0 && failed == 0 {
        color = "yellow"
    }
    
    hint := "Tests passed successfully"
    if failed > 0 {
        hint = "Tests failed"
    }
    
    return utils.Badge(opts.BadgeTitle, message, color)
}

func generateSummaryTable(results []*model.TestRunResult, opts Options) string {
    headers := []string{"Suite", "Passed", "Failed", "Skipped", "Time"}
    align := []utils.Align{
        utils.AlignLeft,
        utils.AlignRight,
        utils.AlignRight,
        utils.AlignRight,
        utils.AlignRight,
    }
    
    var rows [][]string
    for _, r := range results {
        for _, s := range r.Suites {
            if opts.ListSuites == FilterFailed && s.Result() != model.ResultFailed {
                continue
            }
            if opts.ListSuites == FilterNone {
                continue
            }
            
            row := []string{
                s.Name,
                formatCount(s.Passed(), utils.IconSuccess),
                formatCount(s.Failed(), utils.IconFail),
                formatCount(s.Skipped(), utils.IconSkip),
                utils.FormatDuration(s.TotalTime),
            }
            rows = append(rows, row)
        }
    }
    
    return utils.Table(headers, align, rows)
}

func wrapCollapsible(content, summary string) string {
    return fmt.Sprintf("<details><summary>%s</summary>\n\n%s\n\n</details>", summary, content)
}
```

---

### Phase 5: GitHub Actions Integration

**Goal:** First-class support for GitHub Actions summaries

#### 5.1 GitHub Actions Summary Output

```/dev/null/github.go#L1-40
package github

import (
    "os"
    "fmt"
)

// WriteToSummary writes content to GitHub Actions job summary
func WriteToSummary(content string) error {
    summaryFile := os.Getenv("GITHUB_STEP_SUMMARY")
    if summaryFile == "" {
        return fmt.Errorf("GITHUB_STEP_SUMMARY not set")
    }
    
    f, err := os.OpenFile(summaryFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer f.Close()
    
    _, err = f.WriteString(content + "\n")
    return err
}

// IsGitHubActions returns true if running in GitHub Actions
func IsGitHubActions() bool {
    return os.Getenv("GITHUB_ACTIONS") == "true"
}
```

#### 5.2 New CI Workflow

```/dev/null/ci.yml#L1-80
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

permissions:
  contents: read
  actions: read
  checks: write

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.21'
          
      - name: Install dependencies
        run: go mod download
        
      - name: Run tests
        run: |
          go test -v -coverprofile=coverage.out -json ./... > test-results.json 2>&1 || true
          
      - name: Generate test report
        if: always()
        run: |
          go run ./cmd/junit2md \
            --format go-json \
            --title "Test Results" \
            --github-summary \
            < test-results.json
            
      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          files: ./coverage.out

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: golangci/golangci-lint-action@v4
        with:
          version: latest
```

---

### Phase 6: Testing Infrastructure

**Goal:** Comprehensive testing with fixtures and golden tests

#### 6.1 Test Fixtures

Create test fixtures in `testdata/`:

```/dev/null/testdata-structure.txt#L1-15
testdata/
├── junit/
│   ├── simple.xml
│   ├── failures.xml
│   ├── nested-suites.xml
│   └── large.xml
├── gojson/
│   ├── simple.json
│   └── failures.json
└── golden/
    ├── simple.md
    ├── failures.md
    └── badge-only.md
```

#### 6.2 Golden Tests

```/dev/null/report_test.go#L1-50
package report_test

import (
    "os"
    "path/filepath"
    "testing"
    
    "github.com/kitproj/junit2md/internal/parser/junit"
    "github.com/kitproj/junit2md/internal/report"
)

func TestGolden(t *testing.T) {
    tests := []struct {
        name   string
        input  string
        golden string
        opts   report.Options
    }{
        {
            name:   "simple",
            input:  "testdata/junit/simple.xml",
            golden: "testdata/golden/simple.md",
            opts:   report.DefaultOptions,
        },
        {
            name:   "failures",
            input:  "testdata/junit/failures.xml",
            golden: "testdata/golden/failures.md",
            opts:   report.DefaultOptions,
        },
    }
    
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            f, _ := os.Open(tc.input)
            defer f.Close()
            
            parser := &junit.JUnitParser{}
            results, _ := parser.Parse(f)
            
            output := report.Generate([]*model.TestRunResult{results}, tc.opts)
            golden, _ := os.ReadFile(tc.golden)
            
            if output != string(golden) {
                t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", output, golden)
            }
        })
    }
}
```

---

### Phase 7: Documentation & Examples

#### 7.1 Enhanced README

```/dev/null/README.md#L1-120
# junit2md

[![Tests](https://img.shields.io/badge/tests-passing-success)](https://github.com/kitproj/junit2md)
[![Go Report Card](https://goreportcard.com/badge/github.com/kitproj/junit2md)](https://goreportcard.com/report/github.com/kitproj/junit2md)

Convert test results from multiple formats into beautiful Markdown reports, 
optimized for GitHub Actions summaries.

## Features

- 📊 **Visual summaries** with badges, tables, and collapsible details
- 🔌 **Multiple formats** - JUnit XML, Go test JSON, and more
- 🎯 **GitHub Actions** native support for job summaries
- ⚡ **Fast & lightweight** - single binary, no dependencies
- 🎨 **Customizable** - filter tests, customize appearance

## Example Output

![Example Report](screenshot.png)

## Installation

### Homebrew (macOS/Linux)
```bash
brew install kitproj/tap/junit2md
```

### Go Install
```bash
go install github.com/kitproj/junit2md/cmd/junit2md@latest
```

### Direct Download
```bash
curl -sSL https://raw.githubusercontent.com/kitproj/junit2md/main/install.sh | sh
```

## Usage

### Basic Usage
```bash
# From JUnit XML
junit2md < junit.xml > report.md

# From Go test JSON
go test -json ./... | junit2md --format go-json > report.md
```

### GitHub Actions

```yaml
- name: Run tests
  run: go test -json ./... > test-results.json 2>&1 || true

- name: Generate report
  if: always()
  run: |
    junit2md \
      --format go-json \
      --title "Test Results" \
      --github-summary \
      < test-results.json
```

### CLI Options

| Flag | Description | Default |
|------|-------------|---------|
| `--format, -f` | Input format (auto, junit, go-json) | auto |
| `--output, -o` | Output file (- for stdout) | - |
| `--title` | Report title | (none) |
| `--badge-title` | Badge label | tests |
| `--list-suites` | Which suites to show (all, failed, none) | all |
| `--list-tests` | Which tests to show (all, failed, none) | all |
| `--only-summary` | Show only summary table | false |
| `--collapsed` | Collapse details (auto, always, never) | auto |
| `--github-summary` | Write to GitHub Actions summary | false |

## Supported Formats

- **JUnit XML** - Standard JUnit format from most test frameworks
- **Go JSON** - Output from `go test -json`
- More coming soon...
```

---

## Implementation Priority & Timeline

| Phase | Priority | Estimated Effort | Dependencies |
|-------|----------|------------------|--------------|
| 1. Project Restructuring | 🔴 High | 2-3 days | None |
| 2. Data Models | 🔴 High | 1 day | Phase 1 |
| 3. Parser System | 🔴 High | 2-3 days | Phase 2 |
| 4. Visual Report Generator | 🔴 High | 3-4 days | Phase 2, 3 |
| 5. GitHub Actions Integration | 🟡 Medium | 1-2 days | Phase 4 |
| 6. Testing Infrastructure | 🟡 Medium | 2-3 days | Phase 1-4 |
| 7. Documentation | 🟢 Low | 1-2 days | All |

**Total Estimated Effort:** 12-18 days

---

## Visual Output Comparison

### Current Output (Basic)
```/dev/null/current-output.md#L1-10
2 of 5 tests failed
## github.com/alexec/junit2md/example
### TestFailing ❌
```
    example_test.go:10: this test failed
```
0s
```

### Target Output (Enhanced)
```/dev/null/target-output.md#L1-35
# Test Results

![tests](https://img.shields.io/badge/tests-3%20passed%2C%202%20failed-critical)

| Suite | Passed | Failed | Skipped | Time |
|:------|-------:|-------:|--------:|-----:|
| [github.com/example/pkg](#r0) | 2 ✅ | 2 ❌ | 1 ⚪ | 1.2s |
| [github.com/example/coverage](#r1) | 1 ✅ | | | 0.1s |

<details><summary>Expand for details</summary>

## ❌ github.com/example/pkg

**5** tests completed in **1.2s** with **2** passed, **2** failed and **1** skipped.

| Test suite | Passed | Failed | Skipped | Time |
|:-----------|-------:|-------:|--------:|-----:|
| [example](#r0s0) | 2 ✅ | 2 ❌ | 1 ⚪ | 1.2s |

### ❌ example
```
❌ TestFailing
    example_test.go:10: this test failed
❌ TestPanic
    panic: kaboom!
✅ TestPassing
✅ TestOther
⚪ TestSkipped
```

</details>
```

---

## Additional Recommendations

### Code Quality Tools

1. **Linting**: Add `golangci-lint` with a comprehensive config
2. **Pre-commit hooks**: Use `pre-commit` for automated checks
3. **Semantic versioning**: Implement `semantic-release` for automated releases

### Future Enhancements

1. **More parsers**: pytest, RSpec, PHPUnit
2. **HTML output**: Standalone HTML reports
3. **Trend analysis**: Compare against previous runs
4. **Annotations**: GitHub code annotations for failures
5. **Slack/Teams integration**: Post summaries to chat

---

Would you like me to start implementing any specific phase, or would you like more details on any particular aspect of this plan?

