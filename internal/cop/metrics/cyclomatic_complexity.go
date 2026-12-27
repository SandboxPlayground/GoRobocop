package metrics

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

const defaultMaxComplexity = 15

// CyclomaticComplexity checks that functions and methods do not exceed max_complexity.
type CyclomaticComplexity struct {
	maxComplexity int
}

// NewCyclomaticComplexity creates a Metrics/CyclomaticComplexity cop with default threshold (15).
func NewCyclomaticComplexity() *CyclomaticComplexity {
	return &CyclomaticComplexity{maxComplexity: defaultMaxComplexity}
}

// Name returns the fully qualified cop name.
func (c *CyclomaticComplexity) Name() string { return "Metrics/CyclomaticComplexity" }

// Department returns the cop department name.
func (c *CyclomaticComplexity) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *CyclomaticComplexity) Description() string {
	return "Limit function cyclomatic complexity (default max_complexity: 15)"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *CyclomaticComplexity) DefaultEnabled() bool { return true }

// Configure applies per-cop options (max_complexity).
func (c *CyclomaticComplexity) Configure(options map[string]any) error {
	if err := cop.RejectUnknownOptions(options, "max_complexity"); err != nil {
		return err
	}
	if val, ok, err := cop.ParseIntOption(options, "max_complexity", 1); err != nil {
		return err
	} else if ok {
		c.maxComplexity = val
	}
	return nil
}

// Check inspects ctx for functions exceeding maxComplexity.
func (c *CyclomaticComplexity) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	for _, decl := range ctx.File.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		complexity := calculateComplexity(fn.Body)
		if complexity <= c.maxComplexity {
			continue
		}

		msg := fmt.Sprintf("function %s has cyclomatic complexity %d (max %d)", fn.Name.Name, complexity, c.maxComplexity)
		offenses = append(offenses, ctx.NewOffense(fn.Pos(), fn.Name.End(), c, cop.SeverityConvention, msg))
	}

	return offenses
}

func calculateComplexity(body *ast.BlockStmt) int {
	complexity := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			complexity++
		case *ast.CaseClause:
			if node.List != nil {
				complexity++
			}
		case *ast.CommClause:
			if node.Comm != nil {
				complexity++
			}
		case *ast.BinaryExpr:
			if node.Op == token.LAND || node.Op == token.LOR {
				complexity++
			}
		}
		return true
	})
	return complexity
}
