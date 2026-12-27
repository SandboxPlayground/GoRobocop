package catalog_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/catalog"
	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

func TestNewRegistryContainsAllSixteenCops(t *testing.T) {
	reg, err := catalog.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	if got := len(reg.All()); got != 16 {
		t.Fatalf("registered %d cops, want 16", got)
	}

	autoCount := 0
	for _, c := range reg.All() {
		if cop.IsAutocorrectable(c) {
			autoCount++
		}
	}
	if autoCount != 4 {
		t.Errorf("autocorrectable cop count = %d, want 4", autoCount)
	}
}
