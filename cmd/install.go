package cmd

import (
	"fmt"
	"os"

	"github.com/m-usmanashraf/mcp-get/internal/client"
	"github.com/m-usmanashraf/mcp-get/internal/registry"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install [server-name]",
	Short: "Install an MCP server",
	Long:  `Install an MCP server and automatically configure it for Claude Desktop.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		serverName := args[0]

		// Step 1: Look up the server in the registry.
		reg, err := registry.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading registry: %v\n", err)
			os.Exit(1)
		}

		server := reg.Find(serverName)
		if server == nil {
			fmt.Fprintf(os.Stderr, "Server %q not found in registry.\n", serverName)
			fmt.Fprintf(os.Stderr, "Try `mcp-get search %s` to find similar servers.\n", serverName)
			os.Exit(1)
		}

		fmt.Printf("📦 Installing %s...\n", server.Name)
		fmt.Printf("   %s\n", server.Description)

		// Step 2: Load Claude Desktop's config.
		cfg, path, err := client.LoadConfig()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading Claude Desktop config: %v\n", err)
			os.Exit(1)
		}

		// Step 3: Check if already installed.
		if _, exists := cfg.MCPServers[server.Name]; exists {
			fmt.Printf("⚠️  %s is already installed. Use `mcp-get remove %s` first if you want to reinstall.\n", server.Name, server.Name)
			return
		}

		// Step 4: Build the server config entry based on runtime.
		serverConfig := buildServerConfig(server)

		// Step 5: Add it to the config and save.
		cfg.MCPServers[server.Name] = serverConfig
		if err := client.SaveConfig(cfg, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\n✅ Successfully installed %s\n", server.Name)
		fmt.Printf("   Config: %s\n", path)

		if server.RequiresConfig {
			fmt.Printf("\n⚠️  This server needs additional configuration to work correctly.\n")
			fmt.Printf("   Edit your config file and add required arguments or environment variables.\n")
			fmt.Printf("   See: %s\n", server.Homepage)
		}

		fmt.Printf("\n💡 Restart Claude Desktop for the changes to take effect.\n")
	},
}

// buildServerConfig turns a registry entry into the format Claude Desktop expects.
// Different runtimes need different command/args.
func buildServerConfig(server *registry.Server) client.MCPServerConfig {
	switch server.Runtime {
	case "node":
		return client.MCPServerConfig{
			Command: "npx",
			Args:    []string{"-y", server.Package},
		}
	case "python":
		return client.MCPServerConfig{
			Command: "uvx",
			Args:    []string{server.Package},
		}
	default:
		// Fallback: assume npx-style.
		return client.MCPServerConfig{
			Command: "npx",
			Args:    []string{"-y", server.Package},
		}
	}
}

func init() {
	rootCmd.AddCommand(installCmd)
}
