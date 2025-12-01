package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type DriverTemplateConfig struct {
	Name            string `json:"name"`
	Path            string `json:"import_path"`
	SearchQueryName string `json:"search_query_name"`
	SortQueryName   string `json:"sort_query_name"`
	FilterQueryName string `json:"filter_query_name"`
	Generic         bool   `json:"generic"`
}

// internal wrappers to match the JSON hierarchy
type configRoot struct {
	Templates templateSection `json:"templates"`
}

type templateSection struct {
	Drivers []DriverTemplateConfig `json:"drivers"`
}

// ReadDriverTemplateConfig reads the json config from the given path.
func ReadDriverTemplateConfig(path string) ([]DriverTemplateConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(file)

	var root configRoot
	if err := json.NewDecoder(file).Decode(&root); err != nil {
		return nil, err
	}

	return root.Templates.Drivers, nil
}

func GetDefaultTemplateConfig(name string) *DriverTemplateConfig {
	config := map[string]DriverTemplateConfig{
		"gorm": {
			Name:            "gorm",
			Path:            "github.com/iridiumgo/iridium/core/driver/gormdriver",
			SearchQueryName: "gormdriver.GormSearchQuery",
			SortQueryName:   "gormdriver.GormSortQuery",
			FilterQueryName: "gormdriver.GormFilterQuery",
			Generic:         true,
		},
		"array": {
			Name:            "array",
			Path:            "github.com/iridiumgo/iridium/core/driver/arraydriver",
			SearchQueryName: "arraydriver.ArraySearchQuery",
			SortQueryName:   "arraydriver.ArraySortQuery",
			FilterQueryName: "arraydriver.ArrayFilterQuery",
			Generic:         true,
		},
	}
	c, ok := config[name]
	if !ok {
		log.Fatalf("Driver %s not found in default config", name)
		return nil
	}
	return &c
}
