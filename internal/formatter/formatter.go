// Package formatter renders GoRobocop inspection reports in text, JSON, and SARIF 2.1.0 formats.
package formatter

import (
	"fmt"
	"io"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// RuleMetadata describes a registered cop for structured report formats such as SARIF.
type RuleMetadata struct {
	Name        string
	Department  string
	Description string
	Severity    cop.Severity
}

// Report holds the complete output of a GoRobocop inspection run.
type Report struct {
	ToolVersion    string
	FilesInspected int
	CorrectedCount int
	Offenses       []cop.Offense
	Sources        map[string][]string
	Rules          []RuleMetadata
}

// AutocorrectableCount returns how many reported offenses carry safe autocorrect edits.
func (r Report) AutocorrectableCount() int {
	count := 0
	for _, off := range r.Offenses {
		if off.Autocorrectable() {
			count++
		}
	}
	return count
}

// Formatter writes a formatted Report to w.
type Formatter interface {
	Format(w io.Writer, report Report) error
}

// New creates a Formatter for the requested format name ("text", "json", or "sarif").
func New(formatName string) (Formatter, error) {
	switch formatName {
	case "", "text":
		return NewText(), nil
	case "json":
		return NewJSON(), nil
	case "sarif":
		return NewSARIF(), nil
	default:
		return nil, fmt.Errorf("unsupported format %q (valid: text, json, sarif)", formatName)
	}
}
