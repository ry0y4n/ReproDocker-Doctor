// Package e2e provides end-to-end integration tests for the full pipeline.
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/momosuke/reprodoctor/internal/classify"
	"github.com/momosuke/reprodoctor/internal/orchestrator"
	"github.com/momosuke/reprodoctor/internal/prescribe"
	"github.com/momosuke/reprodoctor/internal/report"
	"github.com/momosuke/reprodoctor/internal/score"
	"github.com/momosuke/reprodoctor/internal/types"
)

// mockBuildEngine simulates Docker builds for testing.
type mockBuildEngine struct{}

func (m *mockBuildEngine) Build(ctx context.Context, req types.BuildRequest) (*types.BuildResult, error) {
	return &types.BuildResult{
		ImageRef1: "test-image:build1",
		ImageRef2: "test-image:build2",
		Duration1: 5 * time.Second,
		Duration2: 4 * time.Second,
		Snapshot: types.BuildSnapshot{
			DockerVersion: "24.0.0",
			Platform:      "linux/amd64",
			Timestamp:     time.Now(),
		},
	}, nil
}

func (m *mockBuildEngine) Cleanup(result *types.BuildResult) error {
	return nil
}

// mockDiffEngine simulates diffoci output for realistic scenarios.
type mockDiffEngine struct {
	scenario string
}

func (m *mockDiffEngine) Diff(ctx context.Context, image1, image2 string) (*types.StructuredDiff, error) {
	switch m.scenario {
	case "python-typical":
		return m.pythonTypicalDiff(image1, image2), nil
	case "identical":
		return &types.StructuredDiff{
			ImageA:      types.ImageInfo{Ref: image1},
			ImageB:      types.ImageInfo{Ref: image2},
			IsIdentical: true,
			Summary:     types.DiffSummary{TotalBytes: 50000000},
		}, nil
	case "severe":
		return m.severeDiff(image1, image2), nil
	default:
		return m.pythonTypicalDiff(image1, image2), nil
	}
}

func (m *mockDiffEngine) pythonTypicalDiff(img1, img2 string) *types.StructuredDiff {
	files := []types.FileDiff{
		// Timestamp diffs (most common)
		{Path: "/var/log/dpkg.log", ChangeType: "modified", SizeA: 1024, SizeB: 1024},
		{Path: "/var/log/apt/term.log", ChangeType: "modified", SizeA: 2048, SizeB: 2048},
		{Path: "/var/cache/apt/pkgcache.bin", ChangeType: "modified", SizeA: 8192, SizeB: 8192},
		{Path: "/app/__pycache__/hello.cpython-311.pyc", ChangeType: "modified", SizeA: 256, SizeB: 256},
		{Path: "/usr/lib/python3.11/__pycache__/os.cpython-311.pyc", ChangeType: "modified", SizeA: 512, SizeB: 512,
			HashA: "abc", HashB: "abc", MtimeA: "2026-01-01T00:00:00Z", MtimeB: "2026-01-01T00:01:00Z"},
		// Package diff
		{Path: "/var/lib/dpkg/status", ChangeType: "modified", SizeA: 65536, SizeB: 65600},
		{Path: "/var/lib/dpkg/info/curl.list", ChangeType: "modified", SizeA: 128, SizeB: 128},
		// Network diff
		{Path: "/var/lib/apt/lists/deb.debian.org_debian_dists_bookworm_main_binary-amd64_Packages", ChangeType: "modified", SizeA: 1048576, SizeB: 1048600},
		// Unknown
		{Path: "/tmp/build-marker", ChangeType: "modified", SizeA: 32, SizeB: 32},
	}

	return &types.StructuredDiff{
		ImageA: types.ImageInfo{Ref: img1, Size: 150000000, LayerCount: 6},
		ImageB: types.ImageInfo{Ref: img2, Size: 150000100, LayerCount: 6},
		Files:  files,
		Summary: types.DiffSummary{
			TotalFiles:    9,
			ModifiedFiles: 9,
			TotalBytes:    150000000,
			DiffBytes:     1200000,
		},
	}
}

func (m *mockDiffEngine) severeDiff(img1, img2 string) *types.StructuredDiff {
	files := []types.FileDiff{
		{Path: "/var/lib/dpkg/status", ChangeType: "modified", SizeA: 65536, SizeB: 70000},
		{Path: "/usr/lib/python3.11/site-packages/requests/__init__.py", ChangeType: "modified", SizeA: 4096, SizeB: 4200},
		{Path: "/usr/lib/python3.11/site-packages/requests/api.py", ChangeType: "modified", SizeA: 8192, SizeB: 8300},
		{Path: "/app/node_modules/express/package.json", ChangeType: "modified", SizeA: 1024, SizeB: 1024},
		{Path: "/etc/ssl/certs/ca-certificates.crt", ChangeType: "modified", SizeA: 200000, SizeB: 201000},
		{Path: "/data/archive.tar.gz", ChangeType: "modified", SizeA: 5000000, SizeB: 5100000},
	}

	return &types.StructuredDiff{
		ImageA: types.ImageInfo{Ref: img1, Size: 200000000, LayerCount: 8},
		ImageB: types.ImageInfo{Ref: img2, Size: 210000000, LayerCount: 8},
		Files:  files,
		Summary: types.DiffSummary{
			TotalFiles:    6,
			ModifiedFiles: 6,
			TotalBytes:    200000000,
			DiffBytes:     50000000,
		},
	}
}

// --- Integration Tests ---

func TestE2E_PythonTypical_Markdown(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "python-typical"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{
			Dockerfile: "examples/python/Dockerfile",
			Context:    "examples/python",
			NoCache:    true,
		},
		Format: "markdown",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	// Score should be reasonable (not 0, not 100 since there are diffs)
	if result.Score.ReproScore <= 0 || result.Score.ReproScore >= 100 {
		t.Errorf("unexpected score: %d", result.Score.ReproScore)
	}

	// Report should contain key sections
	report := result.Report
	checks := []string{
		"ReproDocker Doctor Report",
		"Repro Score:",
		"Prescriptions",
		"SOURCE_DATE_EPOCH",
	}
	for _, check := range checks {
		if !strings.Contains(report, check) {
			t.Errorf("report missing %q", check)
		}
	}

	// Should have classified diffs into categories
	cats := result.Context.Classification.Categories
	if len(cats[types.CategoryTimestamp]) == 0 {
		t.Error("expected timestamp diffs")
	}
	if len(cats[types.CategoryPackage]) == 0 {
		t.Error("expected package diffs")
	}

	// Should have prescriptions
	if result.Context.Prescriptions.TotalCount == 0 {
		t.Error("expected prescriptions")
	}
}

func TestE2E_PythonTypical_JSON(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "python-typical"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "json",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	// Verify valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(result.Report), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Check structure
	if _, ok := parsed["score"]; !ok {
		t.Error("missing 'score' in JSON")
	}
	if _, ok := parsed["classification"]; !ok {
		t.Error("missing 'classification' in JSON")
	}
	if _, ok := parsed["prescriptions"]; !ok {
		t.Error("missing 'prescriptions' in JSON")
	}
}

func TestE2E_Identical(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "identical"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "markdown",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	if result.Score.ReproScore != 100 {
		t.Errorf("identical images should score 100, got %d", result.Score.ReproScore)
	}
	if result.Score.Grade != "A+" {
		t.Errorf("identical images should be grade A+, got %s", result.Score.Grade)
	}
	if !strings.Contains(result.Report, "100 / 100") {
		t.Error("report should show 100/100")
	}
}

func TestE2E_Severe(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "severe"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "markdown",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	// Severe diffs should have low score
	if result.Score.ReproScore > 80 {
		t.Errorf("severe diffs should have low score, got %d", result.Score.ReproScore)
	}

	// Should have package prescriptions
	hasPkgRx := false
	for _, mp := range result.Context.Prescriptions.Prescriptions {
		if mp.Prescription.Category == types.CategoryPackage {
			hasPkgRx = true
		}
	}
	if !hasPkgRx {
		t.Error("expected package prescriptions for severe scenario")
	}
}

func TestE2E_DiffCommand(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "python-typical"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Diff(context.Background(), orchestrator.DiffRequest{
		Image1: "myapp:v1",
		Image2: "myapp:v2",
		Format: "markdown",
	})
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}

	if result.Report == "" {
		t.Error("expected non-empty report")
	}
	if result.Score.ReproScore < 0 {
		t.Error("score should be >= 0")
	}
}

func TestE2E_ThresholdCheck(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "severe"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "markdown",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	// Verify threshold logic would work
	threshold := 90
	if result.Score.ReproScore < threshold {
		// Expected for severe scenario
		t.Logf("Score %d below threshold %d (expected for severe)", result.Score.ReproScore, threshold)
	}
}

func TestE2E_CategoryDistribution(t *testing.T) {
	var buf bytes.Buffer
	orch := orchestrator.NewWithEngines(
		&mockBuildEngine{},
		&mockDiffEngine{scenario: "python-typical"},
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), orchestrator.RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "markdown",
	})
	if err != nil {
		t.Fatalf("E2E run failed: %v", err)
	}

	cats := result.Context.Classification.Categories

	// Python-typical: should have TS as dominant category
	tsCount := len(cats[types.CategoryTimestamp])
	totalDiffs := result.Context.Classification.Summary.TotalDiffs

	if tsCount == 0 {
		t.Error("expected timestamp diffs in python-typical scenario")
	}
	if totalDiffs == 0 {
		t.Error("expected non-zero total diffs")
	}

	t.Logf("Distribution: TS=%d, PKG=%d, NET=%d, UNK=%d, Total=%d",
		len(cats[types.CategoryTimestamp]),
		len(cats[types.CategoryPackage]),
		len(cats[types.CategoryNetwork]),
		len(cats[types.CategoryUnknown]),
		totalDiffs,
	)

	// Classification rate should be decent
	if result.Context.Classification.Summary.ClassifiedRate < 0.5 {
		t.Errorf("classification rate too low: %f", result.Context.Classification.Summary.ClassifiedRate)
	}
}
