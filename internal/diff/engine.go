// Package diff implements the Diff Engine for OCI image comparison.
package diff

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/momosuke/reprodoctor/internal/types"
)

// Engine defines the interface for diff operations.
type Engine interface {
	Diff(ctx context.Context, image1, image2 string) (*types.StructuredDiff, error)
}

// DiffociEngine implements Engine by wrapping the diffoci CLI.
type DiffociEngine struct {
	BinaryPath string
}

// NewDiffociEngine creates a new DiffociEngine, auto-detecting diffoci path.
func NewDiffociEngine() *DiffociEngine {
	path := "diffoci"
	if p, err := exec.LookPath("diffoci"); err == nil {
		path = p
	}
	return &DiffociEngine{BinaryPath: path}
}

// Diff compares two OCI images and returns a structured diff.
func (e *DiffociEngine) Diff(ctx context.Context, image1, image2 string) (*types.StructuredDiff, error) {
	args := []string{"diff", image1, image2}

	cmd := exec.CommandContext(ctx, e.BinaryPath, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("diffoci: %w\noutput: %s", err, string(out))
	}

	return ParseDiffociOutput(string(out), image1, image2)
}

// ParseDiffociOutput parses the text output of diffoci into a StructuredDiff.
// diffoci's output format is line-based showing file differences per layer.
func ParseDiffociOutput(output, image1, image2 string) (*types.StructuredDiff, error) {
	diff := &types.StructuredDiff{
		ImageA: types.ImageInfo{Ref: image1},
		ImageB: types.ImageInfo{Ref: image2},
	}

	lines := strings.Split(output, "\n")
	if len(lines) == 0 || (len(lines) == 1 && strings.TrimSpace(lines[0]) == "") {
		diff.IsIdentical = true
		return diff, nil
	}

	var files []types.FileDiff
	layerIndex := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Detect layer headers (e.g., "layer 0:" or "--- layer 0")
		if isLayerHeader(line) {
			layerIndex++
			continue
		}

		fd := parseFileLine(line, layerIndex)
		if fd != nil {
			files = append(files, *fd)
		}
	}

	diff.Files = files
	diff.IsIdentical = len(files) == 0
	diff.Summary = computeSummary(files)

	return diff, nil
}

// ParseDiffociJSON parses JSON output from diffoci (for future --json support).
func ParseDiffociJSON(data []byte, image1, image2 string) (*types.StructuredDiff, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing diffoci JSON: %w", err)
	}

	diff := &types.StructuredDiff{
		ImageA: types.ImageInfo{Ref: image1},
		ImageB: types.ImageInfo{Ref: image2},
	}

	// For now, use text parsing; JSON can be added later based on diffoci's format
	return diff, nil
}

func isLayerHeader(line string) bool {
	lower := strings.ToLower(line)
	return strings.HasPrefix(lower, "layer ") ||
		strings.HasPrefix(lower, "--- layer") ||
		strings.HasPrefix(lower, "=== layer")
}

func parseFileLine(line string, layerIndex int) *types.FileDiff {
	// diffoci format examples:
	//   C /path/to/file  (changed)
	//   A /path/to/file  (added)
	//   D /path/to/file  (deleted/removed)
	//   M /path/to/file  (modified)
	// Also handles generic diff output:
	//   +/path/to/file
	//   -/path/to/file
	//   !/path/to/file

	if len(line) < 2 {
		return nil
	}

	var changeType string
	var path string

	// Check for prefix-space-path format
	if len(line) >= 3 && line[1] == ' ' {
		prefix := strings.ToUpper(string(line[0]))
		path = strings.TrimSpace(line[2:])
		switch prefix {
		case "A", "+":
			changeType = "added"
		case "D", "-":
			changeType = "removed"
		case "C", "M", "!":
			changeType = "modified"
		}
	}

	// Check for +/- prefix without space
	if changeType == "" {
		switch line[0] {
		case '+':
			changeType = "added"
			path = strings.TrimSpace(line[1:])
		case '-':
			changeType = "removed"
			path = strings.TrimSpace(line[1:])
		}
	}

	if changeType == "" || path == "" {
		return nil
	}

	return &types.FileDiff{
		Path:       path,
		ChangeType: changeType,
		LayerIndex: layerIndex,
	}
}

func computeSummary(files []types.FileDiff) types.DiffSummary {
	s := types.DiffSummary{
		TotalFiles: len(files),
	}

	for _, f := range files {
		switch f.ChangeType {
		case "added":
			s.AddedFiles++
		case "removed":
			s.RemovedFiles++
		case "modified":
			s.ModifiedFiles++
		}
		s.DiffBytes += max(f.SizeA, f.SizeB)
	}

	return s
}
