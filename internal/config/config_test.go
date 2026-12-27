package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/config"
)

func TestParseConfigAndOptions(t *testing.T) {
	raw := `
exclude:
  - "mocks/**"
  - "**/*_gen.go"
cops:
  Style/AnyInterface:
    enabled: false
  Metrics/FunctionLength:
    enabled: true
    max_lines: 80
`
	cfg, err := config.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cfg.Exclude) != 2 {
		t.Fatalf("got %d excludes, want 2", len(cfg.Exclude))
	}

	anyRule, ok := cfg.Cops["Style/AnyInterface"]
	if !ok || anyRule.Enabled == nil || *anyRule.Enabled {
		t.Errorf("expected Style/AnyInterface enabled=false, got %+v", anyRule)
	}

	fnRule, ok := cfg.Cops["Metrics/FunctionLength"]
	if !ok || fnRule.Enabled == nil || !*fnRule.Enabled {
		t.Errorf("expected Metrics/FunctionLength enabled=true, got %+v", fnRule)
	}
	if got := fnRule.Options["max_lines"]; got != 80 {
		t.Errorf("max_lines = %v, want 80", got)
	}
}

func TestParseRejectsUnknownTopLevelFieldAndBadGlob(t *testing.T) {
	if _, err := config.Parse([]byte("unknown_key: true\n")); err == nil {
		t.Error("expected error for unknown top-level field")
	}
	if _, err := config.Parse([]byte("exclude:\n  - \"[unclosed\"\n")); err == nil {
		t.Error("expected error for malformed glob pattern")
	}
	if cfg, err := config.Parse([]byte("# comment only\n")); err != nil || cfg == nil {
		t.Errorf("expected empty comment-only config to parse cleanly, got err=%v", err)
	}
}

func TestStarterYAMLParsesCleanly(t *testing.T) {
	cfg, err := config.Parse([]byte(config.StarterYAML()))
	if err != nil {
		t.Fatalf("StarterYAML failed to parse: %v", err)
	}
	if len(cfg.Cops) == 0 {
		t.Error("expected StarterYAML to define default cop entries")
	}
}

func TestMatchGlob(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"mocks/**", "mocks/client.go", true},
		{"mocks/**", "mocks/sub/client.go", true},
		{"mocks/**", "internal/mocks/client.go", false},
		{"**/*_gen.go", "root_gen.go", true},
		{"**/*_gen.go", "a/b/c_gen.go", true},
		{"**/*_gen.go", "a/b/c.go", false},
		{"*.pb.go", "service.pb.go", true},
		{"*.pb.go", "proto/service.pb.go", false},
	}

	for _, tc := range tests {
		if got := config.MatchGlob(tc.pattern, tc.path); got != tc.want {
			t.Errorf("MatchGlob(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	if _, ok := config.Discover(dir); ok {
		t.Fatal("expected Discover to return false in empty dir")
	}

	cfgPath := filepath.Join(dir, config.DefaultFilename)
	if err := os.WriteFile(cfgPath, []byte(config.StarterYAML()), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	got, ok := config.Discover(dir)
	if !ok || got != cfgPath {
		t.Errorf("Discover = (%q, %v), want (%q, true)", got, ok, cfgPath)
	}
}
