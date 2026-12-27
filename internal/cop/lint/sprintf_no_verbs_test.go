package lint_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/lint"
)

func TestSprintfNoVerbs(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "plain string literal",
			src:       "package p\nimport \"fmt\"\nvar s = fmt.Sprintf(\"hello\")\n",
			wantCount: 1,
		},
		{
			name:      "aliased fmt import",
			src:       "package p\nimport f \"fmt\"\nvar s = f.Sprintf(`raw string`)\n",
			wantCount: 1,
		},
		{
			name:      "format verb present",
			src:       "package p\nimport \"fmt\"\nvar s = fmt.Sprintf(\"hello %s\", \"world\")\n",
			wantCount: 0,
		},
		{
			name:      "escaped percent sign is a verb",
			src:       "package p\nimport \"fmt\"\nvar s = fmt.Sprintf(\"100%%\")\n",
			wantCount: 0,
		},
		{
			name:      "non-fmt package named fmt is ignored",
			src:       "package p\nimport \"example.com/custom/fmt\"\nvar s = fmt.Sprintf(\"plain\")\n",
			wantCount: 0,
		},
		{
			name:      "non-literal argument is ignored",
			src:       "package p\nimport \"fmt\"\nfunc f(v string) string { return fmt.Sprintf(v) }\n",
			wantCount: 0,
		},
		{
			name:      "inline disable suppresses offense",
			src:       "package p\nimport \"fmt\"\nvar s = fmt.Sprintf(\"hello\") // gorobocop:disable Lint/SprintfNoVerbs\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, lint.NewSprintfNoVerbs(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}

func TestSprintfNoVerbsAutocorrect(t *testing.T) {
	before := `package p

import "fmt"

func msg() (string, string) {
	return fmt.Sprintf("plain text"), fmt.Sprintf(` + "`raw text`" + `)
}
`
	want := `package p

import "fmt"

func msg() (string, string) {
	return "plain text", ` + "`raw text`" + `
}
`
	got := coptest.Autocorrect(t, lint.NewSprintfNoVerbs(), "sample.go", before)
	if got != want {
		t.Errorf("autocorrect mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
