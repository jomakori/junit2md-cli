package main

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jstemmer/go-junit-report/formatter"
)

// extractErrorSummary extracts a concise error message from the full error output
func extractErrorSummary(contents string) string {
	// Clean the contents first
	cleanContents := stripAnsi(contents)
	lines := strings.Split(cleanContents, "\n")
	
	// First, look for AWS-specific error patterns (highest priority)
	awsErrorRegex := regexp.MustCompile(`(InvalidParameterValueException|InsufficientRolePermissions|AccessDenied|ResourceNotFoundException|ValidationException):\s*(.+)`)
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if matches := awsErrorRegex.FindStringSubmatch(line); len(matches) > 2 {
			return fmt.Sprintf("%s: %s", matches[1], truncate(matches[2], 150))
		}
	}
	
	// Second, look for "Error:" lines that contain the actual error (not "Error Trace")
	terraformErrorRegex := regexp.MustCompile(`^\s*(?:\||│)?\s*Error:\s*(.+)`)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip "Error Trace:" and "Error:      Received" style lines
		if strings.HasPrefix(line, "Error Trace") || strings.Contains(line, "Received unexpected error") {
			continue
		}
		if matches := terraformErrorRegex.FindStringSubmatch(line); len(matches) > 1 {
			return truncate(strings.TrimSpace(matches[1]), 200)
		}
	}
	
	// Third, look for panic messages
	panicRegex := regexp.MustCompile(`panic:\s*(.+)`)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if matches := panicRegex.FindStringSubmatch(line); len(matches) > 1 {
			return truncate("panic: "+strings.TrimSpace(matches[1]), 200)
		}
	}
	
	// Fourth, look for lines containing "failed" or "failure"
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if (strings.Contains(lower, "failed") || strings.Contains(lower, "failure")) &&
			!strings.HasPrefix(line, "---") && !strings.HasPrefix(line, "===") {
			return truncate(line, 200)
		}
	}
	
	// Fallback: return first non-empty, meaningful line
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && 
		   !strings.HasPrefix(line, "---") && 
		   !strings.HasPrefix(line, "===") &&
		   !strings.HasPrefix(line, "Error Trace") &&
		   !strings.HasPrefix(line, "||") &&
		   !strings.HasPrefix(line, "│") &&
		   !strings.HasPrefix(line, "╷") &&
		   !strings.HasPrefix(line, "╵") {
			return truncate(line, 150)
		}
	}
	
	return "Test failed (see details)"
}

// truncate truncates a string to the specified length, adding "..." if truncated
func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen] + "..."
	}
	return s
}

// stripAnsi removes ANSI escape codes from a string
func stripAnsi(s string) string {
	ansiRegex := regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]|\[0m|\[1m|\[31m|\[32m|\[33m|\[4m|\[90m`)
	result := ansiRegex.ReplaceAllString(s, "")
	// Also clean up any leftover escape-like sequences
	result = strings.ReplaceAll(result, "", "")
	return strings.TrimSpace(result)
}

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
		// Extract a concise error summary
		summary := extractErrorSummary(f.Contents)
		fmt.Printf("**Error:** %s\n\n", summary)
		
		// Put full output in a collapsible details section
		fmt.Printf("<details>\n<summary>Full output</summary>\n\n```\n%s\n```\n</details>\n\n", f.Contents)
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

	// Count failures and total from actual test cases, not XML attributes
	failures, total := 0, 0
	for _, s := range suites.Suites {
		for _, c := range s.TestCases {
			total++
			if c.Failure != nil {
				failures++
			}
		}
	}
	fmt.Printf("%d of %d tests failed\n", failures, total)
	for _, s := range suites.Suites {
		hasFailing := false
		for _, c := range s.TestCases {
			if c.Failure != nil {
				hasFailing = true
				break
			}
		}
		if hasFailing {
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
