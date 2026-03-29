package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/momosuke/reprodoctor/internal/types"
)

func makeTestContext() types.ReportContext {
	return types.ReportContext{
		Score: types.ScoreResult{
			ReproScore: 78,
			Grade:      "C",
			Label:      "partially reproducible",
			Color:      "#dfb317",
			CategoryImpact: map[types.Category]float64{
				types.CategoryTimestamp: 60.0,
				types.CategoryPackage:  30.0,
				types.CategoryUnknown:  10.0,
			},
			MatchedBytes: 780,
			TotalBytes:   1000,
		},
		Classification: types.ClassificationResult{
			Categories: map[types.Category][]types.ClassifiedDiff{
				types.CategoryTimestamp: {
					{File: types.FileDiff{Path: "/var/log/dpkg.log"}, RuleID: "TS-003", Category: types.CategoryTimestamp, Severity: "low"},
					{File: types.FileDiff{Path: "/var/cache/apt/pkgcache.bin"}, RuleID: "TS-003", Category: types.CategoryTimestamp, Severity: "low"},
				},
				types.CategoryPackage: {
					{File: types.FileDiff{Path: "/var/lib/dpkg/status"}, RuleID: "PKG-001", Category: types.CategoryPackage, Severity: "high"},
				},
				types.CategoryUnknown: {
					{File: types.FileDiff{Path: "/some/file.txt"}, RuleID: "UNK-000", Category: types.CategoryUnknown, Severity: "low"},
				},
			},
			Summary: types.ClassificationSummary{
				TotalDiffs:     4,
				ByCategory:     map[types.Category]int{types.CategoryTimestamp: 2, types.CategoryPackage: 1, types.CategoryUnknown: 1},
				BySeverity:     map[string]int{"low": 3, "high": 1},
				TopCategory:    types.CategoryTimestamp,
				ClassifiedRate: 0.75,
			},
			UnknownRate: 0.25,
		},
		Prescriptions: types.PrescriptionList{
			Prescriptions: []types.MatchedPrescription{
				{
					Prescription: types.Prescription{
						ID:          "RX-PKG-001",
						Category:    types.CategoryPackage,
						Title:       "Pin apt package versions",
						Description: "Pin apt packages to exact versions.",
						Severity:    "high",
						Fix: types.Fix{
							Type:        "dockerfile",
							Before:      "RUN apt-get install -y curl",
							After:       "RUN apt-get install -y curl=7.88.1-10",
							Explanation: "Pin versions to ensure reproducibility.",
						},
						References: []string{"https://reproducible-builds.org/docs/package-managers/"},
					},
					MatchedDiffs: []types.ClassifiedDiff{
						{File: types.FileDiff{Path: "/var/lib/dpkg/status"}, RuleID: "PKG-001"},
					},
					Impact: "low — affects few files",
				},
				{
					Prescription: types.Prescription{
						ID:          "RX-TS-001",
						Category:    types.CategoryTimestamp,
						Title:       "Set SOURCE_DATE_EPOCH",
						Description: "Set SOURCE_DATE_EPOCH to fix timestamps.",
						Severity:    "high",
						Fix: types.Fix{
							Type:        "dockerfile",
							Before:      "FROM python:3.11-slim",
							After:       "FROM python:3.11-slim\nARG SOURCE_DATE_EPOCH=0",
							Explanation: "Fixes timestamp-related differences.",
						},
						References: []string{"https://reproducible-builds.org/specs/source-date-epoch/"},
					},
					MatchedDiffs: []types.ClassifiedDiff{
						{File: types.FileDiff{Path: "/var/log/dpkg.log"}, RuleID: "TS-003"},
						{File: types.FileDiff{Path: "/var/cache/apt/pkgcache.bin"}, RuleID: "TS-003"},
					},
					Impact: "low — affects few files",
				},
			},
			TotalCount: 2,
		},
	}
}

func TestGenerate_Markdown(t *testing.T) {
	e := NewDefaultEngine()
	ctx := makeTestContext()

	output, err := e.Generate(ctx, "markdown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	checks := []string{
		"# 🔬 ReproDocker Doctor Report",
		"78 / 100",
		"partially reproducible",
		"Grade:** C",
		"Pin apt package versions",
		"Set SOURCE_DATE_EPOCH",
		"Prescriptions",
		"reproducible-builds.org",
		"ReproDocker Doctor",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("markdown output missing %q", check)
		}
	}
}

func TestGenerate_MarkdownEmpty(t *testing.T) {
	e := NewDefaultEngine()
	ctx := types.ReportContext{
		Score: types.ScoreResult{
			ReproScore:     100,
			Grade:          "A+",
			Label:          "reproducible",
			CategoryImpact: make(map[types.Category]float64),
		},
		Classification: types.ClassificationResult{
			Categories: make(map[types.Category][]types.ClassifiedDiff),
			Summary:    types.ClassificationSummary{},
		},
		Prescriptions: types.PrescriptionList{},
	}

	output, err := e.Generate(ctx, "markdown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output, "100 / 100") {
		t.Error("expected score 100/100")
	}
	if !strings.Contains(output, "reproducible") {
		t.Error("expected 'reproducible' label")
	}
	// Should NOT contain diff summary section
	if strings.Contains(output, "Diff Summary") {
		t.Error("should not contain diff summary for empty diffs")
	}
}

func TestGenerate_JSON(t *testing.T) {
	e := NewDefaultEngine()
	ctx := makeTestContext()

	output, err := e.Generate(ctx, "json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	// Check key fields exist
	if _, ok := parsed["score"]; !ok {
		t.Error("JSON missing 'score' field")
	}
	if _, ok := parsed["classification"]; !ok {
		t.Error("JSON missing 'classification' field")
	}
	if _, ok := parsed["prescriptions"]; !ok {
		t.Error("JSON missing 'prescriptions' field")
	}
}

func TestGenerate_UnsupportedFormat(t *testing.T) {
	e := NewDefaultEngine()
	ctx := types.ReportContext{}

	_, err := e.Generate(ctx, "xml")
	if err == nil {
		t.Error("expected error for unsupported format")
	}
	if !strings.Contains(err.Error(), "unsupported format") {
		t.Errorf("expected 'unsupported format' error, got: %v", err)
	}
}

func TestGenerate_DefaultFormat(t *testing.T) {
	e := NewDefaultEngine()
	ctx := types.ReportContext{
		Score: types.ScoreResult{
			ReproScore:     100,
			Grade:          "A+",
			Label:          "reproducible",
			CategoryImpact: make(map[types.Category]float64),
		},
		Classification: types.ClassificationResult{
			Categories: make(map[types.Category][]types.ClassifiedDiff),
		},
		Prescriptions: types.PrescriptionList{},
	}

	// Empty string should default to markdown
	output, err := e.Generate(ctx, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(output, "# 🔬") {
		t.Error("empty format should produce markdown")
	}

	// "md" should also work
	output, err = e.Generate(ctx, "md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(output, "# 🔬") {
		t.Error("'md' format should produce markdown")
	}
}

func TestGenerate_WithLLMSummary(t *testing.T) {
	e := NewDefaultEngine()
	ctx := types.ReportContext{
		Score: types.ScoreResult{
			ReproScore:     85,
			Grade:          "B",
			Label:          "partially reproducible",
			CategoryImpact: make(map[types.Category]float64),
		},
		Classification: types.ClassificationResult{
			Categories: make(map[types.Category][]types.ClassifiedDiff),
		},
		Prescriptions: types.PrescriptionList{},
		LLMSummary:    "The main issue is timestamp differences caused by apt-get operations.",
	}

	output, err := e.Generate(ctx, "markdown")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(output, "AI Summary") {
		t.Error("expected AI Summary section")
	}
	if !strings.Contains(output, "timestamp differences") {
		t.Error("expected LLM summary content")
	}
}
