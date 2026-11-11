// Package version reports the Iridium release a binary was built with.
package version

import "runtime/debug"

// Module is Iridium's module path.
const Module = "github.com/goiridium/iridium"

// Development is the version of a build that records none for Iridium:
// Iridium built from its own checkout, or a replace directive to a folder.
const Development = "(devel)"

// String returns the Iridium version the running binary was built with, as Go
// recorded it in the build info (for example "v0.1.0-beta.1"), so it needs no
// update at release.
func String() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return Development
	}
	return FromBuildInfo(info)
}

// FromBuildInfo returns the Iridium version info records: the main module's
// when that is Iridium, else its dependency's (or the replacement's).
func FromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return Development
	}
	if info.Main.Path == Module {
		return orDevelopment(info.Main.Version)
	}
	for _, dep := range info.Deps {
		if dep.Path != Module {
			continue
		}
		if dep.Replace != nil {
			return orDevelopment(dep.Replace.Version)
		}
		return orDevelopment(dep.Version)
	}
	return Development
}

func orDevelopment(v string) string {
	if v == "" {
		return Development
	}
	return v
}
