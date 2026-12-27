package metrics

import (
	"fmt"
	"go/ast"
	"strings"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

const defaultMaxFunctionLines = 60

// FunctionLength checks that function and method bodies do not exceed max_lines
// non-blank, non-comment lines.
type FunctionLength struct {
	maxLines int
}

// NewFunctionLength creates a Metrics/FunctionLength cop with the default threshold (60).
func NewFunctionLength() *FunctionLength {
	return &FunctionLength{maxLines: defaultMaxFunctionLines}
}

// Name returns the fully qualified cop name.
func (c *FunctionLength) Name() string { return "Metrics/FunctionLength" }

// Department returns the cop department name.
func (c *FunctionLength) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *FunctionLength) Description() string {
	return "Limit function body length (default max_lines: 60)"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *FunctionLength) DefaultEnabled() bool { return true }

// Configure applies per-cop options (max_lines).
func (c *FunctionLength) Configure(options map[string]any) error {
	if err := cop.RejectUnknownOptions(options, "max_lines"); err != nil {
		return err
	}
	if val, ok, err := cop.ParseIntOption(options, "max_lines", 1); err != nil {
		return err
	} else if ok {
		c.maxLines = val
	}
	return nil
}

// Check inspects ctx for functions exceeding maxLines.
func (c *FunctionLength) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	for _, decl := range ctx.File.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		count := countBodyLines(ctx, fn.Body)
		if count <= c.maxLines {
			continue
		}

		msg := fmt.Sprintf("function %s has %d lines (max %d)", fn.Name.Name, count, c.maxLines)
		offenses = append(offenses, ctx.NewOffense(fn.Pos(), fn.Name.End(), c, cop.SeverityConvention, msg))
	}

	return offenses
}

func countBodyLines(ctx *cop.Context, body *ast.BlockStmt) int {
	startLine := ctx.Position(body.Lbrace).Line
	endLine := ctx.Position(body.Rbrace).Line
	if startLine == endLine {
		if len(body.List) > 0 {
			return 1
		}
		return 0
	}

	count := 0
	inBlockComment := false
	for lineNum := startLine + 1; lineNum < endLine; lineNum++ {
		trimmed := strings.TrimSpace(ctx.LineText(lineNum))
		if trimmed == "" {
			continue
		}
		if inBlockComment {
			if strings.Contains(trimmed, "*/") {
				inBlockComment = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, "/*") {
			if !strings.Contains(trimmed, "*/") {
				inBlockComment = true
			}
			continue
		}
		count++
	}
	return count
}
