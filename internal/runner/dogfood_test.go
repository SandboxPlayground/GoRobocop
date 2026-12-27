package runner_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/catalog"
	"github.com/SandboxPlayground/GoRobocop/internal/config"
	"github.com/SandboxPlayground/GoRobocop/internal/runner"
)

func TestSelfDogfoodZeroOffenses(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to determine repository root via runtime.Caller")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))

	reg, err := catalog.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	res, err := runner.New(reg).Run(runner.Options{
		Paths:   []string{"./..."},
		WorkDir: repoRoot,
		Config:  config.Default(),
	})
	if err != nil {
		t.Fatalf("self-dogfood run failed: %v", err)
	}
	if res.FilesInspected == 0 {
		t.Fatal("expected GoRobocop to inspect its own Go files")
	}
	if len(res.Offenses) != 0 {
		for _, off := range res.Offenses {
			t.Errorf("%s:%d:%d: %s: %s", off.File, off.Line, off.Column, off.CopName, off.Message)
		}
		t.Fatalf("self-dogfood found %d offense(s) across %d files; GoRobocop must pass its own checks cleanly",
			len(res.Offenses), res.FilesInspected)
	}
}
