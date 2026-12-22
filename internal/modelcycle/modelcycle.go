// Package modelcycle keeps a record that holds itself from being followed for
// ever. A model's type may lead back to itself through its pointers, slices
// and maps (a category with its parent and children, a review with its book
// and the book its reviews), and then so may a record: one that is its own
// parent, or whose children point back at it. Code that follows everything a
// record holds, as forms and tables do to write it as form values, calls Check
// first. Only a type that can lead back to itself (Possible) has its values
// looked at, so other models cost nothing.
package modelcycle

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

// possible keeps Possible's answer for each type it met.
var possible sync.Map // reflect.Type -> bool

// Possible reports whether a value of type t can hold itself: following what
// t holds leads to a type that leads back to itself. Fields the form encoder
// leaves out, unexported or tagged `form:"-"`, aren't followed, nor is what an
// interface holds.
func Possible(t reflect.Type) bool {
	if known, ok := known(t); ok {
		return known
	}
	return leadsBack(t, map[reflect.Type]bool{})
}

// known returns Possible's answer for t when it needs no working out.
func known(t reflect.Type) (answer, ok bool) {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
		if kept, ok := possible.Load(t); ok {
			return kept.(bool), true
		}
		return false, false
	}
	return false, true
}

func leadsBack(t reflect.Type, following map[reflect.Type]bool) bool {
	if known, ok := known(t); ok {
		return known
	}
	if following[t] {
		return true
	}
	following[t] = true
	defer delete(following, t)
	found := false
	if t.Kind() != reflect.Struct {
		found = leadsBack(t.Elem(), following)
	} else {
		for i := range t.NumField() {
			if f := t.Field(i); followed(f) && leadsBack(f.Type, following) {
				found = true
				break
			}
		}
	}
	// Every type this one leads to is settled by now, or it leads back to one
	// that is still being followed.
	possible.Store(t, found)
	return found
}

// followed reports whether the form encoder writes field f.
func followed(f reflect.StructField) bool {
	return (f.IsExported() || f.Anonymous) && f.Tag.Get("form") != "-"
}

// EmbedsItself reports whether t, a struct, embeds a pointer that leads back
// to itself by embedding alone, and through which fields. The fields of such a
// type have no end of names, so it can't be used as a model.
func EmbedsItself(t reflect.Type) (path string, ok bool) {
	return embeds(t, t.Name(), map[reflect.Type]bool{})
}

func embeds(t reflect.Type, path string, within map[reflect.Type]bool) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return "", false
	}
	if within[t] {
		return path, true
	}
	within[t] = true
	defer delete(within, t)
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.Anonymous || !followed(f) {
			continue
		}
		if found, ok := embeds(f.Type, path+"."+f.Name, within); ok {
			return found, true
		}
	}
	return "", false
}

const (
	// deepest is how many records deep a record may reach, one inside another,
	// and longest how many bytes the names of the form values written for all it
	// reaches may take: both far more than a page can use. A record met in
	// several places is written in each, so a few dozen that share each other
	// could take more memory than there is.
	deepest = 1000
	longest = 16 << 20
)

// Check returns an error when v, a record or part of one, holds itself, or
// holds so much else that writing it as form values would hardly end.
func Check(v any) error {
	value := reflect.ValueOf(v)
	if !value.IsValid() || !Possible(value.Type()) {
		return nil
	}
	model := value.Type()
	for model.Kind() == reflect.Pointer {
		model = model.Elem()
	}
	f := follower{path: []string{model.Name()}, within: map[place]int{}, done: map[place]size{}}
	_, err := f.follow(value)
	return err
}

// follower follows a record through everything the form encoder would write.
type follower struct {
	// path is where it is, as Go names it, in parts to join.
	path []string
	// within holds the references it is inside of, with the length of path at
	// each, and done the size of those it has followed to their end.
	within map[place]int
	done   map[place]size
}

// place is what a pointer, a slice or a map refers to: two slices of one array
// may begin at the same element and not hold the same ones.
type place struct {
	at  unsafe.Pointer
	len int
	t   reflect.Type
}

// size is what the encoder writes for a value: how many form values, and the
// length of their names from the value on. They are floats because a record
// shared at every step doubles them at every step.
type size struct{ values, names float64 }

// add adds the size of a part whose name is n long.
func (s *size) add(part size, n int) {
	s.values += part.values
	s.names += part.names + part.values*float64(n)
}

func (f *follower) follow(v reflect.Value) (size, error) {
	if !Possible(v.Type()) {
		return size{values: 1}, nil
	}
	reference := place{t: v.Type()}
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		if v.IsNil() {
			return size{}, nil
		}
		reference.at = v.UnsafePointer()
		if v.Kind() == reflect.Slice {
			reference.len = v.Len()
		}
	default:
		return f.inside(v)
	}
	if first, ok := f.within[reference]; ok {
		return size{}, fmt.Errorf("model %s holds itself: %s is %s again. Forms and tables write all that a record holds, "+
			"which would never end: leave one of the two out of the record, or tag its field `form:\"-\"`",
			f.path[0], strings.Join(f.path, ""), strings.Join(f.path[:first], ""))
	}
	if done, ok := f.done[reference]; ok {
		return done, nil
	}
	f.within[reference] = len(f.path)
	defer delete(f.within, reference)
	var s size
	var err error
	// Before it goes deeper: each step takes stack.
	tooMany := len(f.within) > deepest
	if !tooMany {
		s, err = f.inside(v)
	}
	if err == nil && (tooMany || s.names > longest) {
		err = fmt.Errorf("model %s holds too many records to write as form values, through %s: load fewer of them, or tag their field `form:\"-\"`",
			f.path[0], strings.Join(f.path[:min(len(f.path), 10)], ""))
	}
	f.done[reference] = s
	return s, err
}

// inside follows what v, not a nil reference, holds.
func (f *follower) inside(v reflect.Value) (size, error) {
	var total size
	part := func(v reflect.Value, name string, n int) error {
		f.path = append(f.path, name)
		s, err := f.follow(v)
		f.path = f.path[:len(f.path)-1]
		total.add(s, n)
		return err
	}
	switch v.Kind() {
	case reflect.Pointer:
		return f.follow(v.Elem())
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			name := "[" + strconv.Itoa(i) + "]"
			if err := part(v.Index(i), name, len(name)); err != nil {
				return total, err
			}
		}
	case reflect.Map:
		for entries := v.MapRange(); entries.Next(); {
			name := fmt.Sprintf("[%v]", entries.Key())
			if err := part(entries.Value(), name, len(name)); err != nil {
				return total, err
			}
		}
	case reflect.Struct:
		t := v.Type()
		for i := range t.NumField() {
			field := t.Field(i)
			if !followed(field) {
				continue
			}
			// The names of an embedded struct's fields don't begin with its own.
			n := 0
			if !field.Anonymous {
				n = len(field.Name) + 1
			}
			if err := part(v.Field(i), "."+field.Name, n); err != nil {
				return total, err
			}
		}
	}
	return total, nil
}
