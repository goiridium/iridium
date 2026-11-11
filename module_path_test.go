package iridium

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The module moved from the github.com/iridiumgo organization, whose name
// nobody holds any more: whoever registers it serves the code that an import,
// a go:generate line or a copied example of the old path fetches. The old
// path is put together here so that this file doesn't name it.
var oldModulePath = "github.com/iridiumgo" + "/iridium"

// Files that name the old path on purpose: records of earlier work, and the
// migration guide, which says how an app moves off it.
var mayNameOldModulePath = map[string]bool{
	"AUDIT.md":           true,
	"AUDIT_MIGRATION.md": true,
	"DOCS_ISSUES.md":     true,
}

// Files that can hold a module path: code, generator input, scripts and docs.
var moduleTextExtensions = map[string]bool{
	".go": true, ".templ": true, ".mod": true, ".md": true, ".sh": true, ".txt": true,
	".yml": true, ".yaml": true, ".json": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true,
}

func TestNothingNamesTheOldModulePath(t *testing.T) {
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := declaredModulePath(string(mod)), "github.com/goiridium/iridium"; got != want {
		t.Fatalf("go.mod declares module %q, want %q", got, want)
	}

	var found []string
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != "." && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "node_modules" || name == "test-results" || name == "playwright-report") {
				return filepath.SkipDir
			}
			return nil
		}
		if mayNameOldModulePath[path] || !moduleTextExtensions[filepath.Ext(path)] {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if namesOldModulePath(line) {
				found = append(found, fmt.Sprintf("%s:%d", path, i+1))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		more := ""
		if len(found) > 10 {
			more = fmt.Sprintf(" and %d more lines", len(found)-10)
			found = found[:10]
		}
		t.Fatalf("the old module path %s is still named at %s%s; use github.com/goiridium/iridium",
			oldModulePath, strings.Join(found, ", "), more)
	}
}

// declaredModulePath returns the path of go.mod's module directive.
func declaredModulePath(goMod string) string {
	for line := range strings.SplitSeq(goMod, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

// namesOldModulePath reports whether line names the old module path. The
// icons module, which still has its own path in the old organization, isn't
// it.
func namesOldModulePath(line string) bool {
	for {
		i := strings.Index(line, oldModulePath)
		if i < 0 {
			return false
		}
		line = line[i+len(oldModulePath):]
		if !strings.HasPrefix(line, "-") {
			return true
		}
	}
}
