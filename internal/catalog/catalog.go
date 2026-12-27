// Package catalog wires all built-in GoRobocop departments into fresh cop registries.
package catalog

import (
	"github.com/SandboxPlayground/GoRobocop/internal/cop"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/lint"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/metrics"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/naming"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

// NewRegistry returns a freshly instantiated cop.Registry containing all 16 built-in cops.
func NewRegistry() (*cop.Registry, error) {
	var all []cop.Cop
	all = append(all, lint.All()...)
	all = append(all, style.All()...)
	all = append(all, metrics.All()...)
	all = append(all, naming.All()...)
	return cop.NewRegistry(all...)
}
