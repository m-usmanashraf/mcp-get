package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/m-usmanashraf/mcp-get/internal/client"
	"github.com/m-usmanashraf/mcp-get/internal/registry"
	"github.com/spf13/cobra"
)

var showAvailable bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed MCP servers (or use --available to browse the registry)",
	Long:  `List MCP servers. By default, shows what's installed in Claude Desktop. Use --available to browse all servers in the registry.`,
	Run: func(cmd *cobra.Command, args []string) {
		if showAvailable {
			listAvailable()
		} else {
			listInstalled()
		}
	},
}

func listInstalled() {
	cfg, path, err := client.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading Claude Desktop config: %v\n", err)
		os.Exit(1)
	}

	if len(cfg.MCPServers) == 0 {
		fmt.Println("No MCP servers installed yet.")
		fmt.Println("Try `mcp-get list --available` to browse the registry, or `mcp-get search <query>` to search.")
		return
	}

	names := make([]string, 0, len(cfg.MCPServers))
	for name := range cfg.MCPServers {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Printf("📋 Installed MCP servers (%d):\n\n", len(cfg.MCPServers))
	for _, name := range names {
		server := cfg.MCPServers[name]
		fmt.Printf("  \033[1;36m%s\033[0m\n", name)
		fmt.Printf("    Command: %s %s\n\n", server.Command, strings.Join(server.Args, " "))
	}

	fmt.Printf("Config: %s\n", path)
}

func listAvailable() {
	reg, err := registry.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading registry: %v\n", err)
		os.Exit(1)
	}

	if len(reg.Servers) == 0 {
		fmt.Println("Registry is empty.")
		return
	}

	fmt.Printf("📚 Available MCP servers in the registry (%d):\n\n", len(reg.Servers))
	for _, server := range reg.Servers {
		fmt.Printf("  \033[1;36m%s\033[0m", server.Name)
		if server.RequiresConfig {
			fmt.Printf("  \033[0;33m[requires config]\033[0m")
		}
		fmt.Println()
		fmt.Printf("    %s\n", server.Description)
		fmt.Printf("    Install: mcp-get install %s\n\n", server.Name)
	}
}

func init() {
	listCmd.Flags().BoolVarP(&showAvailable, "available", "a", false, "List all available servers in the registry")
	rootCmd.AddCommand(listCmd)
}
