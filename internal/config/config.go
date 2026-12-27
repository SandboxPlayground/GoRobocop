// Package config handles loading, discovery, starter generation, and glob
// exclusion matching for .gorobocop.yml configuration files.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultFilename is the configuration file auto-discovered in the working directory.
const DefaultFilename = ".gorobocop.yml"

// Rule defines per-cop enablement and cop-specific options in .gorobocop.yml.
type Rule struct {
	Enabled *bool          `yaml:"enabled,omitempty"`
	Options map[string]any `yaml:",inline"`
}

// Config represents the parsed contents of a .gorobocop.yml file.
type Config struct {
	Exclude []string        `yaml:"exclude"`
	Cops    map[string]Rule `yaml:"cops"`
}

// Default returns an empty Config that uses every cop's built-in defaults.
func Default() *Config {
	return &Config{
		Cops: make(map[string]Rule),
	}
}

// Discover checks workDir for .gorobocop.yml (or .gorobocop.yaml) and returns
// its path when present.
func Discover(workDir string) (string, bool) {
	for _, name := range []string{DefaultFilename, ".gorobocop.yaml"} {
		candidate := filepath.Join(workDir, name)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

// Load reads and parses a YAML configuration file from filePath.
func Load(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", filePath, err)
	}
	return Parse(data)
}

// Parse decodes YAML bytes into a validated Config.
func Parse(data []byte) (*Config, error) {
	cfg := Default()
	if len(bytes.TrimSpace(data)) == 0 {
		return cfg, nil
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return cfg, nil
		}
		return nil, fmt.Errorf("parse config YAML: %w", err)
	}
	if cfg.Cops == nil {
		cfg.Cops = make(map[string]Rule)
	}
	for _, pattern := range cfg.Exclude {
		if err := validateGlob(pattern); err != nil {
			return nil, fmt.Errorf("invalid exclude pattern %q: %w", pattern, err)
		}
	}
	return cfg, nil
}

// IsExcluded reports whether relPath matches any exclude glob in cfg.
func (c *Config) IsExcluded(relPath string) bool {
	if c == nil || len(c.Exclude) == 0 {
		return false
	}
	normalized := normalizeRelPath(relPath)
	for _, pattern := range c.Exclude {
		if MatchGlob(pattern, normalized) {
			return true
		}
	}
	return false
}

// MatchGlob reports whether relPath matches pattern, supporting *, ?, and ** segments.
func MatchGlob(pattern, relPath string) bool {
	pat := normalizeRelPath(pattern)
	target := normalizeRelPath(relPath)
	if pat == "" {
		return false
	}
	return matchSegments(strings.Split(pat, "/"), strings.Split(target, "/"))
}

// StarterYAML returns a clean, commented starter .gorobocop.yml configuration.
func StarterYAML() string {
	return `# GoRobocop configuration (.gorobocop.yml)
# Run 'gorobocop --list-cops' to see all available cops.

exclude:
  - "**/*_gen.go"
  - "**/*.pb.go"

cops:
  Lint/EmptyBranch:
    enabled: true
    allow_comments: true

  Metrics/FunctionLength:
    enabled: true
    max_lines: 60

  Metrics/CyclomaticComplexity:
    enabled: true
    max_complexity: 15

  Metrics/ParameterCount:
    enabled: true
    max_params: 5

  Metrics/LineLength:
    enabled: true
    max_length: 120
`
}

func normalizeRelPath(p string) string {
	cleaned := filepath.ToSlash(p)
	cleaned = strings.TrimPrefix(cleaned, "./")
	cleaned = strings.TrimSuffix(cleaned, "/")
	return cleaned
}

func validateGlob(pattern string) error {
	for _, seg := range strings.Split(normalizeRelPath(pattern), "/") {
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return err
		}
	}
	return nil
}

func matchSegments(patSegs, pathSegs []string) bool {
	if len(patSegs) == 0 {
		return len(pathSegs) == 0
	}
	if patSegs[0] == "**" {
		if matchSegments(patSegs[1:], pathSegs) {
			return true
		}
		return len(pathSegs) > 0 && matchSegments(patSegs, pathSegs[1:])
	}
	if len(pathSegs) == 0 {
		return false
	}
	matched, err := path.Match(patSegs[0], pathSegs[0])
	if err != nil || !matched {
		return false
	}
	return matchSegments(patSegs[1:], pathSegs[1:])
}
