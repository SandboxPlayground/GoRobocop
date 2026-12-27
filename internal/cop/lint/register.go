// Package lint implements Lint department cops that catch likely bugs and
// suspicious constructs in Go code.
package lint

import "github.com/SandboxPlayground/GoRobocop/internal/cop"

const department = "Lint"

// All returns fresh instances of every Lint department cop.
func All() []cop.Cop {
	return []cop.Cop{
		NewEmptyBranch(),
		NewDeferInLoop(),
		NewSprintfNoVerbs(),
		NewDuplicateImport(),
	}
}
