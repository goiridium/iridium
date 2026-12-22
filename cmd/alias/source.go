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
	pkg := &sourcePackage{path: path, types: map[string]typeDecl{}}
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
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.TYPE {
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				p.types[ts.Name.Name] = typeDecl{spec: ts, in: scope{pkg: p, file: file}}
			}
		}
	}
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
