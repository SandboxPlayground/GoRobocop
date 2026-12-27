package formatter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
	"github.com/SandboxPlayground/GoRobocop/internal/formatter"
)

func sampleReport() formatter.Report {
	return formatter.Report{
		ToolVersion:    "1.0.0",
		FilesInspected: 2,
		Offenses: []cop.Offense{
			{
				CopName:   "Style/AnyInterface",
				Severity:  cop.SeverityConvention,
				Message:   "use 'any' instead of 'interface{}'",
				File:      "pkg/foo.go",
				Line:      3,
				Column:    8,
				EndLine:   3,
				EndColumn: 19,
				Edits:     []cop.TextEdit{{Start: 20, End: 31, Replacement: "any"}},
			},
			{
				CopName:   "Lint/EmptyBranch",
				Severity:  cop.SeverityWarning,
				Message:   "empty if branch",
				File:      "pkg/foo.go",
				Line:      5,
				Column:    10,
				EndLine:   5,
				EndColumn: 12,
			},
		},
		Sources: map[string][]string{
			"pkg/foo.go": {
				"package pkg",
				"",
				"\tvar x interface{}",
				"func f(ok bool) {",
				"\tif ok {}",
				"}",
			},
		},
		Rules: []formatter.RuleMetadata{
			{
				Name:        "Style/AnyInterface",
				Department:  "Style",
				Description: "Prefer 'any' over 'interface{}'",
				Severity:    cop.SeverityConvention,
			},
			{
				Name:        "Lint/EmptyBranch",
				Department:  "Lint",
				Description: "Avoid empty branches",
				Severity:    cop.SeverityWarning,
			},
		},
	}
}

func TestTextFormatter(t *testing.T) {
	f, err := formatter.New("text")
	if err != nil {
		t.Fatalf("New(text) failed: %v", err)
	}

	var buf bytes.Buffer
	if err := f.Format(&buf, sampleReport()); err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	out := buf.String()
	wantSnippets := []string{
		"pkg/foo.go:3:8: C: Style/AnyInterface: use 'any' instead of 'interface{}'",
		"\t      ^^^^^^^^^^^",
		"pkg/foo.go:5:10: W: Lint/EmptyBranch: empty if branch",
		"2 files inspected, 2 offenses detected (1 autocorrectable)",
	}
	for _, snippet := range wantSnippets {
		if !strings.Contains(out, snippet) {
			t.Errorf("text output missing %q\nfull output:\n%s", snippet, out)
		}
	}
}

func TestTextFormatterCleanAndCorrected(t *testing.T) {
	var buf bytes.Buffer
	rep := formatter.Report{FilesInspected: 1, CorrectedCount: 2}
	if err := formatter.NewText().Format(&buf, rep); err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	want := "1 file inspected, no offenses detected, 2 offenses corrected\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestJSONFormatter(t *testing.T) {
	f, err := formatter.New("json")
	if err != nil {
		t.Fatalf("New(json) failed: %v", err)
	}

	var buf bytes.Buffer
	if err := f.Format(&buf, sampleReport()); err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	var decoded struct {
		Summary struct {
			FilesInspected       int `json:"files_inspected"`
			OffenseCount         int `json:"offense_count"`
			AutocorrectableCount int `json:"autocorrectable_count"`
		} `json:"summary"`
		Offenses []struct {
			CopName         string `json:"cop_name"`
			Autocorrectable bool   `json:"autocorrectable"`
		} `json:"offenses"`
	}
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if decoded.Summary.FilesInspected != 2 ||
		decoded.Summary.OffenseCount != 2 ||
		decoded.Summary.AutocorrectableCount != 1 {
		t.Errorf("unexpected JSON summary: %+v", decoded.Summary)
	}
	if len(decoded.Offenses) != 2 || !decoded.Offenses[0].Autocorrectable || decoded.Offenses[1].Autocorrectable {
		t.Errorf("unexpected JSON offenses: %+v", decoded.Offenses)
	}
}

func TestSARIFFormatter210Compliance(t *testing.T) {
	f, err := formatter.New("sarif")
	if err != nil {
		t.Fatalf("New(sarif) failed: %v", err)
	}

	var buf bytes.Buffer
	if err := f.Format(&buf, sampleReport()); err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	var sarif struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name           string `json:"name"`
					InformationURI string `json:"informationUri"`
					Version        string `json:"version"`
					Rules          []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				Level     string `json:"level"`
				Message   struct{ Text string }
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI string }
						Region           struct {
							StartLine   int `json:"startLine"`
							StartColumn int `json:"startColumn"`
						}
					}
				}
			} `json:"results"`
		} `json:"runs"`
	}

	if err := json.Unmarshal(buf.Bytes(), &sarif); err != nil {
		t.Fatalf("invalid SARIF JSON: %v", err)
	}
	if sarif.Version != "2.1.0" || !strings.Contains(sarif.Schema, "sarif-2.1.0") {
		t.Errorf("unexpected SARIF version/schema: version=%q schema=%q", sarif.Version, sarif.Schema)
	}
	if len(sarif.Runs) != 1 || sarif.Runs[0].Tool.Driver.Name != "GoRobocop" {
		t.Fatalf("unexpected SARIF runs: %+v", sarif.Runs)
	}
	if len(sarif.Runs[0].Tool.Driver.Rules) != 2 {
		t.Errorf("got %d SARIF rules, want 2", len(sarif.Runs[0].Tool.Driver.Rules))
	}
	if len(sarif.Runs[0].Results) != 2 {
		t.Fatalf("got %d SARIF results, want 2", len(sarif.Runs[0].Results))
	}
	r0 := sarif.Runs[0].Results[0]
	if r0.RuleID != "Style/AnyInterface" || r0.Level != "note" {
		t.Errorf("unexpected first SARIF result: %+v", r0)
	}
	if r0.Locations[0].PhysicalLocation.ArtifactLocation.URI != "pkg/foo.go" {
		t.Errorf("unexpected artifact URI: %+v", r0.Locations[0])
	}
}

func TestNewFormatterRejectsUnknown(t *testing.T) {
	if _, err := formatter.New("xml"); err == nil {
		t.Error("expected error for unsupported format")
	}
}
