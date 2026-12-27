package lint_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/lint"
)

func TestDuplicateImport(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{
			name:      "duplicate aliased import",
			src:       "package p\nimport (\n\t\"fmt\"\n\tf \"fmt\"\n)\nvar _ = fmt.Sprint\nvar _ = f.Sprint\n",
			wantCount: 1,
		},
		{
			name:      "duplicate across separate import blocks",
			src:       "package p\nimport \"fmt\"\nimport f \"fmt\"\nvar _ = fmt.Sprint\nvar _ = f.Sprint\n",
			wantCount: 1,
		},
		{
			name:      "unique imports are clean",
			src:       "package p\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\nvar _ = fmt.Sprint\nvar _ = strings.TrimSpace\n",
			wantCount: 0,
		},
		{
			name:      "inline disable suppresses offense",
			src:       "package p\nimport (\n\t\"fmt\"\n\tf \"fmt\" // gorobocop:disable Lint/DuplicateImport\n)\n",
			wantCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, lint.NewDuplicateImport(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
