package cmd

import (
	"fmt"
	"os"

	"github.com/m-usmanashraf/mcp-get/internal/registry"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search the MCP registry",
	Long:  `Search for available MCP servers in the mcp-get registry.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := args[0]

		reg, err := registry.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		results := reg.Search(query)

		if len(results) == 0 {
			fmt.Printf("No servers found matching %q.\n", query)
			fmt.Println("Try `mcp-get search` with a different query, or browse all servers with `mcp-get list --available` (coming soon).")
			return
		}

		fmt.Printf("Found %d server(s) matching %q:\n\n", len(results), query)
		for _, server := range results {
			fmt.Printf("  \033[1;36m%s\033[0m\n", server.Name)
			fmt.Printf("    %s\n", server.Description)
			fmt.Printf("    Install: mcp-get install %s\n\n", server.Name)
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
