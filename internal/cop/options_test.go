package cop_test

import (
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

func TestSeverityCodesAndSARIFLevels(t *testing.T) {
	tests := []struct {
		sev       cop.Severity
		wantCode  string
		wantSARIF string
	}{
		{cop.SeverityConvention, "C", "note"},
		{cop.SeverityWarning, "W", "warning"},
		{cop.SeverityError, "E", "error"},
	}

	for _, tc := range tests {
		if got := tc.sev.Code(); got != tc.wantCode {
			t.Errorf("Severity(%q).Code() = %q, want %q", tc.sev, got, tc.wantCode)
		}
		if got := tc.sev.SARIFLevel(); got != tc.wantSARIF {
			t.Errorf("Severity(%q).SARIFLevel() = %q, want %q", tc.sev, got, tc.wantSARIF)
		}
	}
}

func TestOptionParsers(t *testing.T) {
	opts := map[string]any{"max_lines": 40, "allow_comments": false}

	if err := cop.RejectUnknownOptions(opts, "max_lines", "allow_comments"); err != nil {
		t.Fatalf("RejectUnknownOptions unexpected err: %v", err)
	}
	if err := cop.RejectUnknownOptions(opts, "max_lines"); err == nil {
		t.Error("expected error for unknown option")
	}

	if v, ok, err := cop.ParseIntOption(opts, "max_lines", 1); err != nil || !ok || v != 40 {
		t.Errorf("ParseIntOption = (%d, %v, %v), want (40, true, nil)", v, ok, err)
	}
	if _, _, err := cop.ParseIntOption(map[string]any{"max_lines": "bad"}, "max_lines", 1); err == nil {
		t.Error("expected type error for non-int option")
	}
	if _, _, err := cop.ParseIntOption(map[string]any{"max_lines": 0}, "max_lines", 1); err == nil {
		t.Error("expected range error for max_lines < minVal")
	}

	if v, ok, err := cop.ParseBoolOption(opts, "allow_comments"); err != nil || !ok || v {
		t.Errorf("ParseBoolOption = (%v, %v, %v), want (false, true, nil)", v, ok, err)
	}
	if _, _, err := cop.ParseBoolOption(map[string]any{"allow_comments": 1}, "allow_comments"); err == nil {
		t.Error("expected type error for non-bool option")
	}
}
