package route_access_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// module is the repository, from this package's folder.
const module = "../../.."

// unused are the functions that register routes and that nothing in Iridium
// calls, so the app has none of theirs.
var unused = map[string]string{
	"core/form/form_net.go RegisterRoutesWithView": "the routes of RegisterRoutes, which is in the table, with another view",
}

// A route that only some option registers isn't there to be missed by
// TestEveryRouteIsInTheTable when the app doesn't use that option. So every
// line of Iridium's source that registers a route must have run for the app.
func TestTheAppHasEveryKindOfRoute(t *testing.T) {
	s := theSite()
	found := 0
	err := filepath.WalkDir(module, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			// The mux wrappers pass on what others register.
			if path != module && (strings.HasPrefix(name, ".") || slices.Contains([]string{"node_modules", "test", "testdata", "wrapper"}, name)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(source, []byte(".Handle")) {
			return err
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, source, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(module, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		for _, declared := range file.Decls {
			function := ""
			if f, ok := declared.(*ast.FuncDecl); ok {
				function = f.Name.Name
			}
			ast.Inspect(declared, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || !registers(call) {
					return true
				}
				found++
				from, to := files.Position(call.Pos()).Line, files.Position(call.End()).Line
				if unused[relative+" "+function] == "" && !s.ran(relative, from, to) {
					t.Errorf("%s:%d registers a route that no route of the app comes from. Use what registers it in newSite, and say in everyRoute who may reach it.", relative, from)
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal("found no source that registers a route")
	}
}

// registers tells whether call registers a route with a mux.
func registers(call *ast.CallExpr) bool {
	method, ok := call.Fun.(*ast.SelectorExpr)
	return ok && (method.Sel.Name == "Handle" || method.Sel.Name == "HandleFunc")
}

// ran tells whether one of a file's lines, from and to included, registered a
// route of the app.
func (s *site) ran(file string, from, to int) bool {
	for line := from; line <= to; line++ {
		if s.calls[callSite(file, line)] {
			return true
		}
	}
	return false
}

func callSite(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }

// observe keeps a pattern and the lines of Iridium's source that registered it.
func (s *site) observe(pattern string) {
	s.routes = append(s.routes, pattern)
	var callers [64]uintptr
	frames := runtime.CallersFrames(callers[:runtime.Callers(2, callers[:])])
	for {
		frame, more := frames.Next()
		if file, ok := strings.CutPrefix(frame.File, sourceRoot); ok {
			s.calls[callSite(file, frame.Line)] = true
		}
		if !more {
			return
		}
	}
}

// sourceRoot is what the path of each of Iridium's files starts with in a call
// stack.
var sourceRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	return strings.TrimSuffix(file, "test/integration/route_access/sources_test.go")
}()
