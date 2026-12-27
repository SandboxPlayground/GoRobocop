// Package style implements Style department cops enforcing idiomatic Go style
// and providing safe autocorrections where behavior is guaranteed identical.
package style

import "github.com/SandboxPlayground/GoRobocop/internal/cop"

const department = "Style"

// All returns fresh instances of every Style department cop.
func All() []cop.Cop {
	return []cop.Cop{
		NewAnyInterface(),
		NewRedundantBoolCompare(),
		NewStringsReplaceAll(),
		NewRedundantElse(),
		NewErrorStringFormat(),
	}
}
