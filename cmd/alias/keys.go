package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Typed keys //

// The aliases that name a field take a key: a string, or a ref. With refs,
// the generator writes the key as a union of string and every ref type the
// form's model and its row types can have, so the compiler refuses a ref on
// another model, or a switch's ref to a field that isn't a bool. Nothing
// checks a string: one that names no field of the model is a field of its own,
// whose value isn't saved.
//
// A union lists types, each once, so the generator spells the field types it
// reads in the model's file, an alias as the type it stands for, and adds the
// basic types a field the generator can't see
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
	*packageReader
	model scope // the model's file
	// samePackage is whether the generated file is in the model's package,
	// where an unexported type can be named.
	samePackage bool
	qualify     func(name string) string
	// importAs returns the name the generated file imports path as, adding
	// the import if it has none.
	importAs func(path, name string) string
	// output is the import path of the generated file's package.
	output string
}

// textType returns the type to read a field as whose own the generated file
// can't write: a bool, or text as a form or table has it, all of a list's.
func (s *typeSpeller) textType(expr ast.Expr) string {
	if s.isBool(expr) {
		return "bool"
	}
	in := s.model
	for range 16 {
		if _, ok := expr.(*ast.ArrayType); ok {
			return "[]string"
		}
		d, ok := s.declaration(expr, in)
		if !ok {
			break
		}
		expr, in = d.spec.Type, d.in
	}
	return "string"
}

// spell returns how the generated file writes expr, a type in the model's
// file, or false when it can't: a type it can't reach (unexported in another
// package), or one it can't be sure of.
func (s *typeSpeller) spell(expr ast.Expr) (string, bool) {
	// Spell it once without importing anything: a type that can't be spelled
	// would leave the imports of the parts that can, unused.
	importAs := s.importAs
	s.importAs = func(_, name string) string { return name }
	_, ok := s.spellDepth(expr, s.model, 0)
	s.importAs = importAs
	if !ok {
		return "", false
	}
	return s.spellDepth(expr, s.model, 0)
}

// spellDeclared spells a declared type: an alias as the type it stands for,
// since a union that listed both would repeat a type, which doesn't compile.
func (s *typeSpeller) spellDeclared(d typeDecl, depth int) (string, bool) {
	if d.isAlias() {
		if spelled, ok := s.spellDepth(d.spec.Type, d.in, depth+1); ok {
			return spelled, true
		}
	}
	name, pkg := d.spec.Name.Name, d.in.pkg
	if pkg == s.model.pkg {
		return s.qualify(name), s.samePackage || ast.IsExported(name)
	}
	if !ast.IsExported(name) || !s.canImport(pkg.path) {
		return "", false
	}
	return s.importAs(pkg.path, pkg.name) + "." + name, true
}

// canImport reports whether the generated file may import path: an internal
// package only from beneath its parent.
func (s *typeSpeller) canImport(path string) bool {
	elements := strings.Split(path, "/")
	for i := len(elements) - 1; i >= 0; i-- {
		if elements[i] == "internal" {
			parent := strings.Join(elements[:i], "/")
			return parent != "" && (s.output == parent || strings.HasPrefix(s.output, parent+"/"))
		}
	}
	return true
}

func (s *typeSpeller) spellDepth(expr ast.Expr, in scope, depth int) (string, bool) {
	if depth > 16 {
		return "", false
	}
	switch t := expr.(type) {
	case *ast.Ident:
		if d, ok := s.declaration(t, in); ok {
			return s.spellDeclared(d, depth)
		}
		spelled, ok := universeTypes[t.Name]
		return spelled, ok
	case *ast.StarExpr:
		elem, ok := s.spellDepth(t.X, in, depth+1)
		return "*" + elem, ok
	case *ast.ArrayType:
		elem, ok := s.spellDepth(t.Elt, in, depth+1)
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
		key, ok := s.spellDepth(t.Key, in, depth+1)
		if !ok {
			return "", false
		}
		value, ok := s.spellDepth(t.Value, in, depth+1)
		return "map[" + key + "]" + value, ok
	case *ast.SelectorExpr:
		if d, ok := s.declaration(t, in); ok {
			return s.spellDeclared(d, depth)
		}
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		path, ok := s.importPath(in.file, pkg.Name)
		if !ok || !s.canImport(path) {
			return "", false
		}
		return s.importAs(path, pkg.Name) + "." + t.Sel.Name, true
	case *ast.IndexExpr:
		return s.spellGeneric(t.X, []ast.Expr{t.Index}, in, depth)
	case *ast.IndexListExpr:
		return s.spellGeneric(t.X, t.Indices, in, depth)
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return "any", true
		}
	}
	return "", false
}

func (s *typeSpeller) spellGeneric(base ast.Expr, args []ast.Expr, in scope, depth int) (string, bool) {
	spelled, ok := s.spellDepth(base, in, depth+1)
	if !ok {
		return "", false
	}
	parts := make([]string, len(args))
	for i, arg := range args {
		if parts[i], ok = s.spellDepth(arg, in, depth+1); !ok {
			return "", false
		}
	}
	return spelled + "[" + strings.Join(parts, ", ") + "]", true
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

// isBool reports whether expr, a type in the model's file, is a bool or a
// type over one, through a pointer.
func (s *typeSpeller) isBool(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	in := s.model
	for range 16 {
		d, ok := s.declaration(expr, in)
		if !ok {
			ident, ok := expr.(*ast.Ident)
			return ok && ident.Name == "bool"
		}
		expr, in = d.spec.Type, d.in
	}
	return false
}

// unexported returns name as Go writes it unexported: Order is order, SKU sku
// and APIKey apiKey.
func unexported(name string) string {
	runes := []rune(name)
	for i, r := range runes {
		if !unicode.IsUpper(r) || i > 0 && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
			break
		}
		runes[i] = unicode.ToLower(r)
	}
	return string(runes)
}

// writeKeys writes the key unions for typeName, and returns their names: the
// key every alias that names a field takes, and a switch's.
func writeKeys(w *strings.Builder, typeName string, k *keyTypes, speller *typeSpeller, taken map[string]bool) (key, boolKey string, err error) {
	key, boolKey = unexported(typeName)+"Key", unexported(typeName)+"BoolKey"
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
	fmt.Fprintf(w, "\n// %s is what the aliases take to name a field: a string, which nothing\n", key)
	w.WriteString("// checks, or a ref, which the compiler checks is on one of these types, and\n")
	fmt.Fprintf(w, "// of a type its fields have: %s.\n", strings.Join(k.owners, ", "))
	w.WriteString("// A ref made with ref.Of on a field of a type not listed passes as text, with\n")
	w.WriteString("// ref.As[string].\n")
	fmt.Fprintf(w, "type %s interface {\n\t%s\n}\n", key, union(k.values, basics))
	fmt.Fprintf(w, "\n// %s is %s for a switch: a ref must name a bool.\n", boolKey, key)
	fmt.Fprintf(w, "type %s interface {\n\t%s\n}\n", boolKey, union(k.bools, []string{"bool", "*bool"}))
	return key, boolKey, nil
}
