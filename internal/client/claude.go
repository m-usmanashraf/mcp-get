package client

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/m-usmanashraf/mcp-get/internal/config"
)

// MCPServerConfig is the format Claude Desktop expects for each server entry.
type MCPServerConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// ClaudeConfig is the top-level shape of claude_desktop_config.json.
// We use map[string]MCPServerConfig for mcpServers because keys are dynamic (server names).
type ClaudeConfig struct {
	MCPServers map[string]MCPServerConfig `json:"mcpServers"`
}

// LoadConfig reads the Claude Desktop config file. If it doesn't exist,
// returns an empty config (not an error) — that's a normal "fresh install" state.
func LoadConfig() (*ClaudeConfig, string, error) {
	path, err := config.ClaudeDesktopConfigPath()
	if err != nil {
		return nil, "", err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// No config yet — return empty struct, we'll create the file on save.
			return &ClaudeConfig{MCPServers: map[string]MCPServerConfig{}}, path, nil
		}
		return nil, path, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg ClaudeConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, path, fmt.Errorf("config file is not valid JSON: %w", err)
	}

	// If mcpServers key was missing entirely, initialize the map.
	if cfg.MCPServers == nil {
		cfg.MCPServers = map[string]MCPServerConfig{}
	}

	return &cfg, path, nil
}

// SaveConfig writes the config back to disk. Creates the parent folder if missing.
// Makes a timestamped backup of the existing file first (if one exists).
func SaveConfig(cfg *ClaudeConfig, path string) error {
	// Ensure the folder exists (e.g. ~/Library/Application Support/Claude/)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Backup existing file if present.
	if _, err := os.Stat(path); err == nil {
		backupPath := fmt.Sprintf("%s.backup-%s", path, time.Now().Format("20060102-150405"))
		if err := copyFile(path, backupPath); err != nil {
			return fmt.Errorf("failed to backup existing config: %w", err)
		}
	}

	// Write with pretty formatting so humans can read the file too.
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// copyFile is a small helper for making backups.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}
