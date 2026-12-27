package style

import (
	"go/ast"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// AnyInterface detects empty interface{} types and suggests using the predeclared any alias.
type AnyInterface struct{}

// NewAnyInterface creates a Style/AnyInterface cop.
func NewAnyInterface() *AnyInterface { return &AnyInterface{} }

// Name returns the fully qualified cop name.
func (c *AnyInterface) Name() string { return "Style/AnyInterface" }

// Department returns the cop department name.
func (c *AnyInterface) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *AnyInterface) Description() string {
	return "Prefer 'any' over 'interface{}'"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *AnyInterface) DefaultEnabled() bool { return true }

// Autocorrectable reports that this cop emits safe TextEdits.
func (c *AnyInterface) Autocorrectable() bool { return true }

// Check inspects ctx for empty interface{} type expressions.
func (c *AnyInterface) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	skipIface := findAnyAliasTarget(ctx.File)

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		iface, ok := n.(*ast.InterfaceType)
		if !ok || iface == skipIface {
			return true
		}
		if iface.Methods != nil && len(iface.Methods.List) > 0 {
			return true
		}

		off := ctx.OffenseAtNode(iface, c, cop.SeverityConvention, "use 'any' instead of 'interface{}'")
		if !ctx.HasCommentBetween(iface.Pos(), iface.End()) {
			start := ctx.Offset(iface.Pos())
			end := ctx.Offset(iface.End())
			if start >= 0 && end > start {
				off.Edits = []cop.TextEdit{{Start: start, End: end, Replacement: "any"}}
			}
		}
		offenses = append(offenses, off)
		return true
	})

	return offenses
}

// findAnyAliasTarget avoids flagging `type any = interface{}` declarations.
func findAnyAliasTarget(file *ast.File) *ast.InterfaceType {
	var target *ast.InterfaceType
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok || spec.Name == nil || spec.Name.Name != "any" {
			return true
		}
		if iface, ok := spec.Type.(*ast.InterfaceType); ok {
			target = iface
		}
		return true
	})
	return target
}
