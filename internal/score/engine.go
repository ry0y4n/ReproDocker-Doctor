// Package score implements the Scoring Engine for reproducibility scoring.
package score

import (
	"fmt"

	"github.com/momosuke/reprodoctor/internal/types"
)

// Engine defines the interface for scoring operations.
type Engine interface {
	Score(diff *types.StructuredDiff, class *types.ClassificationResult) (*types.ScoreResult, error)
	GenerateBadge(result *types.ScoreResult) (string, error)
}

// DefaultEngine implements Engine with the standard scoring algorithm.
type DefaultEngine struct{}

// NewDefaultEngine creates a new DefaultEngine.
func NewDefaultEngine() *DefaultEngine {
	return &DefaultEngine{}
}

// Score calculates the reproducibility score.
func (e *DefaultEngine) Score(diff *types.StructuredDiff, class *types.ClassificationResult) (*types.ScoreResult, error) {
	result := &types.ScoreResult{
		CategoryImpact: make(map[types.Category]float64),
	}

	if diff.IsIdentical || class.Summary.TotalDiffs == 0 {
		result.ReproScore = 100
		result.TotalBytes = diff.Summary.TotalBytes
		result.MatchedBytes = diff.Summary.TotalBytes
	} else {
		result.TotalBytes = diff.Summary.TotalBytes
		result.MatchedBytes = diff.Summary.TotalBytes - diff.Summary.DiffBytes

		if result.TotalBytes > 0 {
			result.ReproScore = int(float64(result.MatchedBytes) / float64(result.TotalBytes) * 100)
		} else {
			// Fallback: score based on file-level matching
			totalFiles := diff.Summary.TotalFiles
			diffFiles := diff.Summary.ModifiedFiles + diff.Summary.AddedFiles + diff.Summary.RemovedFiles
			if totalFiles > 0 {
				result.ReproScore = int(float64(totalFiles-diffFiles) / float64(totalFiles) * 100)
			} else {
				result.ReproScore = 100
			}
		}
	}

	// Clamp score
	if result.ReproScore < 0 {
		result.ReproScore = 0
	}
	if result.ReproScore > 100 {
		result.ReproScore = 100
	}

	// Calculate category impact
	if class.Summary.TotalDiffs > 0 {
		for cat, diffs := range class.Categories {
			result.CategoryImpact[cat] = float64(len(diffs)) / float64(class.Summary.TotalDiffs) * 100
		}
	}

	result.Grade = scoreToGrade(result.ReproScore)
	result.Label = scoreToLabel(result.ReproScore)
	result.Color = scoreToColor(result.ReproScore)

	return result, nil
}

// GenerateBadge generates an SVG badge for the score.
func (e *DefaultEngine) GenerateBadge(result *types.ScoreResult) (string, error) {
	svg := generateBadgeSVG(result.ReproScore, result.Label, result.Color)
	return svg, nil
}

func scoreToGrade(score int) string {
	switch {
	case score == 100:
		return "A+"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 50:
		return "D"
	default:
		return "F"
	}
}

func scoreToLabel(score int) string {
	switch {
	case score == 100:
		return "reproducible"
	case score >= 90:
		return "mostly reproducible"
	case score >= 70:
		return "partially reproducible"
	case score >= 50:
		return "low reproducibility"
	default:
		return "not reproducible"
	}
}

func scoreToColor(score int) string {
	switch {
	case score == 100:
		return "#4c1"
	case score >= 90:
		return "#97CA00"
	case score >= 70:
		return "#dfb317"
	case score >= 50:
		return "#fe7d37"
	default:
		return "#e05d44"
	}
}

func generateBadgeSVG(score int, label, color string) string {
	leftText := "repro score"
	rightText := fmt.Sprintf("%d — %s", score, label)
	leftWidth := len(leftText)*7 + 10
	rightWidth := len(rightText)*7 + 10
	totalWidth := leftWidth + rightWidth

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20">
  <linearGradient id="b" x2="0" y2="100%%">
    <stop offset="0" stop-color="#bbb" stop-opacity=".1"/>
    <stop offset="1" stop-opacity=".1"/>
  </linearGradient>
  <clipPath id="a">
    <rect width="%d" height="20" rx="3" fill="#fff"/>
  </clipPath>
  <g clip-path="url(#a)">
    <path fill="#555" d="M0 0h%dv20H0z"/>
    <path fill="%s" d="M%d 0h%dv20H%dz"/>
    <path fill="url(#b)" d="M0 0h%dv20H0z"/>
  </g>
  <g fill="#fff" text-anchor="middle" font-family="DejaVu Sans,Verdana,Geneva,sans-serif" font-size="11">
    <text x="%d" y="15" fill="#010101" fill-opacity=".3">%s</text>
    <text x="%d" y="14">%s</text>
    <text x="%d" y="15" fill="#010101" fill-opacity=".3">%s</text>
    <text x="%d" y="14">%s</text>
  </g>
</svg>`,
		totalWidth,
		totalWidth,
		leftWidth, color, leftWidth, rightWidth, leftWidth,
		totalWidth,
		leftWidth/2, leftText,
		leftWidth/2, leftText,
		leftWidth+rightWidth/2, rightText,
		leftWidth+rightWidth/2, rightText,
	)
}
