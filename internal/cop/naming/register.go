// Package naming implements Naming department cops enforcing Go identifier,
// documentation, and package-stutter conventions.
package naming

import "github.com/SandboxPlayground/GoRobocop/internal/cop"

const department = "Naming"

// All returns fresh instances of every Naming department cop.
func All() []cop.Cop {
	return []cop.Cop{
		NewInitialisms(),
		NewExportedDoc(),
		NewPackageStutter(),
	}
}
