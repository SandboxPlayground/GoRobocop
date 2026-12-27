// Package coptest provides shared test helpers for testing individual Cops
// including inline directive filtering and golden autocorrect verification.
package coptest

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// Run parses src as filename, executes c, and returns non-suppressed offenses.
func Run(t *testing.T, c cop.Cop, filename, src string) []cop.Offense {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse test source %s: %v", filename, err)
	}

	ctx := cop.NewContext(filename, fset, file, []byte(src))
	raw := c.Check(ctx)
	var filtered []cop.Offense
	for _, off := range raw {
		if ctx.Directives.IsDisabled(off.CopName, off.Line) {
			continue
		}
		filtered = append(filtered, off)
	}
	return filtered
}

// Autocorrect runs c on src, applies all resulting edits across up to 5 passes,
// verifies the result parses cleanly as Go, and returns the resulting source.
func Autocorrect(t *testing.T, c cop.Cop, filename, src string) string {
	t.Helper()

	current := []byte(src)
	for range 5 {
		offenses := Run(t, c, filename, string(current))
		next, applied, err := cop.ApplyOffenses(current, offenses)
		if err != nil {
			t.Fatalf("ApplyOffenses failed: %v", err)
		}
		if applied == 0 {
			break
		}
		current = next
	}

	// Verify final result parses cleanly as valid Go.
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, filename, current, parser.ParseComments); err != nil {
		t.Fatalf("autocorrected source failed to parse: %v\nsource:\n%s", err, string(current))
	}
	return string(current)
}
