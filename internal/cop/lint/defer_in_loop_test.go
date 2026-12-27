package lint_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/lint"
)

func TestDeferInLoop(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "defer directly in for loop",
			src:       "package p\nfunc f() { for i := 0; i < 3; i++ { defer println(i) } }\n",
			wantCount: 1,
		},
		{
			name:      "defer inside if inside range loop",
			src:       "package p\nfunc f(xs []int) { for _, x := range xs { if x > 0 { defer println(x) } } }\n",
			wantCount: 1,
		},
		{
			name:      "defer inside closure in loop is safe",
			src:       "package p\nfunc f(xs []int) { for _, x := range xs { func() { defer println(x) }() } }\n",
			wantCount: 0,
		},
		{
			name: "defer inside nested loop inside closure is flagged",
			src: "package p\nfunc f(xs []int) {\n" +
				"\tfor range xs { func() { for _, x := range xs { defer println(x) } }() }\n}\n",
			wantCount: 1,
		},
		{
			name:      "defer outside loop is clean",
			src:       "package p\nfunc f() { defer println(1) }\n",
			wantCount: 0,
		},
		{
			name: "inline disable suppresses offense",
			src: "package p\nfunc f(xs []int) {\n\tfor _, x := range xs {\n" +
				"\t\tdefer println(x) // gorobocop:disable Lint/DeferInLoop\n\t}\n}\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, lint.NewDeferInLoop(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
