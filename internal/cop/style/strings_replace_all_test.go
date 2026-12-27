package style_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

func TestStringsReplaceAll(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "strings.Replace with -1",
			src:       "package p\nimport \"strings\"\nvar s = strings.Replace(\"a\", \"a\", \"b\", -1)\n",
			wantCount: 1,
		},
		{
			name:      "aliased strings import",
			src:       "package p\nimport str \"strings\"\nvar s = str.Replace(\"a\", \"a\", \"b\", -2)\n",
			wantCount: 1,
		},
		{
			name:      "positive count is valid",
			src:       "package p\nimport \"strings\"\nvar s = strings.Replace(\"a\", \"a\", \"b\", 1)\n",
			wantCount: 0,
		},
		{
			name:      "zero count is valid",
			src:       "package p\nimport \"strings\"\nvar s = strings.Replace(\"a\", \"a\", \"b\", 0)\n",
			wantCount: 0,
		},
		{
			name: "variable count is valid",
			src: "package p\nimport \"strings\"\n" +
				"func f(n int) string { return strings.Replace(\"a\", \"a\", \"b\", n) }\n",
			wantCount: 0,
		},
		{
			name:      "non-stdlib strings package ignored",
			src:       "package p\nimport \"example.com/custom/strings\"\nvar s = strings.Replace(\"a\", \"a\", \"b\", -1)\n",
			wantCount: 0,
		},
		{
			name: "inline disable suppresses offense",
			src: "package p\nimport \"strings\"\n" +
				"var s = strings.Replace(\"a\", \"a\", \"b\", -1) // gorobocop:disable Style/StringsReplaceAll\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, style.NewStringsReplaceAll(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}

func TestStringsReplaceAllAutocorrect(t *testing.T) {
	before := `package p

import str "strings"

func clean(s string) string {
	a := str.Replace(s, "foo", "bar", -1)
	b := str.Replace(
		a,
		"baz",
		"qux",
		-1,
	)
	return b
}
`
	want := `package p

import str "strings"

func clean(s string) string {
	a := str.ReplaceAll(s, "foo", "bar")
	b := str.ReplaceAll(
		a,
		"baz",
		"qux",
	)
	return b
}
`
	got := coptest.Autocorrect(t, style.NewStringsReplaceAll(), "sample.go", before)
	if got != want {
		t.Errorf("autocorrect mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
