package score

import (
	"strings"
	"testing"

	"github.com/momosuke/reprodoctor/internal/types"
)

func TestScore_Identical(t *testing.T) {
	e := NewDefaultEngine()
	diff := &types.StructuredDiff{
		IsIdentical: true,
		Summary: types.DiffSummary{
			TotalBytes: 1000000,
		},
	}
	class := &types.ClassificationResult{
		Summary: types.ClassificationSummary{TotalDiffs: 0},
	}

	result, err := e.Score(diff, class)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ReproScore != 100 {
		t.Errorf("expected score 100, got %d", result.ReproScore)
	}
	if result.Grade != "A+" {
		t.Errorf("expected grade A+, got %s", result.Grade)
	}
	if result.Label != "reproducible" {
		t.Errorf("expected label 'reproducible', got %s", result.Label)
	}
	if result.Color != "#4c1" {
		t.Errorf("expected color #4c1, got %s", result.Color)
	}
}

func TestScore_PartialDiff(t *testing.T) {
	e := NewDefaultEngine()
	diff := &types.StructuredDiff{
		IsIdentical: false,
		Summary: types.DiffSummary{
			TotalBytes: 1000,
			DiffBytes:  200,
			TotalFiles: 100,
			ModifiedFiles: 20,
		},
	}
	class := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryTimestamp: make([]types.ClassifiedDiff, 15),
			types.CategoryPackage:  make([]types.ClassifiedDiff, 5),
		},
		Summary: types.ClassificationSummary{TotalDiffs: 20},
	}

	result, err := e.Score(diff, class)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ReproScore != 80 {
		t.Errorf("expected score 80, got %d", result.ReproScore)
	}
	if result.Grade != "B" {
		t.Errorf("expected grade B, got %s", result.Grade)
	}

	// Check category impact
	tsImpact := result.CategoryImpact[types.CategoryTimestamp]
	if tsImpact != 75.0 {
		t.Errorf("expected TS impact 75.0, got %f", tsImpact)
	}
	pkgImpact := result.CategoryImpact[types.CategoryPackage]
	if pkgImpact != 25.0 {
		t.Errorf("expected PKG impact 25.0, got %f", pkgImpact)
	}
}

func TestScore_ZeroBytes_FallbackToFiles(t *testing.T) {
	e := NewDefaultEngine()
	diff := &types.StructuredDiff{
		IsIdentical: false,
		Summary: types.DiffSummary{
			TotalBytes:    0,
			TotalFiles:    10,
			ModifiedFiles: 3,
		},
	}
	class := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryTimestamp: make([]types.ClassifiedDiff, 3),
		},
		Summary: types.ClassificationSummary{TotalDiffs: 3},
	}

	result, err := e.Score(diff, class)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// (10 - 3) / 10 * 100 = 70
	if result.ReproScore != 70 {
		t.Errorf("expected score 70, got %d", result.ReproScore)
	}
}

func TestScore_AllGrades(t *testing.T) {
	tests := []struct {
		score int
		grade string
		label string
		color string
	}{
		{100, "A+", "reproducible", "#4c1"},
		{95, "A", "mostly reproducible", "#97CA00"},
		{90, "A", "mostly reproducible", "#97CA00"},
		{85, "B", "partially reproducible", "#dfb317"},
		{70, "C", "partially reproducible", "#dfb317"},
		{50, "D", "low reproducibility", "#fe7d37"},
		{30, "F", "not reproducible", "#e05d44"},
		{0, "F", "not reproducible", "#e05d44"},
	}

	for _, tt := range tests {
		grade := scoreToGrade(tt.score)
		if grade != tt.grade {
			t.Errorf("scoreToGrade(%d) = %s, want %s", tt.score, grade, tt.grade)
		}
		label := scoreToLabel(tt.score)
		if label != tt.label {
			t.Errorf("scoreToLabel(%d) = %s, want %s", tt.score, label, tt.label)
		}
		color := scoreToColor(tt.score)
		if color != tt.color {
			t.Errorf("scoreToColor(%d) = %s, want %s", tt.score, color, tt.color)
		}
	}
}

func TestGenerateBadge(t *testing.T) {
	e := NewDefaultEngine()
	result := &types.ScoreResult{
		ReproScore: 95,
		Label:      "mostly reproducible",
		Color:      "#97CA00",
	}

	svg, err := e.GenerateBadge(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(svg, "<svg") {
		t.Error("expected SVG output")
	}
	if !strings.Contains(svg, "#97CA00") {
		t.Error("expected color in SVG")
	}
	if !strings.Contains(svg, "repro score") {
		t.Error("expected 'repro score' text in SVG")
	}
	if !strings.Contains(svg, "95") {
		t.Error("expected score '95' in SVG")
	}
}

func TestScore_NoDiffs_NoBytesNoFiles(t *testing.T) {
	e := NewDefaultEngine()
	diff := &types.StructuredDiff{
		IsIdentical: false,
		Summary:     types.DiffSummary{},
	}
	class := &types.ClassificationResult{
		Summary: types.ClassificationSummary{TotalDiffs: 0},
	}

	result, err := e.Score(diff, class)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ReproScore != 100 {
		t.Errorf("expected score 100 for no diffs, got %d", result.ReproScore)
	}
}

func TestScore_HighDiff(t *testing.T) {
	e := NewDefaultEngine()
	diff := &types.StructuredDiff{
		IsIdentical: false,
		Summary: types.DiffSummary{
			TotalBytes: 1000,
			DiffBytes:  900,
		},
	}
	class := &types.ClassificationResult{
		Categories: map[types.Category][]types.ClassifiedDiff{
			types.CategoryUnknown: make([]types.ClassifiedDiff, 50),
		},
		Summary: types.ClassificationSummary{TotalDiffs: 50},
	}

	result, err := e.Score(diff, class)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ReproScore != 10 {
		t.Errorf("expected score 10, got %d", result.ReproScore)
	}
	if result.Grade != "F" {
		t.Errorf("expected grade F, got %s", result.Grade)
	}
}
