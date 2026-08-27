package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set at build time via -ldflags. Defaults to "dev" during development.
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of mcp-get",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("mcp-get %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
