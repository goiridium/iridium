package static

import "embed"

// all: keeps files whose names start with "_", such as the shared chunk
// Vite writes for CommonJS helpers (_commonjsHelpers-<hash>.js).
//
//go:embed all:assets
var FS embed.FS
