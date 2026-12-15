package templates

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// exportedFuncs returns the exported top-level functions of the package in dir.
func exportedFuncs(t *testing.T, dir string) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]bool{}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				funcs[fn.Name.Name] = true
			}
		}
	}
	return funcs
}

// The file `iridium init` writes must compile: every middleware it names has
// to exist in network/middleware.
func TestAdminPanelTemplateNamesExistingMiddleware(t *testing.T) {
	source, err := format.Source([]byte(AdminPanelTemplate))
	if err != nil {
		t.Fatalf("the admin panel template is not valid Go: %v", err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "admin_panel.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	middleware := exportedFuncs(t, filepath.Join("..", "..", "..", "network", "middleware"))
	used := 0
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "middleware" {
			used++
			if !middleware[selector.Sel.Name] {
				t.Errorf("the scaffold uses middleware.%s, which network/middleware does not define", selector.Sel.Name)
			}
		}
		return true
	})
	if used == 0 {
		t.Fatal("expected the scaffold to mount middleware")
	}
}

// The scaffold tells the app how to change session renewal on the guard: the
// methods it names have to exist on sessionguard.Guard.
func TestAdminPanelTemplateNamesExistingGuardMethods(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "core", "auth", "sessionguard")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	methods := map[string]bool{}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.IsExported() {
				methods[fn.Name.Name] = true
			}
		}
	}
	for _, method := range []string{"MaxLifetime", "NoRefresh"} {
		if !strings.Contains(AdminPanelTemplate, method+"(") {
			t.Errorf("the scaffold no longer mentions %s", method)
		}
		if !methods[method] {
			t.Errorf("the scaffold names sessionguard's %s, which Guard does not define", method)
		}
	}
}
