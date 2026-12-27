package metrics_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/metrics"
)

func TestCyclomaticComplexity(t *testing.T) {
	branchy := `package p

func decide(a, b, c bool, x int) int {
	if a && b || c {
		for range x {
			switch x {
			case 1:
				return 1
			case 2:
				return 2
			default:
				return 0
			}
		}
	}
	return 0
}
`
	// Base(1) + if(1) + &&(1) + ||(1) + range(1) + case1(1) + case2(1) = 7 (default adds 0)
	tests := []struct {
		name      string
		max       int
		src       string
		wantCount int
	}{
		{"at exact complexity 7 passes", 7, branchy, 0},
		{"over complexity 6 flags", 6, branchy, 1},
		{
			name: "inline disable suppresses offense",
			max:  2,
			src: "package p\n// gorobocop:disable Metrics/CyclomaticComplexity\n" +
				"func f(a, b bool) { if a && b { println(1) } }\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := metrics.NewCyclomaticComplexity()
			if err := c.Configure(map[string]any{"max_complexity": tc.max}); err != nil {
				t.Fatalf("Configure failed: %v", err)
			}
			got := coptest.Run(t, c, "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
