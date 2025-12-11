package util

import (
	"path/filepath"
)

// ValidateFileNameOnly ensures a file name provided has no pathing. True -> safe & valid
func ValidateFileNameOnly(path string) bool {
	return filepath.Base(filepath.Clean(path)) == path
}
