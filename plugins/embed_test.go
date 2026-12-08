package plugins

import (
	"bytes"
	"testing"
)

func TestBundledRegistryCanLoadEveryPlugin(t *testing.T) {
	entries, err := FetchRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("bundled registry is empty")
	}
	for _, entry := range entries {
		t.Run(entry.Name, func(t *testing.T) {
			if entry.URL != "" {
				return
			}
			data, err := FetchPlugin(entry)
			if err != nil {
				t.Fatal(err)
			}
			if len(bytes.TrimSpace(data)) == 0 {
				t.Fatalf("%s is empty", entry.File)
			}
		})
	}
}
