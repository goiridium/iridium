package main

import (
	"fmt"
	"go/ast"
	"strings"
)

// refsImport is the package the generated refs are built with.
const refsImport = "github.com/goiridium/iridium/core/ref"

// maxRefDepth bounds how many structs deep the generated refs reach.
const maxRefDepth = 3

// refsGenerator writes the f refs: one variable per field of the model that
// names it without a string, private to the package they are generated in, typed by the compiler from the field's address
// (ref.Addr). It reads the struct from the source file alone, so it reaches
// the structs declared there: a field whose type is declared elsewhere (an
// embedded gorm.Model, a struct in another file) gets a ref of its own but
// none for its fields. A field whose type the generated file can't write (an
// unexported one, a func) is read as text, with ref.As. It also notes each
// ref's owner and spelled type, for the keys the aliases take (keys.go).
type refsGenerator struct {
	structs map[string]*ast.StructType
	qualify func(typeName string) string
	taken   map[string]bool
	speller *typeSpeller
	keys    keyTypes
	owner   map[string]string // probe variable -> the type it probes, qualified

	probes []string // "refsOrder = ref.Probe[models.Order]()"
	probed map[string]string
	refs   []string // "fTotal = ref.Addr(refsOrder, &refsOrder.Total)"
	names  map[string]string
}

// generateRefs returns the refs section for typeName, and the keys the
// aliases take (see writeKeys).
func generateRefs(file *ast.File, typeName string, qualify func(string) string, taken map[string]bool, speller *typeSpeller) (code, key, boolKey string, err error) {
	g := &refsGenerator{
		structs: map[string]*ast.StructType{},
		qualify: qualify,
		taken:   taken,
		speller: speller,
		owner:   map[string]string{},
		probed:  map[string]string{},
		names:   map[string]string{},
	}
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gen.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.TypeParams == nil {
					if st, ok := ts.Type.(*ast.StructType); ok {
						g.structs[ts.Name.Name] = st
					}
				}
			}
		}
	}
	probe, err := g.probe(typeName)
	if err != nil {
		return "", "", "", err
	}
	if err := g.walk(typeName, "", probe, probe, 0, map[string]bool{typeName: true}, g.promotion(typeName)); err != nil {
		return "", "", "", err
	}

	var w strings.Builder
	w.WriteString("/*########*/\n/*# Refs #*/\n/*########*/\n")
	fmt.Fprintf(&w, "// The f refs name %s's fields without strings, each typed with its field's\n", typeName)
	w.WriteString("// Go type: FormInput(fName), TextColumn(fCustomerName), ctx.Get(fTotal).\n")
	w.WriteString("// A repeater's row fields are named on the row's type, as its Schema names\n")
	w.WriteString("// them: fLinesName is the Name of a row of Lines.\n\n")
	// One declaration each, so prune:aliases keeps only the refs an app uses
	// and the probes they read.
	for _, p := range g.probes {
		w.WriteString("var " + p + "\n")
	}
	w.WriteString("\n")
	for _, r := range g.refs {
		w.WriteString("var " + r + "\n")
	}
	if key, boolKey, err = writeKeys(&w, typeName, &g.keys, speller, taken); err != nil {
		return "", "", "", err
	}
	return w.String(), key, boolKey, nil
}

// probe returns the variable holding ref.Probe for the struct typeName.
func (g *refsGenerator) probe(typeName string) (string, error) {
	if name, ok := g.probed[typeName]; ok {
		return name, nil
	}
	name := "refs" + typeName
	if g.taken[name] {
		return "", fmt.Errorf("refs: the package already declares %s", name)
	}
	g.probed[typeName] = name
	g.probes = append(g.probes, fmt.Sprintf("%s = ref.Probe[%s]()", name, g.qualify(typeName)))
	g.owner[name] = g.qualify(typeName)
	g.keys.addOwner(g.qualify(typeName))
	return name, nil
}

// promotion is how Go promotes the fields of a struct's embedded structs.
type promotion struct {
	depths map[string]int // see selectors
	depth  int            // of the struct whose fields are walked
}

func (g *refsGenerator) promotion(typeName string) promotion {
	return promotion{depths: g.speller.selectors(g.speller.model.pkg.types[typeName])}
}

// walk adds a ref for each exported field of the struct typeName, reached
// from the probe as expr, named f + prefix + the field's name. It leaves out
// an embedded struct's field that expr.Name doesn't select, one an outer
// field or method hides: a ref's path can't name it either.
func (g *refsGenerator) walk(typeName, prefix, probe, expr string, depth int, onPath map[string]bool, promoted promotion) error {
	st := g.structs[typeName]
	for _, field := range st.Fields.List {
		inner, row := g.structOf(field.Type)
		if len(field.Names) == 0 {
			// An embedded struct's fields are promoted: reached and named
			// without the embedded struct's name.
			_, pointer := field.Type.(*ast.StarExpr)
			if pointer && !ast.IsExported(baseTypeName(field.Type)) {
				// Nothing can allocate an embedded pointer of an unexported
				// type, so the probe holds nil there.
				continue
			}
			if _, ok := g.structs[inner]; ok && !row && !onPath[inner] {
				onPath[inner] = true
				if err := g.walk(inner, prefix, probe, expr, depth, onPath, promotion{promoted.depths, promoted.depth + 1}); err != nil {
					return err
				}
				delete(onPath, inner)
			}
			continue
		}
		for _, n := range field.Names {
			if !ast.IsExported(n.Name) || promoted.depths[n.Name] != promoted.depth {
				continue
			}
			name := prefix + n.Name
			path := expr + "." + n.Name
			value := fmt.Sprintf("ref.Addr(%s, &%s)", probe, path)
			spelled, ok := g.speller.spell(field.Type)
			if !ok {
				spelled = g.speller.textType(field.Type)
				value = fmt.Sprintf("ref.As[%s](%s)", spelled, value)
			}
			if err := g.add(name, value); err != nil {
				return err
			}
			g.keys.addValue(g.owner[probe], spelled, g.speller.isBool(field.Type))
			if _, ok := g.structs[inner]; !ok || onPath[inner] || depth+1 >= maxRefDepth {
				continue
			}
			if row && !g.speller.samePackage && !ast.IsExported(inner) {
				// The app can't name the rows' type to probe it.
				continue
			}
			onPath[inner] = true
			var err error
			if row {
				// A row's fields are named on the row's type, from its own probe.
				var rowProbe string
				if rowProbe, err = g.probe(inner); err == nil {
					err = g.walk(inner, name, rowProbe, rowProbe, depth+1, onPath, g.promotion(inner))
				}
			} else {
				err = g.walk(inner, name, probe, path, depth+1, onPath, g.promotion(inner))
			}
			delete(onPath, inner)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *refsGenerator) add(name, value string) error {
	v := "f" + name
	if other, ok := g.names[v]; ok {
		return fmt.Errorf("refs: %s names both %s and %s; rename one of the fields", v, other, value)
	}
	if g.taken[v] {
		return fmt.Errorf("refs: the package already declares %s", v)
	}
	g.names[v] = value
	g.refs = append(g.refs, v+" = "+value)
	return nil
}

// structOf returns the name of the struct a field's type is, through a
// pointer, and for a slice or array of it, that it names a repeater's rows.
// It reads a slice type the model's package names (type Lines []Line), and an
// alias, as what they are declared as.
func (g *refsGenerator) structOf(expr ast.Expr) (name string, row bool) {
	for range 16 {
		switch t := expr.(type) {
		case *ast.StarExpr:
			expr = t.X
		case *ast.ArrayType:
			if row {
				return "", false
			}
			row = true
			expr = t.Elt
		case *ast.Ident:
			d, ok := g.speller.model.pkg.types[t.Name]
			if !ok {
				return t.Name, row
			}
			_, isStruct := d.spec.Type.(*ast.StructType)
			_, isList := d.spec.Type.(*ast.ArrayType)
			if isStruct || !isList && !d.isAlias() {
				return t.Name, row
			}
			expr = d.spec.Type
		default:
			return "", false
		}
	}
	return "", false
}
