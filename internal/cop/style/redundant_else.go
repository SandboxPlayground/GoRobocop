package style

import (
	"go/ast"
	"go/token"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// RedundantElse detects unnecessary else blocks following an if branch that ends
// with return, break, continue, or goto.
type RedundantElse struct{}

// NewRedundantElse creates a Style/RedundantElse cop.
func NewRedundantElse() *RedundantElse { return &RedundantElse{} }

// Name returns the fully qualified cop name.
func (c *RedundantElse) Name() string { return "Style/RedundantElse" }

// Department returns the cop department name.
func (c *RedundantElse) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *RedundantElse) Description() string {
	return "Avoid unnecessary else branch when the if body ends with return, break, continue, or goto"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *RedundantElse) DefaultEnabled() bool { return true }

// Check inspects ctx for redundant else branches.
func (c *RedundantElse) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	elseIfChain := make(map[*ast.IfStmt]bool)

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		if nextIf, ok := ifStmt.Else.(*ast.IfStmt); ok {
			elseIfChain[nextIf] = true
			return true
		}
		if elseIfChain[ifStmt] {
			return true
		}
		elseBlock, ok := ifStmt.Else.(*ast.BlockStmt)
		if !ok || len(elseBlock.List) == 0 {
			return true
		}
		if !endsWithControlExit(ifStmt.Body) {
			return true
		}
		if initVarsUsedInBlock(ifStmt.Init, elseBlock) {
			return true
		}

		off := ctx.OffenseAtNode(
			elseBlock,
			c,
			cop.SeverityConvention,
			"redundant else branch; the preceding if block ends with a control-flow exit",
		)
		offenses = append(offenses, off)
		return true
	})

	return offenses
}

func endsWithControlExit(block *ast.BlockStmt) bool {
	if block == nil || len(block.List) == 0 {
		return false
	}
	switch stmt := block.List[len(block.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return stmt.Tok == token.BREAK || stmt.Tok == token.CONTINUE || stmt.Tok == token.GOTO
	default:
		return false
	}
}

func initVarsUsedInBlock(initStmt ast.Stmt, block *ast.BlockStmt) bool {
	assign, ok := initStmt.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return false
	}

	declared := make(map[string]bool, len(assign.Lhs))
	for _, lhs := range assign.Lhs {
		if ident, ok := lhs.(*ast.Ident); ok && ident.Name != "_" {
			declared[ident.Name] = true
		}
	}
	if len(declared) == 0 {
		return false
	}

	used := false
	ast.Inspect(block, func(n ast.Node) bool {
		if used {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			// Only inspect the receiver X; Sel is a field/method name, not a local variable.
			ast.Inspect(sel.X, func(inner ast.Node) bool {
				if id, ok := inner.(*ast.Ident); ok && declared[id.Name] {
					used = true
				}
				return !used
			})
			return false
		}
		if id, ok := n.(*ast.Ident); ok && declared[id.Name] {
			used = true
			return false
		}
		return true
	})

	return used
}
