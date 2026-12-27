package cop_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

type stubCop struct {
	name string
	dept string
}

func (s stubCop) Name() string                     { return s.name }
func (s stubCop) Department() string               { return s.dept }
func (s stubCop) Description() string              { return "stub" }
func (s stubCop) DefaultEnabled() bool             { return true }
func (s stubCop) Check(*cop.Context) []cop.Offense { return nil }

func TestRegistryLifecycle(t *testing.T) {
	reg, err := cop.NewRegistry(
		stubCop{name: "Style/B", dept: "Style"},
		stubCop{name: "Lint/A", dept: "Lint"},
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	if err := reg.Register(stubCop{name: "Lint/A", dept: "Lint"}); err == nil {
		t.Error("expected error on duplicate registration")
	}
	if err := reg.Register(nil); err == nil {
		t.Error("expected error on nil cop")
	}

	all := reg.All()
	if len(all) != 2 || all[0].Name() != "Lint/A" || all[1].Name() != "Style/B" {
		t.Errorf("unexpected sorted All(): %+v", all)
	}

	depts := reg.Departments()
	if len(depts) != 2 || depts[0] != "Lint" || depts[1] != "Style" {
		t.Errorf("unexpected sorted Departments(): %+v", depts)
	}

	if !reg.HasDepartment("Lint") || reg.HasDepartment("Unknown") {
		t.Error("HasDepartment returned unexpected result")
	}

	if _, ok := reg.Get("Style/B"); !ok {
		t.Error("expected Style/B to be found")
	}
}
