package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Mock the config structs locally for the test if they aren't exported from main
// If these are in the "config" package, import them instead.
type TestDriverConfig struct {
	Name            string `json:"name"`
	SearchQueryName string `json:"search_query_name"`
}

type TestConfigRoot struct {
	Templates struct {
		Drivers []TestDriverConfig `json:"drivers"`
	} `json:"templates"`
}

func TestReadDriverTemplateConfig(t *testing.T) {
	// 1. Setup a temporary JSON file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "iridium_test.json")

	content := `{
        "templates": {
            "drivers": [
                {
                    "name": "array",
                    "search_query_name": "TestSearchType",
                    "sort_query_name": "TestSortType"
                }
            ]
        }
    }`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// 2. Open and Decode (Simulating your ReadDriverTemplateConfig logic)
	file, err := os.Open(configPath)
	if err != nil {
		t.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	var root TestConfigRoot
	if err := json.NewDecoder(file).Decode(&root); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	// 3. Assertions
	drivers := root.Templates.Drivers
	if len(drivers) == 0 {
		t.Fatal("Expected drivers to be loaded, but got 0. Check JSON structure matches struct tags.")
	}

	targetDriver := drivers[0]
	if targetDriver.Name != "array" {
		t.Errorf("Expected driver name 'array', got '%s'", targetDriver.Name)
	}

	if targetDriver.SearchQueryName != "TestSearchType" {
		t.Errorf("Expected search query 'TestSearchType', got '%s' (Empty string causes the formatting error)", targetDriver.SearchQueryName)
	}
}
