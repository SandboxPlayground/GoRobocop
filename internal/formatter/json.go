package formatter

import (
	"encoding/json"
	"io"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

// JSON renders inspection reports as structured, pretty-printed JSON.
type JSON struct{}

// NewJSON creates a new JSON formatter.
func NewJSON() *JSON { return &JSON{} }

type jsonReport struct {
	Summary  jsonSummary   `json:"summary"`
	Offenses []jsonOffense `json:"offenses"`
}

type jsonSummary struct {
	FilesInspected       int `json:"files_inspected"`
	OffenseCount         int `json:"offense_count"`
	AutocorrectableCount int `json:"autocorrectable_count"`
	CorrectedCount       int `json:"corrected_count"`
}

type jsonOffense struct {
	CopName         string       `json:"cop_name"`
	Severity        cop.Severity `json:"severity"`
	Message         string       `json:"message"`
	File            string       `json:"file"`
	Line            int          `json:"line"`
	Column          int          `json:"column"`
	EndLine         int          `json:"end_line"`
	EndColumn       int          `json:"end_column"`
	Autocorrectable bool         `json:"autocorrectable"`
}

// Format encodes report as structured JSON to w.
func (f *JSON) Format(w io.Writer, report Report) error {
	offenses := make([]jsonOffense, 0, len(report.Offenses))
	for _, off := range report.Offenses {
		offenses = append(offenses, jsonOffense{
			CopName:         off.CopName,
			Severity:        off.Severity,
			Message:         off.Message,
			File:            off.File,
			Line:            off.Line,
			Column:          off.Column,
			EndLine:         off.EndLine,
			EndColumn:       off.EndColumn,
			Autocorrectable: off.Autocorrectable(),
		})
	}

	payload := jsonReport{
		Summary: jsonSummary{
			FilesInspected:       report.FilesInspected,
			OffenseCount:         len(report.Offenses),
			AutocorrectableCount: report.AutocorrectableCount(),
			CorrectedCount:       report.CorrectedCount,
		},
		Offenses: offenses,
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
