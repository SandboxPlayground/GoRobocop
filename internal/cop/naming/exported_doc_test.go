package naming_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/naming"
)

func TestExportedDoc(t *testing.T) {
	tests := []struct {
		name      string
		filename  string
		src       string
		wantCount int
	}{
		{"missing doc on func and type", "sample.go", "package p\ntype Foo struct{}\nfunc Bar() {}\n", 2},
		{"wrong prefix flagged", "sample.go", "package p\n// Returns greeting.\nfunc Greet() string { return \"hi\" }\n", 1},
		{"prefix collision Foobar fails", "sample.go", "package p\n// Foobar does work.\nfunc Foo() {}\n", 1},
		{
			"properly documented symbols pass",
			"sample.go",
			"package p\n// Foo represents a foo.\ntype Foo struct{}\n// Run executes Foo.\nfunc (Foo) Run() {}\n",
			0,
		},
		{
			"grouped const block with group doc passes",
			"sample.go",
			"package p\n// Modes define modes.\nconst (\n\tModeFast = 1\n\tModeSafe = 2\n)\n",
			0,
		},
		{
			"exported method on unexported type exempted",
			"sample.go",
			"package p\ntype hidden struct{}\nfunc (hidden) Error() string { return \"\" }\n",
			0,
		},
		{
			"test functions in _test.go exempted",
			"sample_test.go",
			"package p\nimport \"testing\"\nfunc TestWork(t *testing.T) {}\nfunc BenchmarkWork(b *testing.B) {}\n",
			0,
		},
		{
			"directive comment alone does not satisfy doc",
			"sample.go",
			"package p\n// gorobocop:disable Style/AnyInterface\nfunc Bad(x interface{}) {}\n",
			1,
		},
		{
			"inline disable suppresses offense",
			"sample.go",
			"package p\n// gorobocop:disable Naming/ExportedDoc\nfunc Undocumented() {}\n",
			0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, naming.NewExportedDoc(), tc.filename, tc.src)
			if len(got) != tc.wantCount {
				t.Errorf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
		})
	}
}
