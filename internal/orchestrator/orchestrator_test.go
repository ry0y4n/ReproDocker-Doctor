package orchestrator

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/momosuke/reprodoctor/internal/classify"
	"github.com/momosuke/reprodoctor/internal/prescribe"
	"github.com/momosuke/reprodoctor/internal/report"
	"github.com/momosuke/reprodoctor/internal/score"
	"github.com/momosuke/reprodoctor/internal/types"
)

// --- Mock engines for testing ---

type mockBuildEngine struct{}

func (m *mockBuildEngine) Build(ctx context.Context, req types.BuildRequest) (*types.BuildResult, error) {
	return &types.BuildResult{
		ImageRef1: "mock-image:1",
		ImageRef2: "mock-image:2",
		Duration1: 1 * time.Second,
		Duration2: 1 * time.Second,
		Snapshot: types.BuildSnapshot{
			DockerVersion: "20.10.0",
			Timestamp:     time.Now(),
		},
	}, nil
}

func (m *mockBuildEngine) Cleanup(result *types.BuildResult) error {
	return nil
}

type mockDiffEngine struct {
	files []types.FileDiff
}

func (m *mockDiffEngine) Diff(ctx context.Context, image1, image2 string) (*types.StructuredDiff, error) {
	return &types.StructuredDiff{
		ImageA:      types.ImageInfo{Ref: image1},
		ImageB:      types.ImageInfo{Ref: image2},
		IsIdentical: len(m.files) == 0,
		Files:       m.files,
		Summary: types.DiffSummary{
			TotalFiles:    len(m.files),
			ModifiedFiles: len(m.files),
			TotalBytes:    1000,
			DiffBytes:     200,
		},
	}, nil
}

func TestOrchestrator_Run_WithDiffs(t *testing.T) {
	mockDiff := &mockDiffEngine{
		files: []types.FileDiff{
			{Path: "/var/log/dpkg.log", ChangeType: "modified"},
			{Path: "/var/lib/dpkg/status", ChangeType: "modified"},
			{Path: "/some/random/file.txt", ChangeType: "modified"},
		},
	}

	var buf bytes.Buffer
	orch := NewWithEngines(
		&mockBuildEngine{},
		mockDiff,
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), RunRequest{
		BuildReq: types.BuildRequest{
			Dockerfile: "Dockerfile",
			Context:    ".",
			NoCache:    true,
		},
		Format: "markdown",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Verify report is generated
	if result.Report == "" {
		t.Error("expected non-empty report")
	}
	if !strings.Contains(result.Report, "ReproDocker Doctor Report") {
		t.Error("report should contain title")
	}

	// Verify score is calculated
	if result.Score.ReproScore < 0 || result.Score.ReproScore > 100 {
		t.Errorf("score %d out of range", result.Score.ReproScore)
	}

	// Verify progress messages
	progress := buf.String()
	if !strings.Contains(progress, "Building") {
		t.Error("expected progress message about building")
	}
	if !strings.Contains(progress, "Comparing") {
		t.Error("expected progress message about comparing")
	}
}

func TestOrchestrator_Run_Identical(t *testing.T) {
	mockDiff := &mockDiffEngine{files: nil} // No diffs = identical

	var buf bytes.Buffer
	orch := NewWithEngines(
		&mockBuildEngine{},
		mockDiff,
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "markdown",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Score.ReproScore != 100 {
		t.Errorf("expected score 100 for identical images, got %d", result.Score.ReproScore)
	}
	if !strings.Contains(result.Report, "100 / 100") {
		t.Error("report should show 100/100")
	}
}

func TestOrchestrator_Diff(t *testing.T) {
	mockDiff := &mockDiffEngine{
		files: []types.FileDiff{
			{Path: "/var/log/dpkg.log", ChangeType: "modified"},
		},
	}

	var buf bytes.Buffer
	orch := NewWithEngines(
		&mockBuildEngine{},
		mockDiff,
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Diff(context.Background(), DiffRequest{
		Image1: "myapp:v1",
		Image2: "myapp:v2",
		Format: "json",
	})
	if err != nil {
		t.Fatalf("Diff() error = %v", err)
	}

	if result.Report == "" {
		t.Error("expected non-empty report")
	}
	// JSON format
	if !strings.Contains(result.Report, `"repro_score"`) {
		t.Error("JSON report should contain repro_score")
	}
}

func TestOrchestrator_Run_JSON(t *testing.T) {
	mockDiff := &mockDiffEngine{
		files: []types.FileDiff{
			{Path: "/app/__pycache__/main.pyc", ChangeType: "modified"},
		},
	}

	var buf bytes.Buffer
	orch := NewWithEngines(
		&mockBuildEngine{},
		mockDiff,
		classify.NewRuleEngine(),
		prescribe.NewDBEngine(),
		score.NewDefaultEngine(),
		report.NewDefaultEngine(),
	)
	orch.SetWriter(&buf)

	result, err := orch.Run(context.Background(), RunRequest{
		BuildReq: types.BuildRequest{Dockerfile: "Dockerfile", Context: "."},
		Format:   "json",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if !strings.Contains(result.Report, `"repro_score"`) {
		t.Error("JSON report should contain repro_score")
	}
}

func TestNew(t *testing.T) {
	orch := New()
	if orch == nil {
		t.Fatal("New() returned nil")
	}
	if orch.builder == nil {
		t.Error("builder is nil")
	}
	if orch.differ == nil {
		t.Error("differ is nil")
	}
	if orch.classifier == nil {
		t.Error("classifier is nil")
	}
}
