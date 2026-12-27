package formatter

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// Text renders RuboCop-inspired human-readable inspection reports with source snippets and carets.
type Text struct{}

// NewText creates a new Text formatter.
func NewText() *Text { return &Text{} }

// Format writes the RuboCop-style text report and final summary line to w.
func (f *Text) Format(w io.Writer, report Report) error {
	for _, off := range report.Offenses {
		header := fmt.Sprintf(
			"%s:%d:%d: %s: %s: %s\n",
			off.File, off.Line, off.Column, off.Severity.Code(), off.CopName, off.Message,
		)
		if _, err := io.WriteString(w, header); err != nil {
			return err
		}

		if lineText, ok := sourceLine(report.Sources, off.File, off.Line); ok {
			caretLine := buildCaretLine(lineText, off)
			snippet := fmt.Sprintf("%s\n%s\n", lineText, caretLine)
			if _, err := io.WriteString(w, snippet); err != nil {
				return err
			}
		}
	}

	if len(report.Offenses) > 0 {
		if _, err := io.WriteString(w, "\n"); err != nil {
			return err
		}
	}

	_, err := io.WriteString(w, buildSummaryLine(report)+"\n")
	return err
}

func sourceLine(sources map[string][]string, file string, line int) (string, bool) {
	lines, ok := sources[file]
	if !ok || line < 1 || line > len(lines) {
		return "", false
	}
	return lines[line-1], true
}

func buildCaretLine(lineText string, off cop.Offense) string {
	colIdx := max(off.Column-1, 0)
	var prefix strings.Builder

	// Preserve tabs in the prefix so the caret aligns across any terminal tab width.
	runePos := 0
	for _, r := range lineText {
		if runePos >= colIdx {
			break
		}
		if r == '\t' {
			prefix.WriteByte('\t')
		} else {
			prefix.WriteByte(' ')
		}
		runePos++
	}
	for runePos < colIdx {
		prefix.WriteByte(' ')
		runePos++
	}

	width := 1
	if off.EndLine == off.Line && off.EndColumn > off.Column {
		width = off.EndColumn - off.Column
		lineLen := utf8.RuneCountInString(lineText)
		if remaining := lineLen - colIdx; remaining > 0 && width > remaining {
			width = remaining
		}
	}
	if width < 1 {
		width = 1
	}

	return prefix.String() + strings.Repeat("^", width)
}

func buildSummaryLine(report Report) string {
	filesLabel := pluralize(report.FilesInspected, "file", "files")
	offenseCount := len(report.Offenses)

	var summary string
	if offenseCount == 0 {
		summary = fmt.Sprintf("%s inspected, no offenses detected", filesLabel)
	} else {
		offensesLabel := pluralize(offenseCount, "offense", "offenses")
		summary = fmt.Sprintf("%s inspected, %s detected", filesLabel, offensesLabel)
		if autoCount := report.AutocorrectableCount(); autoCount > 0 {
			summary += fmt.Sprintf(" (%d autocorrectable)", autoCount)
		}
	}

	if report.CorrectedCount > 0 {
		summary += fmt.Sprintf(", %s corrected", pluralize(report.CorrectedCount, "offense", "offenses"))
	}
	return summary
}

func pluralize(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}
