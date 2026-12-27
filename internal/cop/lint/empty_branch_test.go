package lint_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/lint"
)

func TestEmptyBranch(t *testing.T) {
	tests := []struct {
		name      string
		options   map[string]any
		src       string
		wantCount int
	}{
		{"empty if branch", nil, "package p\nfunc f(ok bool) { if ok {} }\n", 1},
		{"empty else branch", nil, "package p\nfunc f(ok bool) { if ok { _ = ok } else {} }\n", 1},
		{"empty for and range bodies", nil, "package p\nfunc f(s []int) { for {} ; for range s {} }\n", 2},
		{"empty switch and type switch", nil, "package p\nfunc f(x any) { switch x {} ; switch x.(type) {} }\n", 2},
		{"comment-only allowed by default", nil, "package p\nfunc f(ok bool) { if ok { // intentional\n } }\n", 0},
		{
			"comment-only flagged when allow_comments is false",
			map[string]any{"allow_comments": false},
			"package p\nfunc f(ok bool) { if ok { // intentional\n } }\n",
			1,
		},
		{"switch empty case clause is valid", nil, "package p\nfunc f(x int) { switch x { case 1: default: _ = x } }\n", 0},
		{
			"inline disable suppresses offense",
			nil,
			"package p\nfunc f(ok bool) {\n\t// gorobocop:disable Lint/EmptyBranch\n\tif ok {}\n}\n",
			0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := lint.NewEmptyBranch()
			if tc.options != nil {
				if err := c.Configure(tc.options); err != nil {
					t.Fatalf("Configure failed: %v", err)
				}
			}
			got := coptest.Run(t, c, "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
