package registry

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Server represents a single MCP server entry in the registry.
type Server struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Runtime        string `json:"runtime"`
	Package        string `json:"package"`
	Homepage       string `json:"homepage"`
	RequiresConfig bool   `json:"requiresConfig"`
}

// Registry is the full registry structure.
type Registry struct {
	Version string   `json:"version"`
	Servers []Server `json:"servers"`
}

// RegistrySource is where we fetch the registry from.
// For local development, point this at the local file.
// Later, this will be a URL like "https://raw.githubusercontent.com/m-usmanashraf/mcp-get-registry/main/servers.json"
var RegistrySource = "https://raw.githubusercontent.com/m-usmanashraf/mcp-get-registry/main/servers.json"

// Load reads the registry from either a local file or a URL, depending on RegistrySource.
func Load() (*Registry, error) {
	var data []byte
	var err error

	if strings.HasPrefix(RegistrySource, "http://") || strings.HasPrefix(RegistrySource, "https://") {
		data, err = fetchFromURL(RegistrySource)
	} else {
		data, err = os.ReadFile(RegistrySource)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load registry: %w", err)
	}

	var reg Registry
	if err := json.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("failed to parse registry: %w", err)
	}

	return &reg, nil
}

// fetchFromURL downloads the registry JSON over HTTP with a timeout.
func fetchFromURL(url string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry returned status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// Search filters servers by a case-insensitive substring match against name or description.
func (r *Registry) Search(query string) []Server {
	query = strings.ToLower(query)
	var results []Server

	for _, server := range r.Servers {
		if strings.Contains(strings.ToLower(server.Name), query) ||
			strings.Contains(strings.ToLower(server.Description), query) {
			results = append(results, server)
		}
	}

	return results
}

// Find returns a server by exact name match, or nil if not found.
func (r *Registry) Find(name string) *Server {
	for i, server := range r.Servers {
		if server.Name == name {
			return &r.Servers[i]
		}
	}
	return nil
}
