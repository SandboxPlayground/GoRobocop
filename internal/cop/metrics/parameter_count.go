package metrics

import (
	"fmt"
	"go/ast"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

const defaultMaxParams = 5

// ParameterCount checks that functions and methods accept at most max_params parameters.
type ParameterCount struct {
	maxParams int
}

// NewParameterCount creates a Metrics/ParameterCount cop with the default threshold (5).
func NewParameterCount() *ParameterCount {
	return &ParameterCount{maxParams: defaultMaxParams}
}

// Name returns the fully qualified cop name.
func (c *ParameterCount) Name() string { return "Metrics/ParameterCount" }

// Department returns the cop department name.
func (c *ParameterCount) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *ParameterCount) Description() string {
	return "Limit function parameter count (default max_params: 5)"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *ParameterCount) DefaultEnabled() bool { return true }

// Configure applies per-cop options (max_params).
func (c *ParameterCount) Configure(options map[string]any) error {
	if err := cop.RejectUnknownOptions(options, "max_params"); err != nil {
		return err
	}
	if val, ok, err := cop.ParseIntOption(options, "max_params", 0); err != nil {
		return err
	} else if ok {
		c.maxParams = val
	}
	return nil
}

// Check inspects ctx for functions with too many parameters.
func (c *ParameterCount) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	for _, decl := range ctx.File.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Type == nil || fn.Type.Params == nil {
			continue
		}

		count := countParameters(fn.Type.Params)
		if count <= c.maxParams {
			continue
		}

		msg := fmt.Sprintf("function %s has %d parameters (max %d)", fn.Name.Name, count, c.maxParams)
		offenses = append(offenses, ctx.NewOffense(fn.Pos(), fn.Type.Params.End(), c, cop.SeverityConvention, msg))
	}

	return offenses
}

func countParameters(params *ast.FieldList) int {
	total := 0
	for _, field := range params.List {
		if len(field.Names) == 0 {
			total++
		} else {
			total += len(field.Names)
		}
	}
	return total
}
