package style_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

func TestAnyInterface(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "empty interface variable",
			src:       "package p\nvar x interface{}\n",
			wantCount: 1,
		},
		{
			name:      "map slice and parameter empty interfaces",
			src:       "package p\nfunc f(a map[string]interface{}, b []interface{}) interface{} { return nil }\n",
			wantCount: 3,
		},
		{
			name:      "non-empty interface is clean",
			src:       "package p\ntype R interface{ Read([]byte) (int, error) }\n",
			wantCount: 0,
		},
		{
			name:      "any alias definition itself is skipped",
			src:       "package p\ntype any = interface{}\n",
			wantCount: 0,
		},
		{
			name:      "already using any",
			src:       "package p\nvar x any\n",
			wantCount: 0,
		},
		{
			name:      "inline disable suppresses offense",
			src:       "package p\nvar x interface{} // gorobocop:disable Style/AnyInterface\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, style.NewAnyInterface(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}

func TestAnyInterfaceAutocorrect(t *testing.T) {
	before := `package p

func wrap(v interface{}) map[string]interface{} {
	return map[string]interface{}{"k": v}
}
`
	want := `package p

func wrap(v any) map[string]any {
	return map[string]any{"k": v}
}
`
	got := coptest.Autocorrect(t, style.NewAnyInterface(), "sample.go", before)
	if got != want {
		t.Errorf("autocorrect mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
