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
	"runtime"
	"slices"
	"strconv"
	"strings"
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

// Of returns the Ref to the field whose address sel returns. sel is called on
// a probe value of T, and again for each pointer it reaches through. It must
// only take the address of a field of its argument, reaching through structs
// and pointers to structs:
//
//	ref.Of(func(o *Order) *string { return &o.Customer.Name }) // "Customer.Name"
//
// A field of an embedded struct is named as Go promotes it, without the
// embedded struct's name, so one that an outer field of the same name hides
// can't be named. sel can't index a slice: name a repeater's fields with refs
// on its row's type. Of panics when sel does anything else, since a Ref is
// built with the code that uses it.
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

// maxDepth bounds how many pointers deep a selector reaches. A pointer to a
// struct type already being allocated above it (a recursive type) is left
// nil, so a Ref reaches one level of a type's own pointer.
const maxDepth = 8

// generatedDepth is how many pointers deep the fields generated code gives
// Addr are: the generator's maxRefDepth (cmd/alias), less the model itself.
const generatedDepth = 2

type slot struct {
	addr uintptr
	typ  reflect.Type
}

// probe is a value of a model type with its pointers to structs allocated, a
// number of them deep, and the path of every field by its address and type.
// Go's collector never moves a heap object, so the addresses hold while the
// probe is kept.
type probe struct {
	root  any
	paths map[slot]string
	// cut is whether a pointer was left nil for being too deep.
	cut bool
	// ambiguous holds the slots two fields share, such as a zero-sized field
	// and the one after it.
	ambiguous map[slot]bool
	// hidden holds the fields of embedded structs that Go doesn't promote,
	// since an outer field has their name, by how Go reaches them
	// ("Base.ID"). Their path would name the outer field.
	hidden map[slot]string
}

type probeKey struct {
	typ   reflect.Type
	depth int
}

var probes sync.Map // probeKey -> *probe

// probeOf returns the probe of t whose pointers are allocated depth deep.
// Models point at each other, so each level allocates every model again for
// each way to reach it: a selector is given no more levels than it needs.
func probeOf(t reflect.Type, depth int) *probe {
	key := probeKey{typ: t, depth: depth}
	if p, ok := probes.Load(key); ok {
		return p.(*probe)
	}
	root := reflect.New(t)
	p := &probe{root: root.Interface(), paths: map[slot]string{}, ambiguous: map[slot]bool{}, hidden: map[slot]string{}}
	p.record(root.Elem(), "")
	if root.Elem().Kind() == reflect.Struct {
		p.walk(root.Elem(), place{base: t}, map[reflect.Type]bool{}, depth)
	}
	actual, _ := probes.LoadOrStore(key, p)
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

// place is where a struct sits in the model.
type place struct {
	// prefix is the path its fields' names follow.
	prefix string
	// base is the struct whose fields the prefix is followed by, and index
	// this struct's place in it: base itself, or a struct embedded in it.
	base  reflect.Type
	index []int
	// selector is how Go reaches the struct, embedded structs named, and
	// hidden whether some field on the way is hidden.
	selector string
	hidden   bool
}

// walk records the fields of the struct v, allocating pointers to structs
// depth deep. An embedded pointer isn't counted: its fields are the struct's.
func (p *probe) walk(v reflect.Value, at place, onPath map[reflect.Type]bool, depth int) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() && !f.Anonymous {
			continue
		}
		fv := v.Field(i)
		path := join(at.prefix, f.Name)
		index := append(slices.Clone(at.index), i)
		promoted, ok := at.base.FieldByName(f.Name)
		inner := place{
			prefix:   path,
			base:     f.Type,
			selector: join(at.selector, f.Name),
			hidden:   at.hidden || !ok || !slices.Equal(promoted.Index, index),
		}
		record := func(v reflect.Value) {
			switch {
			case !f.IsExported():
			case inner.hidden:
				p.hidden[slot{addr: v.Addr().Pointer(), typ: v.Type()}] = inner.selector
			default:
				p.record(v, path)
			}
		}
		record(fv)
		isPointer := f.Type.Kind() == reflect.Pointer && f.Type.Elem().Kind() == reflect.Struct
		if isPointer {
			inner.base = f.Type.Elem()
		}
		if f.Anonymous {
			// An embedded struct's fields are promoted: they keep the prefix
			// of the struct that embeds it, and each is hidden, or not, by
			// its own name.
			inner.prefix, inner.base, inner.index, inner.hidden = at.prefix, at.base, index, at.hidden
		}
		switch {
		case f.Type.Kind() == reflect.Struct:
			// A struct can't hold itself by value, so only pointers recurse.
			p.walk(fv, inner, onPath, depth)
		case isPointer:
			elem := f.Type.Elem()
			if onPath[elem] || !fv.CanSet() {
				continue
			}
			left := depth
			if !f.Anonymous {
				left--
			}
			if left < 0 {
				p.cut = true
				continue
			}
			fv.Set(reflect.New(elem))
			record(fv.Elem())
			onPath[elem] = true
			p.walk(fv.Elem(), inner, onPath, left)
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

func resolve[T any, V any](sel func(*T) *V) (string, error) {
	model := reflect.TypeFor[T]()
	if sel == nil {
		return "", fmt.Errorf("ref.Of[%s]: nil selector", model)
	}
	return find(model, reflect.TypeFor[V](), func(root any) unsafe.Pointer {
		return unsafe.Pointer(sel(root.(*T)))
	})
}

// find returns the path of the field sel selects, giving it a probe one
// pointer deeper while it reaches one that isn't allocated.
func find(model, typ reflect.Type, sel func(root any) unsafe.Pointer) (string, error) {
	for depth := 0; ; depth++ {
		p := probeOf(model, depth)
		target, failure := call(sel, p.root)
		deeper := p.cut && depth < maxDepth
		if failure != nil {
			if err, ok := failure.(runtime.Error); ok && deeper && strings.Contains(err.Error(), "nil pointer") {
				continue
			}
			return "", fmt.Errorf("ref.Of[%s]: the selector panicked (%v); it may only take the address of a field, "+
				"reaching through structs and pointers to structs, never a slice's row (name a repeater's "+
				"fields with refs on its row type) or a recursive type's own pointer", model, failure)
		}
		if target == nil && deeper {
			continue
		}
		return p.lookup(model, target, typ)
	}
}

// call returns what sel returns, or what it panicked with.
func call(sel func(root any) unsafe.Pointer, root any) (target unsafe.Pointer, failure any) {
	defer func() { failure = recover() }()
	return sel(root), nil
}

func (p *probe) lookup(model reflect.Type, target unsafe.Pointer, typ reflect.Type) (string, error) {
	if target == nil {
		return "", fmt.Errorf("ref.Of[%s]: the selector returned nil", model)
	}
	key := slot{addr: uintptr(target), typ: typ}
	if p.ambiguous[key] {
		return "", fmt.Errorf("ref.Of[%s]: two fields of type %s share the selected address", model, typ)
	}
	if selector, ok := p.hidden[key]; ok {
		return "", fmt.Errorf("ref.Of[%s]: another field hides %s, so its path would name that one; rename one of them", model, selector)
	}
	path, ok := p.paths[key]
	if !ok {
		return "", fmt.Errorf("ref.Of[%s]: the selector must return the address of one of its argument's exported "+
			"fields, of type *%s", model, typ)
	}
	return path, nil
}

// Probe returns the value of T that Addr reads field addresses from: a T
// whose pointers to structs are allocated, two deep. It is shared, so never write to
// it. Code generated to name a model's fields uses it with Addr, which lets
// the compiler infer each field's type:
//
//	var order = ref.Probe[Order]()
//	var FTotal = ref.Addr(order, &order.Total) // a Ref[Order, float64]
func Probe[T any]() *T {
	return probeOf(reflect.TypeFor[T](), generatedDepth).root.(*T)
}

// Addr returns the Ref to the field of root at field. root must be the
// value Probe[T] returns, and field the address of one of its fields; Addr
// panics otherwise.
func Addr[T any, V any](root *T, field *V) Ref[T, V] {
	p := probeOf(reflect.TypeFor[T](), generatedDepth)
	if root != p.root.(*T) {
		panic(fmt.Errorf("ref.Addr[%s]: root is not ref.Probe[%s]()", reflect.TypeFor[T](), reflect.TypeFor[T]()))
	}
	path, err := p.lookup(reflect.TypeFor[T](), unsafe.Pointer(field), reflect.TypeFor[V]())
	if err != nil {
		panic(err)
	}
	return Ref[T, V](path)
}
