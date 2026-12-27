package lint

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// SprintfNoVerbs detects fmt.Sprintf calls on a single plain string literal without format verbs.
type SprintfNoVerbs struct{}

// NewSprintfNoVerbs creates a Lint/SprintfNoVerbs cop.
func NewSprintfNoVerbs() *SprintfNoVerbs { return &SprintfNoVerbs{} }

// Name returns the fully qualified cop name.
func (c *SprintfNoVerbs) Name() string { return "Lint/SprintfNoVerbs" }

// Department returns the cop department name.
func (c *SprintfNoVerbs) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *SprintfNoVerbs) Description() string {
	return "Replace fmt.Sprintf on a plain string literal with the literal itself"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *SprintfNoVerbs) DefaultEnabled() bool { return true }

// Autocorrectable reports that this cop emits safe TextEdits.
func (c *SprintfNoVerbs) Autocorrectable() bool { return true }

// Check inspects ctx for redundant fmt.Sprintf calls with no format verbs.
func (c *SprintfNoVerbs) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Sprintf" {
			return true
		}
		pkgIdent, ok := sel.X.(*ast.Ident)
		if !ok || ctx.ImportPath(pkgIdent.Name) != "fmt" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		unquoted, err := strconv.Unquote(lit.Value)
		if err != nil || strings.Contains(unquoted, "%") {
			return true
		}

		off := ctx.OffenseAtNode(
			call,
			c,
			cop.SeverityWarning,
			"redundant fmt.Sprintf with no format verbs; use the string literal directly",
		)
		start := ctx.Offset(call.Pos())
		end := ctx.Offset(call.End())
		if start >= 0 && end > start {
			off.Edits = []cop.TextEdit{{Start: start, End: end, Replacement: lit.Value}}
		}
		offenses = append(offenses, off)
		return true
	})

	return offenses
}
