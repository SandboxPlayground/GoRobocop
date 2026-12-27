package metrics

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

const defaultMaxLineLength = 120

// LineLength checks that source lines do not exceed max_length runes.
type LineLength struct {
	maxLength int
}

// NewLineLength creates a Metrics/LineLength cop with the default threshold (120).
func NewLineLength() *LineLength {
	return &LineLength{maxLength: defaultMaxLineLength}
}

// Name returns the fully qualified cop name.
func (c *LineLength) Name() string { return "Metrics/LineLength" }

// Department returns the cop department name.
func (c *LineLength) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *LineLength) Description() string {
	return "Limit source line length (default max_length: 120)"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *LineLength) DefaultEnabled() bool { return true }

// Configure applies per-cop options (max_length).
func (c *LineLength) Configure(options map[string]any) error {
	if err := cop.RejectUnknownOptions(options, "max_length"); err != nil {
		return err
	}
	if val, ok, err := cop.ParseIntOption(options, "max_length", 1); err != nil {
		return err
	} else if ok {
		c.maxLength = val
	}
	return nil
}

// Check inspects ctx for lines exceeding maxLength runes.
func (c *LineLength) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	for i, line := range ctx.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//go:") {
			continue
		}
		length := utf8.RuneCountInString(line)
		if length <= c.maxLength {
			continue
		}

		lineNum := i + 1
		offenses = append(offenses, cop.Offense{
			CopName:   c.Name(),
			Severity:  cop.SeverityConvention,
			Message:   fmt.Sprintf("line is %d characters long (max %d)", length, c.maxLength),
			File:      ctx.Path,
			Line:      lineNum,
			Column:    c.maxLength + 1,
			EndLine:   lineNum,
			EndColumn: length + 1,
		})
	}

	return offenses
}
