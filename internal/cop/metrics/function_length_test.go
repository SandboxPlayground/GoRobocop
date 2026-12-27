package metrics_test

import (
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/metrics"
)

func buildBody(lines int) string {
	var b strings.Builder
	b.WriteString("package p\nfunc f() {\n")
	for range lines {
		b.WriteString("\t_ = 1\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func TestFunctionLength(t *testing.T) {
	tests := []struct {
		name      string
		options   map[string]any
		src       string
		wantCount int
	}{
		{
			name:      "exactly at default limit (60) passes",
			src:       buildBody(60),
			wantCount: 0,
		},
		{
			name:      "one line over default limit (61) flags",
			src:       buildBody(61),
			wantCount: 1,
		},
		{
			name:    "comments and blank lines do not count toward limit",
			options: map[string]any{"max_lines": 3},
			src: "package p\nfunc f() {\n\t// comment\n\n\t/* block\n\t   comment */\n" +
				"\t_ = 1\n\t_ = 2\n\t_ = 3\n}\n",
			wantCount: 0,
		},
		{
			name:      "configured threshold triggers",
			options:   map[string]any{"max_lines": 2},
			src:       buildBody(3),
			wantCount: 1,
		},
		{
			name:    "inline disable suppresses offense",
			options: map[string]any{"max_lines": 2},
			src: "package p\n// gorobocop:disable Metrics/FunctionLength\n" +
				"func f() {\n\t_ = 1\n\t_ = 2\n\t_ = 3\n}\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := metrics.NewFunctionLength()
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

func TestFunctionLengthInvalidConfig(t *testing.T) {
	c := metrics.NewFunctionLength()
	if err := c.Configure(map[string]any{"max_lines": 0}); err == nil {
		t.Error("expected error for max_lines=0")
	}
	if err := c.Configure(map[string]any{"unknown_opt": 1}); err == nil {
		t.Error("expected error for unknown option")
	}
}
