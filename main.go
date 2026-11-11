package iridium

import "github.com/iridiumgo/iridium/core/version"

// Version returns the Iridium release the running binary was built with, such
// as "v0.1.0-beta.1", read from the build info Go records; "(devel)" when
// Iridium is built from its own checkout without a version.
func Version() string { return version.String() }
