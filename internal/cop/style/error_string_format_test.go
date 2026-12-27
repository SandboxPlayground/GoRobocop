package style_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/style"
)

func TestErrorStringFormat(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
	}{
		{"capitalized errors.New", "package p\nimport \"errors\"\nvar e = errors.New(\"Something failed\")\n", 1},
		{"trailing period in fmt.Errorf", "package p\nimport \"fmt\"\nvar e = fmt.Errorf(\"failed: %s.\", \"db\")\n", 1},
		{"capitalized and bang", "package p\nimport \"errors\"\nvar e = errors.New(\"Fatal error!\")\n", 1},
		{"initialism allowed", "package p\nimport \"errors\"\nvar e = errors.New(\"URL must not be empty\")\n", 0},
		{"HTTP and JSON acronyms allowed", "package p\nimport \"fmt\"\nvar e = fmt.Errorf(\"HTTP %d: JSON err\", 500)\n", 0},
		{"CamelCase identifier allowed", "package p\nimport \"errors\"\nvar e = errors.New(\"GoRobocop missing\")\n", 0},
		{"proper noun Go allowed", "package p\nimport \"errors\"\nvar e = errors.New(\"Go toolchain not found\")\n", 0},
		{
			"lowercase with verb at end is clean",
			"package p\nimport \"fmt\"\nfunc f(err error) error { return fmt.Errorf(\"read failed: %w\", err) }\n",
			0,
		},
		{"multiline error skipped", "package p\nimport \"errors\"\nvar e = errors.New(\"Line one.\\nLine two.\")\n", 0},
		{
			"inline disable suppresses offense",
			"package p\nimport \"errors\"\nvar e = errors.New(\"Bad.\") // gorobocop:disable Style/ErrorStringFormat\n",
			0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, style.NewErrorStringFormat(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
