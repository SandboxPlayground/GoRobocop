// Package metrics implements Metrics department cops that enforce configurable
// complexity and size limits on functions and source lines.
package metrics

import "github.com/SandboxPlayground/GoRobocop/internal/cop"

const department = "Metrics"

// All returns fresh instances of every Metrics department cop.
func All() []cop.Cop {
	return []cop.Cop{
		NewFunctionLength(),
		NewCyclomaticComplexity(),
		NewParameterCount(),
		NewLineLength(),
	}
}
