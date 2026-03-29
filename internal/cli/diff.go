package cli

import (
	"context"
	"fmt"

	"github.com/momosuke/reprodoctor/internal/orchestrator"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff <image1> <image2>",
	Short: "Compare two existing OCI images",
	Long:  `Compare two existing OCI images and generate a reproducibility report.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runDiff,
}

var (
	diffFormat    string
	diffOutput    string
	diffThreshold int
)

func init() {
	rootCmd.AddCommand(diffCmd)

	diffCmd.Flags().StringVar(&diffFormat, "format", "markdown", "Output format (markdown, json)")
	diffCmd.Flags().StringVarP(&diffOutput, "output", "o", "-", "Output file (- for stdout)")
	diffCmd.Flags().IntVarP(&diffThreshold, "threshold", "t", 0, "Score threshold (exit 1 if below)")
}

func runDiff(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	orch := orchestrator.New()

	req := orchestrator.DiffRequest{
		Image1:    args[0],
		Image2:    args[1],
		Format:    diffFormat,
		Threshold: diffThreshold,
	}

	result, err := orch.Diff(ctx, req)
	if err != nil {
		return err
	}

	if err := writeOutput(result.Report, diffOutput); err != nil {
		return err
	}

	if diffThreshold > 0 && result.Score.ReproScore < diffThreshold {
		return fmt.Errorf("repro score %d is below threshold %d", result.Score.ReproScore, diffThreshold)
	}

	return nil
}
