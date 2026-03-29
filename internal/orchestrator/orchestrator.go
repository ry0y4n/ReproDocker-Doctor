// Package orchestrator wires all engines together for the full diagnostic pipeline.
package orchestrator

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/momosuke/reprodoctor/internal/build"
	"github.com/momosuke/reprodoctor/internal/classify"
	"github.com/momosuke/reprodoctor/internal/diff"
	"github.com/momosuke/reprodoctor/internal/prescribe"
	"github.com/momosuke/reprodoctor/internal/report"
	"github.com/momosuke/reprodoctor/internal/score"
	"github.com/momosuke/reprodoctor/internal/types"
)

// RunRequest holds all parameters for a full diagnostic run.
type RunRequest struct {
	BuildReq  types.BuildRequest
	Format    string // markdown, json
	Output    string // file path or "-" for stdout
	Threshold int    // score threshold (0 = no threshold)
	Verbose   bool
}

// DiffRequest holds parameters for comparing two existing images.
type DiffRequest struct {
	Image1    string
	Image2    string
	Format    string
	Output    string
	Threshold int
}

// RunResult holds the result of a full diagnostic run.
type RunResult struct {
	Report  string
	Score   types.ScoreResult
	Context types.ReportContext
}

// Orchestrator coordinates all engines.
type Orchestrator struct {
	builder    build.Engine
	differ     diff.Engine
	classifier classify.Engine
	prescriber prescribe.Engine
	scorer     score.Engine
	reporter   report.Engine
	writer     io.Writer
}

// New creates a new Orchestrator with default engines.
func New() *Orchestrator {
	return &Orchestrator{
		builder:    build.NewDockerEngine(),
		differ:     diff.NewDiffociEngine(),
		classifier: classify.NewRuleEngine(),
		prescriber: prescribe.NewDBEngine(),
		scorer:     score.NewDefaultEngine(),
		reporter:   report.NewDefaultEngine(),
		writer:     os.Stdout,
	}
}

// NewWithEngines creates an Orchestrator with custom engines (for testing).
func NewWithEngines(
	b build.Engine,
	d diff.Engine,
	c classify.Engine,
	p prescribe.Engine,
	s score.Engine,
	r report.Engine,
) *Orchestrator {
	return &Orchestrator{
		builder:    b,
		differ:     d,
		classifier: c,
		prescriber: p,
		scorer:     s,
		reporter:   r,
		writer:     os.Stdout,
	}
}

// Run executes the full diagnostic pipeline: build → diff → classify → prescribe → score → report.
func (o *Orchestrator) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	// Step 1: Build twice
	if o.writer != nil {
		fmt.Fprintln(o.writer, "🔨 Building image #1...")
	}
	buildResult, err := o.builder.Build(ctx, req.BuildReq)
	if err != nil {
		return nil, fmt.Errorf("build: %w", err)
	}
	if o.writer != nil {
		fmt.Fprintf(o.writer, "🔨 Build #1: %s (%s)\n", buildResult.ImageRef1, buildResult.Duration1)
		fmt.Fprintf(o.writer, "🔨 Build #2: %s (%s)\n", buildResult.ImageRef2, buildResult.Duration2)
	}

	// Step 2-6: Diff, classify, prescribe, score, report
	return o.analyzeImages(ctx, buildResult.ImageRef1, buildResult.ImageRef2, buildResult, req.Format)
}

// Diff compares two existing images through the diagnostic pipeline.
func (o *Orchestrator) Diff(ctx context.Context, req DiffRequest) (*RunResult, error) {
	return o.analyzeImages(ctx, req.Image1, req.Image2, nil, req.Format)
}

func (o *Orchestrator) analyzeImages(ctx context.Context, image1, image2 string, buildResult *types.BuildResult, format string) (*RunResult, error) {
	// Step 2: Diff
	if o.writer != nil {
		fmt.Fprintln(o.writer, "🔍 Comparing images...")
	}
	structuredDiff, err := o.differ.Diff(ctx, image1, image2)
	if err != nil {
		return nil, fmt.Errorf("diff: %w", err)
	}

	// Step 3: Classify
	if o.writer != nil {
		fmt.Fprintln(o.writer, "📊 Classifying differences...")
	}
	classResult, err := o.classifier.Classify(structuredDiff)
	if err != nil {
		return nil, fmt.Errorf("classify: %w", err)
	}

	// Step 4: Prescribe
	if o.writer != nil {
		fmt.Fprintln(o.writer, "💊 Finding prescriptions...")
	}
	prescriptions, err := o.prescriber.Prescribe(classResult)
	if err != nil {
		return nil, fmt.Errorf("prescribe: %w", err)
	}

	// Step 5: Score
	if o.writer != nil {
		fmt.Fprintln(o.writer, "📈 Calculating score...")
	}
	scoreResult, err := o.scorer.Score(structuredDiff, classResult)
	if err != nil {
		return nil, fmt.Errorf("score: %w", err)
	}

	// Step 6: Report
	reportCtx := types.ReportContext{
		Score:          *scoreResult,
		Classification: *classResult,
		Prescriptions:  *prescriptions,
		Diff:           *structuredDiff,
		Build:          buildResult,
	}

	reportStr, err := o.reporter.Generate(reportCtx, format)
	if err != nil {
		return nil, fmt.Errorf("report: %w", err)
	}

	return &RunResult{
		Report:  reportStr,
		Score:   *scoreResult,
		Context: reportCtx,
	}, nil
}

// SetWriter sets the writer for progress messages.
func (o *Orchestrator) SetWriter(w io.Writer) {
	o.writer = w
}
