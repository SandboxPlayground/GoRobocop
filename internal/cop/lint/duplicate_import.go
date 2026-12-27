package lint

import (
	"fmt"
	"strconv"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// DuplicateImport detects import paths imported more than once in the same file.
type DuplicateImport struct{}

// NewDuplicateImport creates a Lint/DuplicateImport cop.
func NewDuplicateImport() *DuplicateImport { return &DuplicateImport{} }

// Name returns the fully qualified cop name.
func (c *DuplicateImport) Name() string { return "Lint/DuplicateImport" }

// Department returns the cop department name.
func (c *DuplicateImport) Department() string { return department }

// Description returns a short human-readable summary of the cop.
func (c *DuplicateImport) Description() string {
	return "Avoid importing the same package path more than once in a file"
}

// DefaultEnabled reports whether this cop is enabled by default.
func (c *DuplicateImport) DefaultEnabled() bool { return true }

// Check inspects ctx for duplicate import paths.
func (c *DuplicateImport) Check(ctx *cop.Context) []cop.Offense {
	var offenses []cop.Offense
	seen := make(map[string]int, len(ctx.File.Imports))

	for _, spec := range ctx.File.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		line := ctx.Position(spec.Pos()).Line
		if firstLine, exists := seen[importPath]; exists {
			msg := fmt.Sprintf("duplicate import %q (first imported on line %d)", importPath, firstLine)
			offenses = append(offenses, ctx.OffenseAtNode(spec, c, cop.SeverityWarning, msg))
			continue
		}
		seen[importPath] = line
	}

	return offenses
}
