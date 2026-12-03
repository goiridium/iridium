package repocheck

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isGenerateDirective reports whether go generate runs line: it reads every
// line of a Go file, strings included, and runs each that starts with
// //go:generate and a space or tab.
func isGenerateDirective(line string) bool {
	return strings.HasPrefix(line, "//go:generate ") || strings.HasPrefix(line, "//go:generate\t")
}

// go generate ./... regenerates this module's *_iridium.go files, so it must
// run only the module's directives. A line of the prune:aliases help text,
// in a string, began with //go:generate, and go generate ./... failed on it.
func TestGoGenerateRunsOnlyTheModulesDirectives(t *testing.T) {
	t.Chdir("../..") // the repository root
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			// tmp/ is the maintainers' ignored scratch space, not part of the repository.
			if path == "tmp" || path != "." && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		// The lines a comment starts with //go:generate, as a directive does.
		inComment := map[int]bool{}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if isGenerateDirective(comment.Text) {
					inComment[fset.Position(comment.Pos()).Line] = true
				}
			}
		}
		for i, line := range strings.Split(string(src), "\n") {
			if isGenerateDirective(strings.TrimSuffix(line, "\r")) && !inComment[i+1] {
				t.Errorf("%s:%d: go generate runs this line, which is not a comment: %s", path, i+1, line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
