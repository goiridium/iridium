package version

import (
	"runtime/debug"
	"testing"
)

// The start-up banner said v0.0.1 and Version() said 0.1.0, each written by
// hand and both out of date. Both read the version Go records now.
func TestFromBuildInfo(t *testing.T) {
	for name, tc := range map[string]struct {
		info *debug.BuildInfo
		want string
	}{
		"an app's dependency": {&debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v1.2.3"},
			Deps: []*debug.Module{{Path: "example.com/other", Version: "v9.9.9"}, {Path: Module, Version: "v0.1.0-beta.1"}},
		}, "v0.1.0-beta.1"},
		"a replacement with a version": {&debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{{Path: Module, Version: "v0.1.0-alpha.23", Replace: &debug.Module{Path: "example.com/fork", Version: "v0.1.0-fork.1"}}},
		}, "v0.1.0-fork.1"},
		"a replacement with a folder": {&debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app"},
			Deps: []*debug.Module{{Path: Module, Version: "v0.1.0-alpha.23", Replace: &debug.Module{Path: "../iridium"}}},
		}, Development},
		"Iridium's own checkout, tagged":   {&debug.BuildInfo{Main: debug.Module{Path: Module, Version: "v0.1.0-beta.1"}}, "v0.1.0-beta.1"},
		"Iridium's own checkout, untagged": {&debug.BuildInfo{Main: debug.Module{Path: Module}}, Development},
		"no Iridium at all":                {&debug.BuildInfo{Main: debug.Module{Path: "example.com/app"}}, Development},
		"no build info":                    {nil, Development},
	} {
		t.Run(name, func(t *testing.T) {
			if got := FromBuildInfo(tc.info); got != tc.want {
				t.Fatalf("FromBuildInfo = %q, want %q", got, tc.want)
			}
		})
	}
}
