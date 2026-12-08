package plugins

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/dcaceresc/mailrail/internal/httpclient"
)

//go:embed registry.json *.lua
var bundled embed.FS

// PluginEntry represents a single plugin in the registry.
type PluginEntry struct {
	Name              string `json:"name"`
	Title             string `json:"title"`
	Description       string `json:"description"`
	File              string `json:"file"`
	URL               string `json:"url,omitempty"`
	AuthorDisplayName string `json:"author_display_name,omitempty"`
	AuthorVerified    bool   `json:"author_verified,omitempty"`
}

// FetchRegistry loads the registry bundled with this executable.
func FetchRegistry() ([]PluginEntry, error) {
	body, err := bundled.ReadFile("registry.json")
	if err != nil {
		return nil, err
	}

	var entries []PluginEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse registry: %w", err)
	}
	return entries, nil
}

// FetchPlugin downloads a plugin file. If the entry has a URL, it downloads
// from there; otherwise it reads the bundled plugin.
func FetchPlugin(entry PluginEntry) ([]byte, error) {
	url := entry.URL
	if url == "" {
		return bundled.ReadFile(entry.File)
	}

	client := httpclient.New(httpclient.RegistryFetchTimeout)
	resp, err := client.Get(url) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("failed to fetch plugin: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plugin download returned status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
