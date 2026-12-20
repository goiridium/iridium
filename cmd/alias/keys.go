package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Typed keys //

// The aliases that name a field take a key: a string, or a ref. With refs,
// the generator writes the key as a union of string and every ref type the
// form's model and its row types can have, so the compiler refuses a ref on
// another model, or a switch's ref to a field that isn't a bool. A string is
// never checked by the compiler: the form checks it when it is built.
//
// A union lists types, so the generator spells the field types it reads in
// the model's file, and adds the basic types a field the generator can't see
// (an embedded gorm.Model's CreatedAt) is likely to have.

// basicKeyTypes are the value types every owner's refs may have, besides the
// field types the generator reads: those of fields declared outside the
// model's file, which a ref made with ref.Of may still name.
var basicKeyTypes = []string{
	"bool", "string",
	"int", "int8", "int16", "int32", "int64",
	"uint", "uint8", "uint16", "uint32", "uint64",
	"float32", "float64",
}

// universeTypes are the predeclared types, spelled as they are anywhere.
var universeTypes = map[string]string{
	"bool": "bool", "string": "string", "error": "error", "any": "any",
	"int": "int", "int8": "int8", "int16": "int16", "int32": "int32", "int64": "int64",
	"uint": "uint", "uint8": "uint8", "uint16": "uint16", "uint32": "uint32", "uint64": "uint64",
	"uintptr": "uintptr", "float32": "float32", "float64": "float64",
	"complex64": "complex64", "complex128": "complex128",
	// byte and rune are uint8 and int32: a union that held both would repeat
	// a type, which doesn't compile.
	"byte": "uint8", "rune": "int32",
}

// keyTypes collects what the key unions list.
type keyTypes struct {
	owners []string            // qualified, in the order found
	values map[string][]string // owner -> its fields' spelled types, without repeats
	bools  map[string][]string // owner -> the types a switch's ref may have
	// unspelled names a field whose type the generator couldn't spell; the
	// aliases then take any string type, as without refs.
	unspelled string
}

func (k *keyTypes) addOwner(owner string) {
	if k.values == nil {
		k.values, k.bools = map[string][]string{}, map[string][]string{}
	}
	if !slices.Contains(k.owners, owner) {
		k.owners = append(k.owners, owner)
	}
}

func (k *keyTypes) addValue(owner, spelled string, isBool bool) {
	if !slices.Contains(k.values[owner], spelled) {
		k.values[owner] = append(k.values[owner], spelled)
	}
	if isBool && !slices.Contains(k.bools[owner], spelled) {
		k.bools[owner] = append(k.bools[owner], spelled)
	}
}

// typeSpeller spells a field's type from the model's file as the generated
// file must write it.
type typeSpeller struct {
	file *ast.File
	// local are the types the model's file declares: an alias's target, or
	// nil for a defined type. underlying holds a defined type's underlying
	// type when it is an identifier (type Status string).
	local      map[string]ast.Expr
	underlying map[string]string
	// samePackage is whether the generated file is in the model's package,
	// where an unexported type can be named.
	samePackage bool
	qualify     func(name string) string
	// importAs returns the name the generated file imports path as, adding
	// the import if it has none.
	importAs func(path, name string) string
	// dotImport is whether the file imports a package with ".", whose types
	// an identifier may name.
	dotImport bool
}

func newTypeSpeller(file *ast.File, samePackage bool, qualify func(string) string, importAs func(path, name string) string) *typeSpeller {
	s := &typeSpeller{
		file:        file,
		local:       map[string]ast.Expr{},
		underlying:  map[string]string{},
		samePackage: samePackage,
		qualify:     qualify,
		importAs:    importAs,
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.Assign.IsValid() && ts.TypeParams == nil {
				s.local[ts.Name.Name] = ts.Type
				continue
			}
			s.local[ts.Name.Name] = nil
			if ident, ok := ts.Type.(*ast.Ident); ok {
				s.underlying[ts.Name.Name] = ident.Name
			}
		}
	}
	for _, imp := range file.Imports {
		if imp.Name != nil && imp.Name.Name == "." {
			s.dotImport = true
		}
	}
	return s
}

// spell returns how the generated file writes expr, or false when it can't:
// a type it can't reach (unexported in another package), or one it can't be
// sure of.
func (s *typeSpeller) spell(expr ast.Expr) (string, bool) {
	return s.spellDepth(expr, 0)
}

func (s *typeSpeller) spellDepth(expr ast.Expr, depth int) (string, bool) {
	if depth > 16 {
		return "", false
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if target, ok := s.local[t.Name]; ok {
			if target != nil {
				// An alias is the type it stands for: listing both would
				// repeat a type.
				return s.spellDepth(target, depth+1)
			}
			if !s.samePackage && !ast.IsExported(t.Name) {
				return "", false
			}
			return s.qualify(t.Name), true
		}
		if spelled, ok := universeTypes[t.Name]; ok {
			return spelled, true
		}
		// A type declared in another file of the model's package, unless a
		// dot import could have brought it.
		if s.dotImport || (!s.samePackage && !ast.IsExported(t.Name)) {
			return "", false
		}
		return s.qualify(t.Name), true
	case *ast.StarExpr:
		elem, ok := s.spellDepth(t.X, depth+1)
		return "*" + elem, ok
	case *ast.ArrayType:
		elem, ok := s.spellDepth(t.Elt, depth+1)
		if !ok {
			return "", false
		}
		if t.Len == nil {
			return "[]" + elem, true
		}
		if lit, isLit := t.Len.(*ast.BasicLit); isLit && lit.Kind == token.INT {
			return "[" + lit.Value + "]" + elem, true
		}
		return "", false
	case *ast.MapType:
		key, ok := s.spellDepth(t.Key, depth+1)
		if !ok {
			return "", false
		}
		value, ok := s.spellDepth(t.Value, depth+1)
		return "map[" + key + "]" + value, ok
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		path, ok := s.importPath(pkg.Name)
		if !ok {
			return "", false
		}
		return s.importAs(path, pkg.Name) + "." + t.Sel.Name, true
	case *ast.IndexExpr:
		return s.spellGeneric(t.X, []ast.Expr{t.Index}, depth)
	case *ast.IndexListExpr:
		return s.spellGeneric(t.X, t.Indices, depth)
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return "any", true
		}
	}
	return "", false
}

func (s *typeSpeller) spellGeneric(base ast.Expr, args []ast.Expr, depth int) (string, bool) {
	spelled, ok := s.spellDepth(base, depth+1)
	if !ok {
		return "", false
	}
	parts := make([]string, len(args))
	for i, arg := range args {
		if parts[i], ok = s.spellDepth(arg, depth+1); !ok {
			return "", false
		}
	}
	return spelled + "[" + strings.Join(parts, ", ") + "]", true
}

// importPath finds the import the model's file names name.
func (s *typeSpeller) importPath(name string) (string, bool) {
	for _, imp := range s.file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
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
	}
	return "", false
}

var versionElement = regexp.MustCompile(`^v[0-9]+$`)

// guessPackageName is the name a package at path most likely declares: its
// last element, without a version (yaml.v3, /v2) or a go- prefix.
func guessPackageName(path string) string {
	elements := strings.Split(path, "/")
	name := elements[len(elements)-1]
	if versionElement.MatchString(name) && len(elements) > 1 {
		name = elements[len(elements)-2]
	}
	if dot := strings.Index(name, "."); dot > 0 {
		name = name[:dot]
	}
	name = strings.TrimPrefix(name, "go-")
	name = strings.TrimSuffix(name, "-go")
	return strings.ReplaceAll(name, "-", "_")
}

// isBool reports whether expr is a bool, or a type over one, through a
// pointer.
func (s *typeSpeller) isBool(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	for range 8 {
		if ident.Name == "bool" {
			return true
		}
		if target, ok := s.local[ident.Name]; ok && target != nil {
			if next, ok := target.(*ast.Ident); ok {
				ident = next
				continue
			}
			return false
		}
		under, ok := s.underlying[ident.Name]
		if !ok {
			return false
		}
		ident = &ast.Ident{Name: under}
	}
	return false
}

// writeKeys writes the key unions for typeName, and returns their names: the
// key every alias that names a field takes, and a switch's. With a field
// whose type it can't spell, it writes none and both are ref.Key.
func writeKeys(w *strings.Builder, typeName string, k *keyTypes, speller *typeSpeller, taken map[string]bool) (key, boolKey string, err error) {
	if k.unspelled != "" {
		fmt.Fprintf(w, "\n// The aliases take any string type, as without refs: the generator can't\n// write the type of %s, so it can't list the refs they take.\n", k.unspelled)
		return "ref.Key", "ref.Key", nil
	}
	key, boolKey = typeName+"Key", typeName+"BoolKey"
	for _, name := range []string{key, boolKey} {
		if taken[name] {
			return "", "", fmt.Errorf("refs: the package already declares %s", name)
		}
	}
	basics := []string{"[]string"}
	for _, basic := range append(slices.Clone(basicKeyTypes), speller.importAs("time", "time")+".Time") {
		basics = append(basics, basic, "*"+basic)
	}
	union := func(listed map[string][]string, extra []string) string {
		var b strings.Builder
		b.WriteString("string")
		for _, owner := range k.owners {
			values := slices.Clone(listed[owner])
			for _, value := range extra {
				if !slices.Contains(values, value) {
					values = append(values, value)
				}
			}
			for _, value := range values {
				fmt.Fprintf(&b, " |\n\t\tref.Ref[%s, %s]", owner, value)
			}
		}
		return b.String()
	}
	fmt.Fprintf(w, "\n// %s is what the aliases take to name a field: a string, which the\n", key)
	w.WriteString("// form or table checks when it is built, or a ref, which the compiler\n")
	w.WriteString("// checks is on one of these types, and of a type its fields have:\n")
	fmt.Fprintf(w, "// %s. A ref made with ref.Of on a field of a type not\n", strings.Join(k.owners, ", "))
	w.WriteString("// listed passes as its String().\n")
	fmt.Fprintf(w, "type %s interface {\n\t%s\n}\n", key, union(k.values, basics))
	fmt.Fprintf(w, "\n// %s is %s for a switch: a ref must name a bool.\n", boolKey, key)
	fmt.Fprintf(w, "type %s interface {\n\t%s\n}\n", boolKey, union(k.bools, []string{"bool", "*bool"}))
	return key, boolKey, nil
}
