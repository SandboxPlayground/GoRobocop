package metrics_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/metrics"
)

func TestParameterCount(t *testing.T) {
	tests := []struct {
		name      string
		options   map[string]any
		src       string
		wantCount int
	}{
		{
			name:      "five parameters passes default",
			src:       "package p\nfunc f(a, b, c int, d, e string) {}\n",
			wantCount: 0,
		},
		{
			name:      "six grouped parameters flags",
			src:       "package p\nfunc f(a, b, c, d, e, g int) {}\n",
			wantCount: 1,
		},
		{
			name:      "unnamed parameters counted individually",
			src:       "package p\nfunc f(int, int, int, int, int, int) {}\n",
			wantCount: 1,
		},
		{
			name:      "method receiver does not count as parameter",
			src:       "package p\ntype S struct{}\nfunc (S) M(a, b, c, d, e int) {}\n",
			wantCount: 0,
		},
		{
			name:      "custom max_params respected",
			options:   map[string]any{"max_params": 2},
			src:       "package p\nfunc f(a, b, c int) {}\n",
			wantCount: 1,
		},
		{
			name: "inline disable suppresses offense",
			src: "package p\n// gorobocop:disable Metrics/ParameterCount\n" +
				"func f(a, b, c, d, e, g int) {}\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := metrics.NewParameterCount()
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
