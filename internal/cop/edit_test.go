package cop_test

import (
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop"
)

func TestApplyEditsValidAndFormatted(t *testing.T) {
	src := "package p\n\nvar a interface{}\nvar b interface{}\n"
	first := strings.Index(src, "interface{}")
	second := strings.LastIndex(src, "interface{}")

	got, err := cop.ApplyEdits([]byte(src), []cop.TextEdit{
		{Start: second, End: second + len("interface{}"), Replacement: "any"},
		{Start: first, End: first + len("interface{}"), Replacement: "any"},
	})
	if err != nil {
		t.Fatalf("ApplyEdits failed: %v", err)
	}

	want := "package p\n\nvar a any\nvar b any\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", string(got), want)
	}
}

func TestApplyEditsRejectsOverlapsBoundsAndInvalidSyntax(t *testing.T) {
	src := []byte("package p\n\nvar a interface{}\n")

	t.Run("overlap rejected", func(t *testing.T) {
		_, err := cop.ApplyEdits(src, []cop.TextEdit{
			{Start: 15, End: 25, Replacement: "any"},
			{Start: 20, End: 26, Replacement: "int"},
		})
		if err == nil {
			t.Fatal("expected error for overlapping edits")
		}
	})

	t.Run("out of bounds rejected", func(t *testing.T) {
		_, err := cop.ApplyEdits(src, []cop.TextEdit{
			{Start: -1, End: 5, Replacement: "x"},
		})
		if err == nil {
			t.Fatal("expected error for out-of-bounds edit")
		}
	})

	t.Run("invalid Go syntax rejected", func(t *testing.T) {
		_, err := cop.ApplyEdits(src, []cop.TextEdit{
			{Start: 15, End: len(src), Replacement: "func((( broken"},
		})
		if err == nil {
			t.Fatal("expected syntax error from format.Source")
		}
	})
}

func TestApplyOffensesSkipsOverlappingOffenseSafely(t *testing.T) {
	src := "package p\n\nvar a interface{}\n"
	idx := strings.Index(src, "interface{}")

	offenses := []cop.Offense{
		{
			CopName: "Style/AnyInterface",
			Edits:   []cop.TextEdit{{Start: idx, End: idx + len("interface{}"), Replacement: "any"}},
		},
		{
			CopName: "Style/Overlapping",
			Edits:   []cop.TextEdit{{Start: idx + 2, End: idx + len("interface{}"), Replacement: "broken"}},
		},
	}

	got, applied, err := cop.ApplyOffenses([]byte(src), offenses)
	if err != nil {
		t.Fatalf("ApplyOffenses failed: %v", err)
	}
	if applied != 1 {
		t.Fatalf("applied = %d, want 1", applied)
	}
	want := "package p\n\nvar a any\n"
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", string(got), want)
	}
}
