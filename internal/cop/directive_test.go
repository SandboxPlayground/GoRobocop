package cop_test

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

func parseForDirectives(t *testing.T, src string) *cop.Directives {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	ctx := cop.NewContext("sample.go", fset, file, []byte(src))
	return ctx.Directives
}

func TestParseDirectivesInlineAndLineAbove(t *testing.T) {
	src := `package sample

var a interface{} // gorobocop:disable Style/AnyInterface
var b interface{}

// gorobocop:disable Style/AnyInterface, Naming/ExportedDoc -- legacy API
var C interface{}
var D interface{}
`
	dirs := parseForDirectives(t, src)

	tests := []struct {
		name string
		cop  string
		line int
		want bool
	}{
		{"same line disabled", "Style/AnyInterface", 3, true},
		{"same line other cop unaffected", "Naming/ExportedDoc", 3, false},
		{"next line unaffected by trailing comment", "Style/AnyInterface", 4, false},
		{"line above disables first cop", "Style/AnyInterface", 7, true},
		{"line above disables second cop", "Naming/ExportedDoc", 7, true},
		{"line above does not leak to line 8", "Style/AnyInterface", 8, false},
		{"line above does not leak second cop to line 8", "Naming/ExportedDoc", 8, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dirs.IsDisabled(tc.cop, tc.line); got != tc.want {
				t.Errorf("IsDisabled(%q, %d) = %v, want %v", tc.cop, tc.line, got, tc.want)
			}
		})
	}
}

func TestParseDirectivesStackedAndBlocks(t *testing.T) {
	src := `package sample

// gorobocop:disable Style/AnyInterface
// gorobocop:disable Naming/ExportedDoc
var Stacked interface{}
var AfterStacked interface{}

// gorobocop:disable Style/AnyInterface
var BlockOne interface{}
var BlockTwo interface{}
// gorobocop:enable Style/AnyInterface
var AfterBlock interface{}

// gorobocop:disable all
var AllOne interface{}
// gorobocop:enable Style/AnyInterface
var PartialReenabled interface{}
// gorobocop:enable all
var AfterAll interface{}
`
	dirs := parseForDirectives(t, src)

	tests := []struct {
		name string
		cop  string
		line int
		want bool
	}{
		{"stacked first cop", "Style/AnyInterface", 5, true},
		{"stacked second cop", "Naming/ExportedDoc", 5, true},
		{"after stacked first cop", "Style/AnyInterface", 6, false},
		{"after stacked second cop", "Naming/ExportedDoc", 6, false},
		{"inside block line 1", "Style/AnyInterface", 9, true},
		{"inside block line 2", "Style/AnyInterface", 10, true},
		{"inside block other cop active", "Naming/ExportedDoc", 9, false},
		{"after block re-enabled", "Style/AnyInterface", 12, false},
		{"inside disable all", "Lint/EmptyBranch", 15, true},
		{"inside disable all style", "Style/AnyInterface", 15, true},
		{"partial re-enable turns cop back on", "Style/AnyInterface", 17, false},
		{"partial re-enable keeps other cops off", "Lint/EmptyBranch", 17, true},
		{"enable all re-enables everything", "Lint/EmptyBranch", 19, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dirs.IsDisabled(tc.cop, tc.line); got != tc.want {
				t.Errorf("IsDisabled(%q, %d) = %v, want %v", tc.cop, tc.line, got, tc.want)
			}
		})
	}
}

func TestParseDirectivesDepartmentAndAllLineAbove(t *testing.T) {
	src := `package sample

// gorobocop:disable all
var Suppressed interface{}
var NotSuppressed interface{}

// gorobocop:disable Style
var DeptSuppressed interface{}
var DeptNotSuppressed interface{}
`
	dirs := parseForDirectives(t, src)

	if !dirs.IsDisabled("Style/AnyInterface", 4) {
		t.Error("expected line 4 to be disabled by disable all")
	}
	if dirs.IsDisabled("Style/AnyInterface", 5) {
		t.Error("expected line 5 not to be disabled")
	}
	if !dirs.IsDisabled("Style/AnyInterface", 8) {
		t.Error("expected line 8 to be disabled by department disable")
	}
	if dirs.IsDisabled("Lint/EmptyBranch", 8) {
		t.Error("expected Lint cop not to be disabled by Style directive")
	}
	if dirs.IsDisabled("Style/AnyInterface", 9) {
		t.Error("expected line 9 not to be disabled")
	}
}
