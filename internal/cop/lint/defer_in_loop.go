package lint

import (
	"go/ast"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// DeferInLoop detects defer statements executed directly inside a for or range loop.
type DeferInLoop struct{}

// NewDeferInLoop creates a Lint/DeferInLoop cop.
func NewDeferInLoop() *DeferInLoop { return &DeferInLoop{} }

// Name returns the fully qualified cop name.
func (c *DeferInLoop) Name() string { return "Lint/DeferInLoop" }

// Department returns the cop department name.
func (c *DeferInLoop) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *DeferInLoop) Description() string {
	return "Avoid defer statements directly inside loops"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *DeferInLoop) DefaultEnabled() bool { return true }

// Check inspects ctx for defer statements inside for/range loops.
func (c *DeferInLoop) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	inLoopStack := []bool{false}

	ast.Inspect(ctx.File, func(n ast.Node) bool {
		if n == nil {
			inLoopStack = inLoopStack[:len(inLoopStack)-1]
			return false
		}

		inLoop := inLoopStack[len(inLoopStack)-1]
		nextInLoop := inLoop

		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			nextInLoop = true
		case *ast.FuncLit:
			// A closure establishes its own defer scope and runs per iteration.
			nextInLoop = false
		case *ast.DeferStmt:
			if inLoop {
				offenses = append(offenses, ctx.OffenseAtNode(
					n,
					c,
					cop.SeverityWarning,
					"avoid defer inside a loop; deferred calls run when the surrounding function returns",
				))
			}
		}

		inLoopStack = append(inLoopStack, nextInLoop)
		return true
	})

	return offenses
}
