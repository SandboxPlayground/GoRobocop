// Package runner discovers Go source files, executes enabled Cops, applies safe
// autocorrections, and returns deterministically sorted inspection results.
package runner

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/SandboxPlayground/GoRobocop/internal/config"
	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

const maxAutocorrectPasses = 5

// Options configures a Runner inspection execution.
type Options struct {
	Paths       []string
	WorkDir     string
	Config      *config.Config
	Only        []string
	Except      []string
	Autocorrect bool
}

// Result holds the aggregated output of running GoRobocop over target paths.
type Result struct {
	FilesInspected int
	CorrectedCount int
	Offenses       []cop.Offense
	Sources        map[string][]string
	ActiveCops     []cop.Cop
}

// Runner orchestrates Go file discovery, inspection, and safe autocorrection.
type Runner struct {
	registry *cop.Registry
}

// New creates a Runner backed by the given cop.Registry.
func New(registry *cop.Registry) *Runner {
	return &Runner{registry: registry}
}

// Run discovers Go files under opts.Paths, runs selected cops, optionally applies
// safe autocorrections, and returns a deterministic Result.
func (r *Runner) Run(opts Options) (*Result, error) {
	cfg := opts.Config
	if cfg == nil {
		cfg = config.Default()
	}

	activeCops, err := r.selectCops(cfg, opts.Only, opts.Except)
	if err != nil {
		return nil, err
	}

	files, err := discoverFiles(opts.Paths, opts.WorkDir, cfg)
	if err != nil {
		return nil, err
	}

	res := &Result{
		Sources:    make(map[string][]string),
		ActiveCops: activeCops,
	}

	for _, f := range files {
		fileOffenses, lines, corrected, skipped, err := inspectFile(f, activeCops, opts.Autocorrect)
		if err != nil {
			return nil, err
		}
		if skipped {
			continue
		}
		res.FilesInspected++
		res.CorrectedCount += corrected
		if len(fileOffenses) > 0 {
			res.Offenses = append(res.Offenses, fileOffenses...)
			res.Sources[f.displayPath] = lines
		}
	}

	sortOffenses(res.Offenses)
	return res, nil
}

// IsGeneratedFile reports whether src contains Go's standard generated-file header marker.
func IsGeneratedFile(src []byte) bool {
	if !bytes.Contains(src, []byte("DO NOT EDIT.")) {
		return false
	}
	for _, rawLine := range bytes.Split(src, []byte("\n")) {
		line := strings.TrimSuffix(string(rawLine), "\r")
		if strings.HasPrefix(line, "// Code generated ") && strings.HasSuffix(line, " DO NOT EDIT.") {
			return true
		}
	}
	return false
}

func (r *Runner) selectCops(cfg *config.Config, only, except []string) ([]cop.Cop, error) {
	if err := r.validateConfigAndSelectors(cfg, only, except); err != nil {
		return nil, err
	}

	var active []cop.Cop
	for _, c := range r.registry.All() {
		rule, hasRule := cfg.Cops[c.Name()]
		if !isCopEnabled(c, rule, hasRule, only, except) {
			continue
		}
		if hasRule && len(rule.Options) > 0 {
			if err := configureCop(c, rule.Options); err != nil {
				return nil, err
			}
		}
		active = append(active, c)
	}
	return active, nil
}

func (r *Runner) validateConfigAndSelectors(cfg *config.Config, only, except []string) error {
	for copName := range cfg.Cops {
		if _, ok := r.registry.Get(copName); !ok {
			return fmt.Errorf("unknown cop %q in configuration", copName)
		}
	}
	if err := r.validateSelectors(only, "--only"); err != nil {
		return err
	}
	return r.validateSelectors(except, "--except")
}

func isCopEnabled(c cop.Cop, rule config.Rule, hasRule bool, only, except []string) bool {
	enabled := c.DefaultEnabled()
	if hasRule && rule.Enabled != nil {
		enabled = *rule.Enabled
	}
	if len(only) > 0 {
		enabled = matchesAnySelector(c, only)
	}
	if len(except) > 0 && matchesAnySelector(c, except) {
		return false
	}
	return enabled
}

func configureCop(c cop.Cop, options map[string]any) error {
	configurable, ok := c.(cop.Configurable)
	if !ok {
		return fmt.Errorf("cop %q does not accept configuration options", c.Name())
	}
	if err := configurable.Configure(options); err != nil {
		return fmt.Errorf("configure %s: %w", c.Name(), err)
	}
	return nil
}

func (r *Runner) validateSelectors(selectors []string, flagName string) error {
	for _, sel := range selectors {
		if _, ok := r.registry.Get(sel); ok {
			continue
		}
		if r.registry.HasDepartment(sel) {
			continue
		}
		return fmt.Errorf("unknown cop or department %q in %s", sel, flagName)
	}
	return nil
}

func matchesAnySelector(c cop.Cop, selectors []string) bool {
	for _, sel := range selectors {
		if sel == c.Name() || sel == c.Department() {
			return true
		}
	}
	return false
}

type targetFile struct {
	absPath     string
	displayPath string
}

func discoverFiles(paths []string, workDir string, cfg *config.Config) ([]targetFile, error) {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	if workDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("resolve working directory: %w", err)
		}
		workDir = wd
	}

	seen := make(map[string]bool)
	var files []targetFile

	for _, raw := range paths {
		cleaned := stripGoWildcard(raw)
		resolved := cleaned
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(workDir, resolved)
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return nil, fmt.Errorf("stat %q: %w", raw, err)
		}

		if !info.IsDir() {
			addFileIfEligible(&files, seen, resolved, workDir, cfg)
			continue
		}

		if err := walkGoFiles(&files, seen, resolved, workDir, cfg); err != nil {
			return nil, err
		}
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].displayPath < files[j].displayPath
	})
	return files, nil
}

func walkGoFiles(
	files *[]targetFile,
	seen map[string]bool,
	root, workDir string,
	cfg *config.Config,
) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && shouldSkipDir(d.Name(), toDisplayPath(p, workDir), cfg) {
				return filepath.SkipDir
			}
			return nil
		}
		addFileIfEligible(files, seen, p, workDir, cfg)
		return nil
	})
}

func addFileIfEligible(
	files *[]targetFile,
	seen map[string]bool,
	absPath, workDir string,
	cfg *config.Config,
) {
	if !strings.HasSuffix(absPath, ".go") {
		return
	}
	cleanAbs := filepath.Clean(absPath)
	if seen[cleanAbs] {
		return
	}
	display := toDisplayPath(cleanAbs, workDir)
	if cfg.IsExcluded(display) {
		return
	}
	seen[cleanAbs] = true
	*files = append(*files, targetFile{absPath: cleanAbs, displayPath: display})
}

func stripGoWildcard(p string) string {
	switch {
	case p == "..." || p == "./...":
		return "."
	case strings.HasSuffix(p, "/..."):
		return strings.TrimSuffix(p, "/...")
	case strings.HasSuffix(p, string(filepath.Separator)+"..."):
		return strings.TrimSuffix(p, string(filepath.Separator)+"...")
	default:
		return p
	}
}

func shouldSkipDir(name, relPath string, cfg *config.Config) bool {
	switch name {
	case ".git", "vendor", "testdata", "node_modules":
		return true
	}
	return cfg.IsExcluded(relPath) || cfg.IsExcluded(relPath+"/")
}

func toDisplayPath(absPath, workDir string) string {
	if rel, err := filepath.Rel(workDir, absPath); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(absPath)
}

func inspectFile(
	f targetFile,
	cops []cop.Cop,
	autocorrect bool,
) ([]cop.Offense, []string, int, bool, error) {
	info, err := os.Stat(f.absPath)
	if err != nil {
		return nil, nil, 0, false, fmt.Errorf("stat %s: %w", f.displayPath, err)
	}
	src, err := os.ReadFile(f.absPath)
	if err != nil {
		return nil, nil, 0, false, fmt.Errorf("read %s: %w", f.displayPath, err)
	}
	if IsGeneratedFile(src) {
		return nil, nil, 0, true, nil
	}

	if !autocorrect {
		offenses, lines, err := checkSource(f.displayPath, src, cops)
		return offenses, lines, 0, false, err
	}

	current := src
	totalCorrected := 0
	for range maxAutocorrectPasses {
		offenses, _, err := checkSource(f.displayPath, current, cops)
		if err != nil {
			return nil, nil, 0, false, err
		}
		updated, applied, err := cop.ApplyOffenses(current, offenses)
		if err != nil {
			return nil, nil, 0, false, fmt.Errorf("autocorrect %s: %w", f.displayPath, err)
		}
		if applied == 0 {
			break
		}
		current = updated
		totalCorrected += applied
	}

	if totalCorrected > 0 && !bytes.Equal(current, src) {
		if err := os.WriteFile(f.absPath, current, info.Mode().Perm()); err != nil {
			return nil, nil, 0, false, fmt.Errorf("write %s: %w", f.displayPath, err)
		}
	}

	remaining, lines, err := checkSource(f.displayPath, current, cops)
	return remaining, lines, totalCorrected, false, err
}

func checkSource(displayPath string, src []byte, cops []cop.Cop) ([]cop.Offense, []string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, displayPath, src, parser.ParseComments)
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", displayPath, err)
	}

	ctx := cop.NewContext(displayPath, fset, file, src)
	var offenses []cop.Offense
	for _, c := range cops {
		for _, off := range c.Check(ctx) {
			if ctx.Directives.IsDisabled(off.CopName, off.Line) {
				continue
			}
			offenses = append(offenses, off)
		}
	}
	return offenses, ctx.Lines, nil
}

func sortOffenses(offenses []cop.Offense) {
	sort.Slice(offenses, func(i, j int) bool {
		a, b := offenses[i], offenses[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.CopName != b.CopName {
			return a.CopName < b.CopName
		}
		return a.Message < b.Message
	})
}
