package cmd

import (
	"fmt"
	"os"

	"github.com/m-usmanashraf/mcp-get/internal/client"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove [server-name]",
	Short:   "Remove an installed MCP server",
	Long:    `Remove an MCP server from Claude Desktop's configuration.`,
	Aliases: []string{"uninstall", "rm"},
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serverName := args[0]

		// Step 1: Load Claude Desktop's config.
		cfg, path, err := client.LoadConfig()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading Claude Desktop config: %v\n", err)
			os.Exit(1)
		}

		// Step 2: Check if it's actually installed.
		if _, exists := cfg.MCPServers[serverName]; !exists {
			fmt.Fprintf(os.Stderr, "Server %q is not installed.\n", serverName)
			fmt.Fprintf(os.Stderr, "Use `mcp-get list` to see what's currently installed.\n")
			os.Exit(1)
		}

		fmt.Printf("🗑️  Removing %s...\n", serverName)

		// Step 3: Remove it from the map and save.
		delete(cfg.MCPServers, serverName)
		if err := client.SaveConfig(cfg, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\n✅ Successfully removed %s\n", serverName)
		fmt.Printf("   Config: %s\n", path)
		fmt.Printf("\n💡 Restart Claude Desktop for the changes to take effect.\n")
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
