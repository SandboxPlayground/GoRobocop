package lint

import (
	"go/ast"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// EmptyBranch detects empty if, else, for, range, and switch bodies.
type EmptyBranch struct {
	allowComments bool
}

// NewEmptyBranch creates a Lint/EmptyBranch cop with default settings.
func NewEmptyBranch() *EmptyBranch {
	return &EmptyBranch{allowComments: true}
}

// Name returns the fully qualified cop name.
func (c *EmptyBranch) Name() string { return "Lint/EmptyBranch" }

// Department returns the cop department name.
func (c *EmptyBranch) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *EmptyBranch) Description() string {
	return "Avoid empty if, else, for, range, or switch bodies"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *EmptyBranch) DefaultEnabled() bool { return true }

// Configure applies per-cop options (allow_comments).
func (c *EmptyBranch) Configure(options map[string]any) error {
	if err := cop.RejectUnknownOptions(options, "allow_comments"); err != nil {
		return err
	}
	if val, ok, err := cop.ParseBoolOption(options, "allow_comments"); err != nil {
		return err
	} else if ok {
		c.allowComments = val
	}
	return nil
}

// Check inspects ctx for empty control-flow bodies.
func (c *EmptyBranch) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense

	checkBlock := func(block *ast.BlockStmt, msg string) {
		if block == nil || len(block.List) > 0 {
			return
		}
		if c.allowComments && ctx.HasCommentBetween(block.Lbrace, block.Rbrace) {
			return
		}
		offenses = append(offenses, ctx.OffenseAtNode(block, c, cop.SeverityWarning, msg))
	}

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.IfStmt:
			checkBlock(stmt.Body, "empty if branch")
			if elseBlock, ok := stmt.Else.(*ast.BlockStmt); ok {
				checkBlock(elseBlock, "empty else branch")
			}
		case *ast.ForStmt:
			checkBlock(stmt.Body, "empty for loop body")
		case *ast.RangeStmt:
			checkBlock(stmt.Body, "empty range loop body")
		case *ast.SwitchStmt:
			checkBlock(stmt.Body, "empty switch statement")
		case *ast.TypeSwitchStmt:
			checkBlock(stmt.Body, "empty type switch statement")
		}
		return true
	})

	return offenses
}
