package style_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

func TestRedundantBoolCompare(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "all four redundant forms",
			src:       "package p\nfunc f(x bool) bool { return (x == true) && (x == false) && (x != true) && (x != false) }\n",
			wantCount: 4,
		},
		{
			name:      "yoda comparisons",
			src:       "package p\nfunc f(x bool) bool { return (true == x) || (false == x) }\n",
			wantCount: 2,
		},
		{
			name:      "literal to literal skipped",
			src:       "package p\nvar x = true == false\n",
			wantCount: 0,
		},
		{
			name:      "normal boolean expression",
			src:       "package p\nfunc f(x, y bool) bool { return x && !y }\n",
			wantCount: 0,
		},
		{
			name:      "inline disable suppresses offense",
			src:       "package p\nfunc f(x bool) bool { return x == true } // gorobocop:disable Style/RedundantBoolCompare\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, style.NewRedundantBoolCompare(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}

func TestRedundantBoolCompareAutocorrect(t *testing.T) {
	before := `package p

func check(a, b bool, n int) bool {
	if a == true {
		return false != b
	}
	if a == false {
		return !b == false
	}
	if n < 5 == false {
		return true != b
	}
	return (a == true) == false
}
`
	want := `package p

func check(a, b bool, n int) bool {
	if a {
		return b
	}
	if !a {
		return b
	}
	if !(n < 5) {
		return !b
	}
	return !(a)
}
`
	got := coptest.Autocorrect(t, style.NewRedundantBoolCompare(), "sample.go", before)
	if got != want {
		t.Errorf("autocorrect mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
