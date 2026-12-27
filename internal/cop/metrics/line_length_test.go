package metrics_test

import (
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/metrics"
)

func TestLineLength(t *testing.T) {
	exact40 := "package p\nvar x = \"" + strings.Repeat("a", 30) + "\"\n"
	over40 := "package p\nvar x = \"" + strings.Repeat("a", 35) + "\"\n"
	unicode40 := "package p\nvar x = \"" + strings.Repeat("é", 30) + "\"\n"
	directiveLong := "package p\n//go:generate " + strings.Repeat("x", 80) + "\n"
	suppressed := "package p\n// gorobocop:disable Metrics/LineLength\nvar x = \"" +
		strings.Repeat("a", 35) + "\"\n"

	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{"exact limit passes", exact40, 0},
		{"over limit flags", over40, 1},
		{"unicode runes counted accurately", unicode40, 0},
		{"go compiler directive exempted", directiveLong, 0},
		{"inline disable suppresses offense", suppressed, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := metrics.NewLineLength()
			if err := c.Configure(map[string]any{"max_length": 40}); err != nil {
				t.Fatalf("Configure failed: %v", err)
			}
			got := coptest.Run(t, c, "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
