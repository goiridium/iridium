// Package ref names a model's fields without strings. A Ref is the path to a
// field ("Reference", "Customer.Name") together with the type of the model it
// starts from and the type of the value it reaches, so a renamed or retyped
// field fails to compile instead of failing at start-up, and code that reads
// the field through it gets the value as its own type.
//
// A Ref is a string underneath, and every builder that takes a field's name
// takes any string type (Key), so a Ref and a plain string are interchangeable:
//
//	reference := ref.Of(func(o *Order) *string { return &o.Reference })
//	FormInput(reference)   // the same field as FormInput("Reference")
//	TextColumn(ref.Of(func(o *Order) *string { return &o.Customer.Name }))
//
// A repeater's fields are named relative to its row, so they take refs on the
// row's type:
//
//	FormRepeater(ref.Of(func(o *Order) *[]Line { return &o.Lines })).Schema(
//		FormInput(ref.Of(func(l *Line) *string { return &l.Name })),
//	)
package ref

import (
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"unsafe"
)

// Ref is the path from a T to one of its fields, which holds a V. Its value is
// the path itself, so it converts to and from a string; build one with Of
// rather than converting, which the compiler can't check.
type Ref[T any, V any] string

// String returns the path ("Customer.Name").
func (r Ref[T, V]) String() string {
	return string(r)
}

// Owner returns T, the type the path starts from: the form's model, or the
// row type of a repeater whose fields the ref names.
func (r Ref[T, V]) Owner() reflect.Type {
	return reflect.TypeFor[T]()
}

// As names the field r names, read and written as a W rather than as its own
// type: As[string](price) is the text of a decimal column whose Go type a
// form field's state can't be read as.
func As[W any, T any, V any](r Ref[T, V]) Ref[T, W] {
	return Ref[T, W](r)
}

// Path is a form path to a field read and written as a V, for a field no
// struct field backs, or a path built at run time. Like any string given to
// a form field's context, it is relative to the layout of the field that
// asks:
//
//	ctx.Get(ref.Path[int]("../Details/Guests"))
type Path[V any] string

// String returns the path.
func (p Path[V]) String() string {
	return string(p)
}

// Owner returns nil: a form path starts from the asking field, not a type.
func (p Path[V]) Owner() reflect.Type {
	return nil
}

// Field is what a form field's context reads and writes a field by: a Ref or
// a Path, which both know the type of the field's value. The compiler infers
// what Get returns from it, and refuses a value Set's field can't hold.
type Field[V any] interface {
	// String returns the path to the field.
	String() string
	// Owner returns the type the path starts from, or nil for a form path.
	Owner() reflect.Type

	value() V
}

func (r Ref[T, V]) value() (v V) { return v }
func (p Path[V]) value() (v V)   { return v }

// Key is what a builder takes as a field's name: a string or a Ref.
type Key interface {
	~string
}

// Of returns the Ref to the field whose address sel returns. sel is called
// once, on a probe value of T, and must only take the address of a field of
// its argument, reaching through structs and pointers to structs:
//
//	ref.Of(func(o *Order) *string { return &o.Customer.Name }) // "Customer.Name"
//
// A field of an embedded struct is named as Go promotes it, without the
// embedded struct's name. sel can't index a slice: name a repeater's fields
// with refs on its row's type. Of panics when sel does anything else, since a
// Ref is built with the code that uses it.
func Of[T any, V any](sel func(*T) *V) Ref[T, V] {
	path, err := resolve(sel)
	if err != nil {
		panic(err)
	}
	return Ref[T, V](path)
}

// Join returns the Ref to the field b names inside the field a names:
// Join(customer, name) is "Customer.Name".
func Join[A any, B any, C any](a Ref[A, B], b Ref[B, C]) Ref[A, C] {
	switch {
	case a == "":
		return Ref[A, C](b)
	case b == "":
		return Ref[A, C](a)
	}
	return Ref[A, C](string(a) + "." + string(b))
}

// Index returns the data path of the field b names in row i of the slice a
// names: Index(lines, 1, name) is "Lines[1].Name", as a form's PathOf takes
// it.
func Index[A any, E any, C any](a Ref[A, []E], i int, b Ref[E, C]) Ref[A, C] {
	row := string(a) + "[" + strconv.Itoa(i) + "]"
	if b == "" {
		return Ref[A, C](row)
	}
	return Ref[A, C](row + "." + string(b))
}

// Probe //

// maxDepth bounds how many pointers deep a probe allocates. A pointer to a
// struct type already being allocated above it (a recursive type) is left
// nil, so a Ref reaches one level of a type's own pointer.
const maxDepth = 8

type slot struct {
	addr uintptr
	typ  reflect.Type
}

// probe is a value of a model type with every reachable pointer to a struct
// allocated, and the path of every field by its address and type. Go's
// collector never moves a heap object, so the addresses hold while the probe
// is kept.
type probe struct {
	root  any
	paths map[slot]string
	// ambiguous holds the slots two fields share, such as a zero-sized field
	// and the one after it.
	ambiguous map[slot]bool
}

var probes sync.Map // reflect.Type -> *probe

func probeFor[T any]() *probe {
	t := reflect.TypeFor[T]()
	if p, ok := probes.Load(t); ok {
		return p.(*probe)
	}
	root := reflect.New(t)
	p := &probe{root: root.Interface(), paths: map[slot]string{}, ambiguous: map[slot]bool{}}
	p.record(root.Elem(), "")
	if root.Elem().Kind() == reflect.Struct {
		p.walk(root.Elem(), "", map[reflect.Type]bool{}, 0)
	}
	actual, _ := probes.LoadOrStore(t, p)
	return actual.(*probe)
}

func (p *probe) record(v reflect.Value, path string) {
	key := slot{addr: v.Addr().Pointer(), typ: v.Type()}
	if existing, ok := p.paths[key]; ok && existing != path {
		p.ambiguous[key] = true
		return
	}
	p.paths[key] = path
}

func (p *probe) walk(v reflect.Value, prefix string, onPath map[reflect.Type]bool, depth int) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() && !f.Anonymous {
			continue
		}
		fv := v.Field(i)
		path := join(prefix, f.Name)
		// An embedded struct's fields are promoted: they keep the prefix of
		// the struct that embeds it.
		inner := path
		if f.Anonymous {
			inner = prefix
		}
		if f.IsExported() {
			p.record(fv, path)
		}
		switch {
		case f.Type.Kind() == reflect.Struct:
			// A struct can't hold itself by value, so only pointers recurse.
			p.walk(fv, inner, onPath, depth)
		case f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct:
			elem := f.Type.Elem()
			if onPath[elem] || depth >= maxDepth || !fv.CanSet() {
				continue
			}
			fv.Set(reflect.New(elem))
			if f.IsExported() {
				p.record(fv.Elem(), path)
			}
			onPath[elem] = true
			p.walk(fv.Elem(), inner, onPath, depth+1)
			delete(onPath, elem)
		}
	}
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

func resolve[T any, V any](sel func(*T) *V) (path string, err error) {
	if sel == nil {
		return "", fmt.Errorf("ref.Of[%s]: nil selector", reflect.TypeFor[T]())
	}
	p := probeFor[T]()
	var target *V
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("ref.Of[%s]: the selector panicked (%v); it may only take the address of a field, "+
					"reaching through structs and pointers to structs, never a slice's row (name a repeater's "+
					"fields with refs on its row type) or a recursive type's own pointer", reflect.TypeFor[T](), r)
			}
		}()
		target = sel(p.root.(*T))
	}()
	if err != nil {
		return "", err
	}
	return p.lookup(reflect.TypeFor[T](), unsafe.Pointer(target), reflect.TypeFor[V]())
}

func (p *probe) lookup(model reflect.Type, target unsafe.Pointer, typ reflect.Type) (string, error) {
	if target == nil {
		return "", fmt.Errorf("ref.Of[%s]: the selector returned nil", model)
	}
	key := slot{addr: uintptr(target), typ: typ}
	if p.ambiguous[key] {
		return "", fmt.Errorf("ref.Of[%s]: two fields of type %s share the selected address", model, typ)
	}
	path, ok := p.paths[key]
	if !ok {
		return "", fmt.Errorf("ref.Of[%s]: the selector must return the address of one of its argument's exported "+
			"fields, of type *%s", model, typ)
	}
	return path, nil
}

// Probe returns the value of T that Addr reads field addresses from: a T
// whose pointers to structs are allocated. It is shared, so never write to
// it. Code generated to name a model's fields uses it with Addr, which lets
// the compiler infer each field's type:
//
//	var order = ref.Probe[Order]()
//	var FTotal = ref.Addr(order, &order.Total) // a Ref[Order, float64]
func Probe[T any]() *T {
	return probeFor[T]().root.(*T)
}

// Addr returns the Ref to the field of root at field. root must be the
// value Probe[T] returns, and field the address of one of its fields; Addr
// panics otherwise.
func Addr[T any, V any](root *T, field *V) Ref[T, V] {
	p := probeFor[T]()
	if root != p.root.(*T) {
		panic(fmt.Errorf("ref.Addr[%s]: root is not ref.Probe[%s]()", reflect.TypeFor[T](), reflect.TypeFor[T]()))
	}
	path, err := p.lookup(reflect.TypeFor[T](), unsafe.Pointer(field), reflect.TypeFor[V]())
	if err != nil {
		panic(err)
	}
	return Ref[T, V](path)
}
