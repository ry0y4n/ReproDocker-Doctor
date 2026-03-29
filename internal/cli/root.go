// Package cli implements the command-line interface for reprodoctor.
package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "reprodoctor",
	Short: "ReproDocker Doctor — reproducible container image diagnostics",
	Long: `ReproDocker Doctor diagnoses Docker image reproducibility by building
the same Dockerfile twice, comparing the resulting OCI images, classifying
differences, and suggesting fixes.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
