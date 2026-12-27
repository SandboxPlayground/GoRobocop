package style_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

func TestRedundantElse(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "else after return",
			src:       "package p\nfunc f(ok bool) int { if ok { return 1 } else { return 2 } }\n",
			wantCount: 1,
		},
		{
			name:      "else after continue in loop",
			src:       "package p\nfunc f(xs []int) { for _, x := range xs { if x == 0 { continue } else { println(x) } } }\n",
			wantCount: 1,
		},
		{
			name:      "else after break in loop",
			src:       "package p\nfunc f(xs []int) { for _, x := range xs { if x == 0 { break } else { println(x) } } }\n",
			wantCount: 1,
		},
		{
			name:      "else after goto",
			src:       "package p\nfunc f(ok bool) { if ok { goto end } else { println(1) }\nend:\n}\n",
			wantCount: 1,
		},
		{
			name:      "else-if chain where first branch does not exit is NOT redundant",
			src:       "package p\nfunc f(a, b bool) { if a { println(1) } else if b { return } else { println(2) } }\n",
			wantCount: 0,
		},
		{
			name:      "else referencing variable scoped by if init is NOT redundant",
			src:       "package p\nfunc f(get func() int) int { if v := get(); v == 0 { return -1 } else { return v * 2 } }\n",
			wantCount: 0,
		},
		{
			name:      "else NOT referencing variable scoped by if init IS redundant",
			src:       "package p\nfunc f(get func() int) int { if v := get(); v == 0 { return -1 } else { return 42 } }\n",
			wantCount: 1,
		},
		{
			name:      "normal if without exit",
			src:       "package p\nfunc f(ok bool) int { x := 0; if ok { x = 1 } else { x = 2 }; return x }\n",
			wantCount: 0,
		},
		{
			name: "inline disable suppresses offense",
			src: "package p\nfunc f(ok bool) int {\n\tif ok {\n\t\treturn 1\n" +
				"\t} else { // gorobocop:disable Style/RedundantElse\n\t\treturn 2\n\t}\n}\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, style.NewRedundantElse(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
