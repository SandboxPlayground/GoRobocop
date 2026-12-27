package formatter

import (
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
)

const (
	sarifSchemaURL = "https://json.schemastore.org/sarif-2.1.0.json"
	sarifVersion   = "2.1.0"
	toolInfoURI    = "https://github.com/SandboxPlayground/GoRobocop"
)

// SARIF renders inspection reports in SARIF 2.1.0 JSON format for GitHub Code Scanning.
type SARIF struct{}

// NewSARIF creates a new SARIF 2.1.0 formatter.
func NewSARIF() *SARIF { return &SARIF{} }

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	InformationURI string      `json:"informationUri"`
	Version        string      `json:"version,omitempty"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID                   string            `json:"id"`
	Name                 string            `json:"name"`
	ShortDescription     sarifMessage      `json:"shortDescription"`
	DefaultConfiguration sarifRuleConfig   `json:"defaultConfiguration"`
	Properties           sarifRuleMetadata `json:"properties,omitempty"`
}

type sarifRuleConfig struct {
	Level string `json:"level"`
}

type sarifRuleMetadata struct {
	Tags []string `json:"tags,omitempty"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn,omitempty"`
	EndLine     int `json:"endLine,omitempty"`
	EndColumn   int `json:"endColumn,omitempty"`
}

// Format writes a valid SARIF 2.1.0 log representing report to w.
func (f *SARIF) Format(w io.Writer, report Report) error {
	rules := make([]sarifRule, 0, len(report.Rules))
	for _, meta := range report.Rules {
		rules = append(rules, sarifRule{
			ID:               meta.Name,
			Name:             meta.Name,
			ShortDescription: sarifMessage{Text: meta.Description},
			DefaultConfiguration: sarifRuleConfig{
				Level: meta.Severity.SARIFLevel(),
			},
			Properties: sarifRuleMetadata{
				Tags: []string{strings.ToLower(meta.Department)},
			},
		})
	}

	results := make([]sarifResult, 0, len(report.Offenses))
	for _, off := range report.Offenses {
		region := sarifRegion{
			StartLine:   max(off.Line, 1),
			StartColumn: max(off.Column, 1),
		}
		if off.EndLine >= region.StartLine {
			region.EndLine = off.EndLine
		}
		if off.EndColumn > 0 {
			region.EndColumn = off.EndColumn
		}

		results = append(results, sarifResult{
			RuleID:  off.CopName,
			Level:   off.Severity.SARIFLevel(),
			Message: sarifMessage{Text: off.Message},
			Locations: []sarifLocation{{
				PhysicalLocation: sarifPhysicalLocation{
					ArtifactLocation: sarifArtifactLocation{
						URI: filepath.ToSlash(off.File),
					},
					Region: region,
				},
			}},
		})
	}

	log := sarifLog{
		Schema:  sarifSchemaURL,
		Version: sarifVersion,
		Runs: []sarifRun{{
			Tool: sarifTool{
				Driver: sarifDriver{
					Name:           "GoRobocop",
					InformationURI: toolInfoURI,
					Version:        report.ToolVersion,
					Rules:          rules,
				},
			},
			Results: results,
		}},
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}
