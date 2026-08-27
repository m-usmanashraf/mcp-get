package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mcp-get",
	Short: "The package manager for MCP servers",
	Long: `mcp-get is a simple, cross-platform CLI for installing and managing
Model Context Protocol (MCP) servers.

Think of it as apt-get, but for MCP. One command to install any server,
automatically configured for your MCP client.`,
}

// Execute runs the root command. Called by main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
