package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/momosuke/reprodoctor/internal/orchestrator"
	"github.com/momosuke/reprodoctor/internal/types"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [context]",
	Short: "Run full reproducibility diagnosis",
	Long: `Build the same Dockerfile twice, compare OCI images, classify differences,
and generate a fix report with a reproducibility score.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runRun,
}

var (
	runDockerfile string
	runBuilder    string
	runFormat     string
	runOutput     string
	runThreshold  int
	runDelay      string
	runNoCleanup  bool
	runVerbose    bool
	runBuildArgs  []string
	runPlatform   string
)

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().StringVarP(&runDockerfile, "dockerfile", "f", "Dockerfile", "Path to Dockerfile")
	runCmd.Flags().StringVarP(&runBuilder, "builder", "b", "buildkit", "Builder (buildkit, docker)")
	runCmd.Flags().StringVar(&runFormat, "format", "markdown", "Output format (markdown, json)")
	runCmd.Flags().StringVarP(&runOutput, "output", "o", "-", "Output file (- for stdout)")
	runCmd.Flags().IntVarP(&runThreshold, "threshold", "t", 0, "Score threshold (exit 1 if below)")
	runCmd.Flags().StringVar(&runDelay, "delay", "0s", "Delay between builds")
	runCmd.Flags().BoolVar(&runNoCleanup, "no-cleanup", false, "Don't remove built images")
	runCmd.Flags().BoolVarP(&runVerbose, "verbose", "v", false, "Verbose output")
	runCmd.Flags().StringArrayVar(&runBuildArgs, "build-arg", nil, "Build arguments (KEY=VALUE)")
	runCmd.Flags().StringVar(&runPlatform, "platform", "", "Target platform")
}

func runRun(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	buildContext := "."
	if len(args) > 0 {
		buildContext = args[0]
	}

	buildArgs := parseBuildArgs(runBuildArgs)

	orch := orchestrator.New()

	req := orchestrator.RunRequest{
		BuildReq: types.BuildRequest{
			Dockerfile: runDockerfile,
			Context:    buildContext,
			Builder:    runBuilder,
			BuildArgs:  buildArgs,
			Platform:   runPlatform,
			NoCache:    true,
		},
		Format:    runFormat,
		Output:    runOutput,
		Threshold: runThreshold,
		Verbose:   runVerbose,
	}

	result, err := orch.Run(ctx, req)
	if err != nil {
		return err
	}

	if err := writeOutput(result.Report, runOutput); err != nil {
		return err
	}

	if runThreshold > 0 && result.Score.ReproScore < runThreshold {
		return fmt.Errorf("repro score %d is below threshold %d", result.Score.ReproScore, runThreshold)
	}

	return nil
}

func parseBuildArgs(args []string) map[string]string {
	result := make(map[string]string)
	for _, arg := range args {
		parts := splitFirst(arg, "=")
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}
	return result
}

func splitFirst(s, sep string) []string {
	idx := -1
	for i := 0; i < len(s); i++ {
		if s[i] == sep[0] {
			idx = i
			break
		}
	}
	if idx < 0 {
		return []string{s}
	}
	return []string{s[:idx], s[idx+1:]}
}

func writeOutput(content, output string) error {
	if output == "-" || output == "" {
		fmt.Print(content)
		return nil
	}
	return os.WriteFile(output, []byte(content), 0644)
}
