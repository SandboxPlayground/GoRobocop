// Package cli implements the GoRobocop command-line interface, flag parsing,
// subcommands (--init, --list-cops, --version), and exit code mapping.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SandboxPlayground/GoRobocop/internal/catalog"
	"github.com/SandboxPlayground/GoRobocop/internal/config"
	"github.com/SandboxPlayground/GoRobocop/internal/cop"
	"github.com/SandboxPlayground/GoRobocop/internal/formatter"
	"github.com/SandboxPlayground/GoRobocop/internal/runner"
)

// Version is the semantic version reported by --version and SARIF output.
const Version = "1.0.0"

// Exit codes returned by the GoRobocop CLI.
const (
	ExitClean    = 0
	ExitOffenses = 1
	ExitError    = 2
)

type parsedFlags struct {
	configPath  string
	format      string
	autocorrect bool
	only        string
	except      string
	listCops    bool
	initConfig  bool
	showVersion bool
	paths       []string
}

// Run executes the GoRobocop CLI in the current working directory.
func Run(args []string, stdout, stderr io.Writer) int {
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "gorobocop: resolve working directory: %v\n", err)
		return ExitError
	}
	return RunInDir(args, workDir, stdout, stderr)
}

// RunInDir executes the GoRobocop CLI with workDir as the base directory for
// config auto-discovery, --init, and relative paths.
func RunInDir(args []string, workDir string, stdout, stderr io.Writer) int {
	flags, exitCode, done := parseFlags(args, stderr)
	if done {
		return exitCode
	}

	if flags.showVersion {
		fmt.Fprintf(stdout, "gorobocop %s\n", Version)
		return ExitClean
	}

	if flags.initConfig {
		return handleInit(workDir, stdout, stderr)
	}

	reg, err := catalog.NewRegistry()
	if err != nil {
		fmt.Fprintf(stderr, "gorobocop: initialize registry: %v\n", err)
		return ExitError
	}

	if flags.listCops {
		printCopList(stdout, reg)
		return ExitClean
	}

	return executeInspection(flags, workDir, reg, stdout, stderr)
}

func parseFlags(args []string, stderr io.Writer) (parsedFlags, int, bool) {
	var pf parsedFlags
	fs := flag.NewFlagSet("gorobocop", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		printUsage(stderr)
	}

	fs.StringVar(&pf.configPath, "config", "", "path to .gorobocop.yml")
	fs.StringVar(&pf.configPath, "c", "", "path to .gorobocop.yml (shorthand)")
	fs.StringVar(&pf.format, "format", "text", "output format: text, json, sarif")
	fs.StringVar(&pf.format, "f", "text", "output format (shorthand)")
	fs.BoolVar(&pf.autocorrect, "autocorrect", false, "apply safe autocorrections")
	fs.BoolVar(&pf.autocorrect, "a", false, "apply safe autocorrections (shorthand)")
	fs.StringVar(&pf.only, "only", "", "comma-separated cops or departments to run")
	fs.StringVar(&pf.except, "except", "", "comma-separated cops or departments to skip")
	fs.BoolVar(&pf.listCops, "list-cops", false, "list all built-in cops grouped by department")
	fs.BoolVar(&pf.initConfig, "init", false, "write starter .gorobocop.yml in current directory")
	fs.BoolVar(&pf.showVersion, "version", false, "print GoRobocop version")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return pf, ExitClean, true
		}
		return pf, ExitError, true
	}
	pf.paths = fs.Args()
	return pf, ExitClean, false
}

func executeInspection(
	flags parsedFlags,
	workDir string,
	reg *cop.Registry,
	stdout, stderr io.Writer,
) int {
	fmtr, err := formatter.New(flags.format)
	if err != nil {
		fmt.Fprintf(stderr, "gorobocop: %v\n", err)
		return ExitError
	}

	cfg, err := loadConfig(flags.configPath, workDir)
	if err != nil {
		fmt.Fprintf(stderr, "gorobocop: %v\n", err)
		return ExitError
	}

	res, err := runner.New(reg).Run(runner.Options{
		Paths:       flags.paths,
		WorkDir:     workDir,
		Config:      cfg,
		Only:        splitCSV(flags.only),
		Except:      splitCSV(flags.except),
		Autocorrect: flags.autocorrect,
	})
	if err != nil {
		fmt.Fprintf(stderr, "gorobocop: %v\n", err)
		return ExitError
	}

	report := formatter.Report{
		ToolVersion:    Version,
		FilesInspected: res.FilesInspected,
		CorrectedCount: res.CorrectedCount,
		Offenses:       res.Offenses,
		Sources:        res.Sources,
		Rules:          buildRuleMetadata(res.ActiveCops),
	}

	if err := fmtr.Format(stdout, report); err != nil {
		fmt.Fprintf(stderr, "gorobocop: format output: %v\n", err)
		return ExitError
	}
	if len(res.Offenses) > 0 {
		return ExitOffenses
	}
	return ExitClean
}

func loadConfig(explicitPath, workDir string) (*config.Config, error) {
	if explicitPath != "" {
		resolved := explicitPath
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(workDir, resolved)
		}
		return config.Load(resolved)
	}
	if discovered, ok := config.Discover(workDir); ok {
		return config.Load(discovered)
	}
	return config.Default(), nil
}

func handleInit(workDir string, stdout, stderr io.Writer) int {
	target := filepath.Join(workDir, config.DefaultFilename)
	if _, err := os.Stat(target); err == nil {
		fmt.Fprintf(stderr, "gorobocop: %s already exists\n", config.DefaultFilename)
		return ExitError
	}
	if err := os.WriteFile(target, []byte(config.StarterYAML()), 0o644); err != nil {
		fmt.Fprintf(stderr, "gorobocop: write %s: %v\n", config.DefaultFilename, err)
		return ExitError
	}
	fmt.Fprintf(stdout, "Created %s\n", config.DefaultFilename)
	return ExitClean
}

func printCopList(w io.Writer, reg *cop.Registry) {
	for i, dept := range reg.Departments() {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%s:\n", dept)
		for _, c := range reg.ByDepartment(dept) {
			badge := ""
			if cop.IsAutocorrectable(c) {
				badge = " [autocorrect]"
			}
			fmt.Fprintf(w, "  %-30s %s%s\n", c.Name(), c.Description(), badge)
		}
	}
}

func buildRuleMetadata(cops []cop.Cop) []formatter.RuleMetadata {
	rules := make([]formatter.RuleMetadata, 0, len(cops))
	for _, c := range cops {
		sev := cop.SeverityConvention
		if c.Department() == "Lint" {
			sev = cop.SeverityWarning
		}
		rules = append(rules, formatter.RuleMetadata{
			Name:        c.Name(),
			Department:  c.Department(),
			Description: c.Description(),
			Severity:    sev,
		})
	}
	return rules
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: gorobocop [flags] [paths...]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -a, --autocorrect         Apply safe autocorrections in place")
	fmt.Fprintln(w, "  -c, --config <path>       Path to .gorobocop.yml configuration file")
	fmt.Fprintln(w, "  -f, --format <fmt>        Output format: text, json, sarif (default: text)")
	fmt.Fprintln(w, "      --only <list>         Comma-separated cops or departments to run")
	fmt.Fprintln(w, "      --except <list>       Comma-separated cops or departments to skip")
	fmt.Fprintln(w, "      --list-cops           List all available cops grouped by department")
	fmt.Fprintln(w, "      --init                Write a starter .gorobocop.yml in the current directory")
	fmt.Fprintln(w, "      --version             Print version information")
}
