package util

import (
	"path/filepath"
)

// ValidateFilenameOnly ensures a file name provided has no pathing. True -> safe & valid
func ValidateFilenameOnly(path string) bool {
	return filepath.Base(filepath.Clean(path)) == path
}
