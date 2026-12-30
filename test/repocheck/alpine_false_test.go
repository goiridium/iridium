package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Alpine removes an attribute bound to false instead of writing "false" (all
// but the four ARIA states it keeps), so a stylesheet rule that matches
// [data-x="false"] on an attribute a template binds with Alpine never applies. A sidebar group's chevron and a paused live
// table's dot were both styled that way, and neither style ever showed.
// The attributes Alpine writes as "false" (attributeShouldntBePreservedIfFalsy).
var alpineKeepsFalse = map[string]bool{"aria-pressed": true, "aria-checked": true, "aria-expanded": true, "aria-selected": true}

func TestNoStyleMatchesAFalseThatAlpineRemoves(t *testing.T) {
	t.Chdir("../..") // the repository root
	css, err := os.ReadFile("static/iridium.css")
	if err != nil {
		t.Fatal(err)
	}
	matchesFalse := map[string]bool{}
	for _, m := range regexp.MustCompile(`\[((?:data|aria)-[a-z0-9-]+)="false"\]`).FindAllStringSubmatch(string(css), -1) {
		matchesFalse[m[1]] = !alpineKeepsFalse[m[1]]
	}
	binding := regexp.MustCompile(`(?:\s:|x-bind:)((?:data|aria)-[a-z0-9-]+)="([^"]*)"`)
	err = filepath.WalkDir("view", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".templ" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range binding.FindAllStringSubmatch(string(src), -1) {
			// A binding that writes the string itself keeps the attribute.
			if matchesFalse[m[1]] && !strings.Contains(m[2], "'false'") {
				t.Errorf(`static/iridium.css matches [%s="false"], but %s binds it with Alpine (%q), which removes it when false: match :not([%s="true"]) instead`, m[1], path, m[2], m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
