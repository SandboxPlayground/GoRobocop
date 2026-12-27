package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cli"
	"github.com/SandboxPlayground/GoRobocop/internal/config"
)

func TestCLIListCopsAndVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := cli.RunInDir([]string{"--list-cops"}, t.TempDir(), &out, &errBuf)
	if code != cli.ExitClean {
		t.Fatalf("--list-cops exit=%d stderr=%q", code, errBuf.String())
	}
	for _, want := range []string{
		"Lint:",
		"Style:",
		"Metrics:",
		"Naming:",
		"Style/AnyInterface",
		"[autocorrect]",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("--list-cops output missing %q", want)
		}
	}

	out.Reset()
	code = cli.RunInDir([]string{"--version"}, t.TempDir(), &out, &errBuf)
	if code != cli.ExitClean || !strings.Contains(out.String(), cli.Version) {
		t.Errorf("--version exit=%d out=%q", code, out.String())
	}
}

func TestCLIInit(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer

	code := cli.RunInDir([]string{"--init"}, dir, &out, &errBuf)
	if code != cli.ExitClean {
		t.Fatalf("--init exit=%d stderr=%q", code, errBuf.String())
	}

	cfgPath := filepath.Join(dir, config.DefaultFilename)
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected %s to be created: %v", cfgPath, err)
	}

	// Second --init must refuse to overwrite existing config.
	code = cli.RunInDir([]string{"--init"}, dir, &out, &errBuf)
	if code != cli.ExitError {
		t.Errorf("second --init exit=%d, want %d", code, cli.ExitError)
	}
}

func TestCLIExitCodesFormatsAndAutocorrect(t *testing.T) {
	dir := t.TempDir()
	samplePath := filepath.Join(dir, "sample.go")
	src := "package sample\n\n// Val holds data.\nvar Val interface{}\n"
	if err := os.WriteFile(samplePath, []byte(src), 0o644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}

	t.Run("detects offense with exit code 1 in json format", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := cli.RunInDir([]string{"--format", "json", "."}, dir, &out, &errBuf)
		if code != cli.ExitOffenses {
			t.Fatalf("exit=%d, want %d; stderr=%q", code, cli.ExitOffenses, errBuf.String())
		}
		var payload map[string]any
		if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
			t.Fatalf("invalid json output: %v", err)
		}
	})

	t.Run("sarif format outputs valid sarif", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := cli.RunInDir([]string{"-f", "sarif", "."}, dir, &out, &errBuf)
		if code != cli.ExitOffenses {
			t.Fatalf("exit=%d, want %d", code, cli.ExitOffenses)
		}
		if !strings.Contains(out.String(), `"version": "2.1.0"`) {
			t.Errorf("expected SARIF 2.1.0 output, got:\n%s", out.String())
		}
	})

	t.Run("autocorrect fixes offense and exits 0", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := cli.RunInDir([]string{"-a", "."}, dir, &out, &errBuf)
		if code != cli.ExitClean {
			t.Fatalf("exit=%d, want %d; out=%q stderr=%q", code, cli.ExitClean, out.String(), errBuf.String())
		}
		if !strings.Contains(out.String(), "1 offense corrected") {
			t.Errorf("expected correction summary, got %q", out.String())
		}
	})

	t.Run("invalid flag returns exit code 2", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := cli.RunInDir([]string{"--not-a-flag"}, dir, &out, &errBuf)
		if code != cli.ExitError {
			t.Errorf("exit=%d, want %d", code, cli.ExitError)
		}
	})

	t.Run("missing config file returns exit code 2", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		code := cli.RunInDir([]string{"--config", "missing.yml"}, dir, &out, &errBuf)
		if code != cli.ExitError {
			t.Errorf("exit=%d, want %d", code, cli.ExitError)
		}
	})
}
