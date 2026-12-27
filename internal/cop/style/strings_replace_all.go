package style

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// StringsReplaceAll detects strings.Replace calls with a negative count (e.g. -1)
// and suggests strings.ReplaceAll.
type StringsReplaceAll struct{}

// NewStringsReplaceAll creates a Style/StringsReplaceAll cop.
func NewStringsReplaceAll() *StringsReplaceAll { return &StringsReplaceAll{} }

// Name returns the fully qualified cop name.
func (c *StringsReplaceAll) Name() string { return "Style/StringsReplaceAll" }

// Department returns the cop department name.
func (c *StringsReplaceAll) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *StringsReplaceAll) Description() string {
	return "Prefer strings.ReplaceAll over strings.Replace with a negative count"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *StringsReplaceAll) DefaultEnabled() bool { return true }

// Autocorrectable reports that this cop emits safe TextEdits.
func (c *StringsReplaceAll) Autocorrectable() bool { return true }

// Check inspects ctx for strings.Replace(..., -1) calls.
func (c *StringsReplaceAll) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 4 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Replace" {
			return true
		}
		pkgIdent, ok := sel.X.(*ast.Ident)
		if !ok || ctx.ImportPath(pkgIdent.Name) != "strings" {
			return true
		}
		if !isNegativeIntLiteral(call.Args[3]) {
			return true
		}

		off := ctx.OffenseAtNode(
			call,
			c,
			cop.SeverityConvention,
			"use strings.ReplaceAll instead of strings.Replace with a negative limit",
		)
		if !ctx.HasCommentBetween(call.Args[2].End(), call.Args[3].End()) {
			selStart := ctx.Offset(sel.Sel.Pos())
			selEnd := ctx.Offset(sel.Sel.End())
			delStart := ctx.Offset(call.Args[2].End())
			delEnd := ctx.Offset(call.Args[3].End())
			if selStart >= 0 && selEnd > selStart && delStart >= selEnd && delEnd > delStart {
				off.Edits = []cop.TextEdit{
					{Start: selStart, End: selEnd, Replacement: "ReplaceAll"},
					{Start: delStart, End: delEnd, Replacement: ""},
				}
			}
		}
		offenses = append(offenses, off)
		return true
	})

	return offenses
}

func isNegativeIntLiteral(expr ast.Expr) bool {
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok || unary.Op != token.SUB {
		return false
	}
	lit, ok := unary.X.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return false
	}
	v, err := strconv.ParseInt(lit.Value, 0, 64)
	return err == nil && v > 0
}
