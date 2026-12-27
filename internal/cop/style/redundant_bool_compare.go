package style

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// RedundantBoolCompare detects comparisons against boolean literals true or false.
type RedundantBoolCompare struct{}

// NewRedundantBoolCompare creates a Style/RedundantBoolCompare cop.
func NewRedundantBoolCompare() *RedundantBoolCompare { return &RedundantBoolCompare{} }

// Name returns the fully qualified cop name.
func (c *RedundantBoolCompare) Name() string { return "Style/RedundantBoolCompare" }

// Department returns the cop department name.
func (c *RedundantBoolCompare) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *RedundantBoolCompare) Description() string {
	return "Simplify redundant comparisons against true or false"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *RedundantBoolCompare) DefaultEnabled() bool { return true }

// Autocorrectable reports that this cop emits safe TextEdits.
func (c *RedundantBoolCompare) Autocorrectable() bool { return true }

// Check inspects ctx for redundant comparisons with true or false.
func (c *RedundantBoolCompare) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		bin, ok := n.(*ast.BinaryExpr)
		if !ok || (bin.Op != token.EQL && bin.Op != token.NEQ) {
			return true
		}

		xVal, xIsBool := boolLiteral(bin.X)
		yVal, yIsBool := boolLiteral(bin.Y)
		if xIsBool == yIsBool {
			// Neither side is a bool literal, or both sides are literals.
			return true
		}

		other := bin.X
		litVal := yVal
		if xIsBool {
			other = bin.Y
			litVal = xVal
		}

		negate := (bin.Op == token.EQL) != litVal
		replacement := formatSimplifiedBool(ctx, other, negate)
		if replacement == "" {
			return true
		}

		msg := fmt.Sprintf("redundant boolean comparison; simplify to %q", replacement)
		off := ctx.OffenseAtNode(bin, c, cop.SeverityConvention, msg)
		if !ctx.HasCommentBetween(bin.Pos(), bin.End()) {
			start := ctx.Offset(bin.Pos())
			end := ctx.Offset(bin.End())
			if start >= 0 && end > start {
				off.Edits = []cop.TextEdit{{Start: start, End: end, Replacement: replacement}}
			}
		}
		offenses = append(offenses, off)
		return true
	})

	return offenses
}

func boolLiteral(expr ast.Expr) (bool, bool) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false, false
	}
	switch ident.Name {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func formatSimplifiedBool(ctx *cop.Context, expr ast.Expr, negate bool) string {
	raw := ctx.SourceSlice(expr.Pos(), expr.End())
	if raw == "" {
		return ""
	}
	if !negate {
		return raw
	}
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.NOT {
		inner := ctx.SourceSlice(unary.X.Pos(), unary.X.End())
		if inner != "" && isAtomicBoolExpr(unary.X) {
			return inner
		}
	}
	if isAtomicBoolExpr(expr) {
		return "!" + raw
	}
	return "!(" + raw + ")"
}

func isAtomicBoolExpr(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.CallExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.ParenExpr:
		return true
	default:
		return false
	}
}
