package cop

import (
	"fmt"
	"go/format"
	"sort"
)

// ApplyEdits validates that edits are in-bounds and non-overlapping, applies them
// back-to-front to src, and formats the result with go/format.Source to guarantee
// syntactically valid Go output.
func ApplyEdits(src []byte, edits []TextEdit) ([]byte, error) {
	if len(edits) == 0 {
		return append([]byte(nil), src...), nil
	}

	ordered := make([]TextEdit, len(edits))
	copy(ordered, edits)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Start != ordered[j].Start {
			return ordered[i].Start < ordered[j].Start
		}
		return ordered[i].End < ordered[j].End
	})

	for i, ed := range ordered {
		if ed.Start < 0 || ed.End < ed.Start || ed.End > len(src) {
			return nil, fmt.Errorf("edit [%d, %d) out of bounds for source length %d", ed.Start, ed.End, len(src))
		}
		if i > 0 && editsOverlap(ordered[i-1], ed) {
			return nil, fmt.Errorf(
				"overlapping edits [%d, %d) and [%d, %d)",
				ordered[i-1].Start, ordered[i-1].End, ed.Start, ed.End,
			)
		}
	}

	out := append([]byte(nil), src...)
	for i := len(ordered) - 1; i >= 0; i-- {
		ed := ordered[i]
		next := make([]byte, 0, len(out)-(ed.End-ed.Start)+len(ed.Replacement))
		next = append(next, out[:ed.Start]...)
		next = append(next, ed.Replacement...)
		next = append(next, out[ed.End:]...)
		out = next
	}

	formatted, err := format.Source(out)
	if err != nil {
		return nil, fmt.Errorf("autocorrect produced invalid Go syntax: %w", err)
	}
	return formatted, nil
}

// ApplyOffenses greedily selects non-overlapping autocorrectable offenses, applies
// their edits safely back-to-front, and validates the output with go/format.Source.
// It returns the updated source and the count of offenses applied in this pass.
func ApplyOffenses(src []byte, offenses []Offense) ([]byte, int, error) {
	candidates := collectEditCandidates(src, offenses)
	if len(candidates) == 0 {
		return append([]byte(nil), src...), 0, nil
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].minStart != candidates[j].minStart {
			return candidates[i].minStart < candidates[j].minStart
		}
		return candidates[i].maxEnd < candidates[j].maxEnd
	})

	var selectedEdits []TextEdit
	var applied int
	for _, cand := range candidates {
		if editsOverlapAny(cand.edits, selectedEdits) {
			continue
		}
		selectedEdits = append(selectedEdits, cand.edits...)
		applied++
	}

	if applied == 0 {
		return append([]byte(nil), src...), 0, nil
	}

	updated, err := ApplyEdits(src, selectedEdits)
	if err != nil {
		return nil, 0, err
	}
	return updated, applied, nil
}

type editCandidate struct {
	edits    []TextEdit
	minStart int
	maxEnd   int
}

func collectEditCandidates(src []byte, offenses []Offense) []editCandidate {
	var candidates []editCandidate
	for _, off := range offenses {
		if len(off.Edits) == 0 {
			continue
		}
		normalized, minStart, maxEnd, ok := normalizeOffenseEdits(src, off.Edits)
		if !ok {
			continue
		}
		candidates = append(candidates, editCandidate{
			edits:    normalized,
			minStart: minStart,
			maxEnd:   maxEnd,
		})
	}
	return candidates
}

func normalizeOffenseEdits(src []byte, edits []TextEdit) ([]TextEdit, int, int, bool) {
	sorted := make([]TextEdit, len(edits))
	copy(sorted, edits)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Start != sorted[j].Start {
			return sorted[i].Start < sorted[j].Start
		}
		return sorted[i].End < sorted[j].End
	})

	for i, ed := range sorted {
		if ed.Start < 0 || ed.End < ed.Start || ed.End > len(src) {
			return nil, 0, 0, false
		}
		if i > 0 && editsOverlap(sorted[i-1], ed) {
			return nil, 0, 0, false
		}
	}
	return sorted, sorted[0].Start, sorted[len(sorted)-1].End, true
}

func editsOverlapAny(candidate, existing []TextEdit) bool {
	for _, a := range candidate {
		for _, b := range existing {
			if editsOverlap(a, b) {
				return true
			}
		}
	}
	return false
}

func editsOverlap(a, b TextEdit) bool {
	if a.Start == a.End && b.Start == b.End {
		return a.Start == b.Start
	}
	return a.Start < b.End && b.Start < a.End
}
