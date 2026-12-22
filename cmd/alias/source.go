package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Declarations //

// sourcePackage is a package whose type declarations the generator reads:
// the model's, or one its fields' types come from.
type sourcePackage struct {
	path  string // its import path
	name  string
	types map[string]typeDecl
	// methods are the names of each type's methods.
	methods map[string][]string
}

// typeDecl is a type's declaration and where it stands.
type typeDecl struct {
	spec *ast.TypeSpec
	in   scope
}

// isAlias reports whether the declaration only names another type, with no
// parameters of its own.
func (d typeDecl) isAlias() bool {
	return d.spec.Assign.IsValid() && d.spec.TypeParams == nil
}

// scope is where a type expression stands: an identifier in it is a type of
// pkg, and pkg.Name one of a package file imports.
type scope struct {
	pkg  *sourcePackage
	file *ast.File
}

// readPackage reads the type declarations of the package in dir: those of
// the files a build here compiles, without its tests. A file that doesn't
// parse is left out.
func readPackage(dir, path string) *sourcePackage {
	pkg := &sourcePackage{path: path, types: map[string]typeDecl{}, methods: map[string][]string{}}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return pkg
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if built, err := build.Default.MatchFile(dir, name); err != nil || !built {
			continue
		}
		if file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution); err == nil {
			pkg.add(file)
		}
	}
	return pkg
}

func (p *sourcePackage) add(file *ast.File) {
	p.name = file.Name.Name
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts := spec.(*ast.TypeSpec)
				p.types[ts.Name.Name] = typeDecl{spec: ts, in: scope{pkg: p, file: file}}
			}
		case *ast.FuncDecl:
			if d.Recv != nil && len(d.Recv.List) == 1 {
				if on := baseTypeName(d.Recv.List[0].Type); on != "" {
					p.methods[on] = append(p.methods[on], d.Name.Name)
				}
			}
		}
	}
}

// baseTypeName returns the name of the type expr names, through a pointer and
// without its package and arguments: what an embedded field is called.
func baseTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return baseTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return baseTypeName(t.X)
	case *ast.IndexListExpr:
		return baseTypeName(t.X)
	}
	return ""
}

// packageReader reads the packages the model's file reaches, once each.
type packageReader struct {
	// dir is the model's package directory, whose module gives the versions
	// of the packages it imports.
	dir  string
	read map[string]*sourcePackage
}

// load returns the package at an import path, or nil when it can't be found.
func (r *packageReader) load(path string) *sourcePackage {
	pkg, ok := r.read[path]
	if !ok {
		if found, err := build.Import(path, r.dir, build.FindOnly); err == nil {
			pkg = readPackage(found.Dir, path)
		}
		r.read[path] = pkg
	}
	return pkg
}

// importPath returns the path of the import a file names name: by the name
// it gives it, the name the path most likely has, or the one its package
// declares.
func (r *packageReader) importPath(file *ast.File, name string) (string, bool) {
	var unnamed []string
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path == "C" {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == name {
				return path, true
			}
			continue
		}
		if guessPackageName(path) == name {
			return path, true
		}
		unnamed = append(unnamed, path)
	}
	for _, path := range unnamed {
		if pkg := r.load(path); pkg != nil && pkg.name == name {
			return path, true
		}
	}
	return "", false
}

// declaration returns the declaration of the type expr names, an identifier
// or pkg.Name, or false for a predeclared type and one it can't find.
func (r *packageReader) declaration(expr ast.Expr, in scope) (typeDecl, bool) {
	switch t := expr.(type) {
	case *ast.Ident:
		d, ok := in.pkg.types[t.Name]
		return d, ok
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return typeDecl{}, false
		}
		path, ok := r.importPath(in.file, pkg.Name)
		if !ok {
			return typeDecl{}, false
		}
		if imported := r.load(path); imported != nil {
			d, ok := imported.types[t.Sel.Name]
			return d, ok
		}
	}
	return typeDecl{}, false
}

// structType returns the struct a type is declared as, by way of the types it
// is declared from, and where it stands.
func (r *packageReader) structType(d typeDecl) (*ast.StructType, scope, bool) {
	for range 16 {
		if st, ok := d.spec.Type.(*ast.StructType); ok {
			return st, d.in, true
		}
		next, ok := r.declaration(d.spec.Type, d.in)
		if !ok {
			break
		}
		d = next
	}
	return nil, scope{}, false
}

// ambiguous is the depth of a name that a struct's embedded structs give it
// twice: Go selects neither.
const ambiguous = -1

// selectors returns how many embedded structs deep Go finds each field and
// method of the struct d: a name is the shallowest that has it, which hides
// those of the structs embedded beneath.
func (r *packageReader) selectors(d typeDecl) map[string]int {
	type embedded struct {
		decl  typeDecl
		times int
	}
	found := map[string]int{}
	seen := map[*ast.TypeSpec]bool{d.spec: true}
	level := map[*ast.TypeSpec]embedded{d.spec: {d, 1}}
	for depth := 0; len(level) > 0; depth++ {
		names := map[string]int{}
		next := map[*ast.TypeSpec]embedded{}
		for _, e := range level {
			for _, method := range e.decl.in.pkg.methods[e.decl.spec.Name.Name] {
				names[method] += e.times
			}
			st, in, ok := r.structType(e.decl)
			if !ok {
				continue
			}
			for _, field := range st.Fields.List {
				for _, n := range field.Names {
					names[n.Name] += e.times
				}
				if len(field.Names) > 0 {
					continue
				}
				names[baseTypeName(field.Type)] += e.times
				if inner, ok := r.embedded(field.Type, in); ok && !seen[inner.spec] {
					next[inner.spec] = embedded{inner, next[inner.spec].times + e.times}
				}
			}
		}
		for name, times := range names {
			if _, ok := found[name]; ok {
				continue
			}
			found[name] = depth
			if times > 1 {
				found[name] = ambiguous
			}
		}
		for spec := range next {
			seen[spec] = true
		}
		level = next
	}
	return found
}

// embedded returns the declaration of an embedded field's type.
func (r *packageReader) embedded(expr ast.Expr, in scope) (typeDecl, bool) {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch t := expr.(type) {
	case *ast.IndexExpr:
		expr = t.X
	case *ast.IndexListExpr:
		expr = t.X
	}
	d, ok := r.declaration(expr, in)
	for range 16 {
		if !ok || !d.isAlias() {
			break
		}
		d, ok = r.declaration(d.spec.Type, d.in)
	}
	return d, ok
}
