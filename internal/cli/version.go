package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "0.1.0-dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of reprodoctor",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("reprodoctor %s\n", version)
	},
}
