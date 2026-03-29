package cli

import (
	"fmt"
	"os"

	"github.com/momosuke/reprodoctor/internal/score"
	"github.com/momosuke/reprodoctor/internal/types"
	"github.com/spf13/cobra"
)

var badgeCmd = &cobra.Command{
	Use:   "badge",
	Short: "Generate a Repro Score badge SVG",
	Long:  `Generate a shields.io-compatible SVG badge showing the reproducibility score.`,
	RunE:  runBadge,
}

var (
	badgeScore  int
	badgeOutput string
)

func init() {
	rootCmd.AddCommand(badgeCmd)

	badgeCmd.Flags().IntVarP(&badgeScore, "score", "s", -1, "Score value (0-100)")
	badgeCmd.Flags().StringVarP(&badgeOutput, "output", "o", "-", "Output file (- for stdout)")

	badgeCmd.MarkFlagRequired("score")
}

func runBadge(cmd *cobra.Command, args []string) error {
	if badgeScore < 0 || badgeScore > 100 {
		return fmt.Errorf("score must be between 0 and 100")
	}

	scorer := score.NewDefaultEngine()
	result := &types.ScoreResult{
		ReproScore: badgeScore,
	}
	// Fill in grade/label/color
	fullResult, err := scorer.Score(
		&types.StructuredDiff{
			IsIdentical: badgeScore == 100,
			Summary:     types.DiffSummary{TotalBytes: 100, DiffBytes: int64(100 - badgeScore)},
		},
		&types.ClassificationResult{
			Categories: make(map[types.Category][]types.ClassifiedDiff),
			Summary:    types.ClassificationSummary{},
		},
	)
	if err != nil {
		return err
	}
	result.Grade = fullResult.Grade
	result.Label = fullResult.Label
	result.Color = fullResult.Color

	svg, err := scorer.GenerateBadge(result)
	if err != nil {
		return err
	}

	if badgeOutput == "-" || badgeOutput == "" {
		fmt.Print(svg)
		return nil
	}
	return os.WriteFile(badgeOutput, []byte(svg), 0644)
}
