package form

import (
	"errors"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strings"

	"github.com/go-playground/form"

	"github.com/goiridium/iridium/internal/modelcycle"
)

// Models that can hold themselves //

// To find the fields the form values are for, the decoder makes a value for
// each nil pointer of a model and looks through its fields, and through the
// pointers of those. In a model whose type leads back to itself it goes on
// until the names are longer than any it was given, following every pointer at
// every step: with two of them, a name of a hundred letters takes minutes, and
// a key of a map, which a user types, can be as long as they like. So each
// pointer of such a model with no form value beneath it is given an empty
// value of its own, which stops the decoder there and leaves the pointer nil.

// nilPointers gives an empty value to the pointers of t, a model type, that
// lead back to it and that values has nothing for.
func nilPointers(t reflect.Type, values url.Values) {
	if !modelcycle.Possible(t) {
		return
	}
	n := nilling{values: values, beneath: map[string]map[string]bool{}}
	for key := range values {
		n.note(key)
	}
	n.value(t, "", nil)
}

type nilling struct {
	values url.Values
	// beneath holds the paths that a form value is for something beneath, each
	// with the elements it has values for: "Lines" with "0" for "Lines[0].Name".
	beneath map[string]map[string]bool
}

func (n *nilling) note(key string) {
	for i, c := range key {
		if c != '.' && c != '[' {
			continue
		}
		elements := n.beneath[key[:i]]
		if elements == nil {
			elements = map[string]bool{}
			n.beneath[key[:i]] = elements
		}
		if c == '[' {
			if element, _, closed := strings.Cut(key[i+1:], "]"); closed {
				elements[element] = true
			}
		}
	}
}

// value goes through what the decoder looks at for a value of type t at path.
// It looks at an embedded struct twice, among its parent's fields and under
// its own name; earlier holds the paths it has already read the same value at.
func (n *nilling) value(t reflect.Type, path string, earlier []string) {
	if !modelcycle.Possible(t) {
		return
	}
	switch t.Kind() {
	case reflect.Pointer:
		// The decoder looks at what a pointer it has set points at, whatever
		// the pointer's own value.
		if path != "" && !n.hasBeneath(path) && !slices.ContainsFunc(earlier, n.hasBeneath) {
			n.values[path] = []string{""}
			return
		}
		// A value of its own would keep the decoder from those beneath it.
		delete(n.values, path)
		n.value(t.Elem(), path, earlier)
	case reflect.Slice, reflect.Array, reflect.Map:
		// A value of the list's own is each of its elements' too. The decoder
		// makes each element anew.
		if _, ok := n.values[path]; ok && t.Elem().Kind() != reflect.Pointer {
			n.value(t.Elem(), path, nil)
		}
		for element := range n.beneath[path] {
			n.value(t.Elem(), path+"["+element+"]", nil)
		}
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("form"), ",")
			if (!f.IsExported() && !f.Anonymous) || name == "-" {
				continue
			}
			if name == "" {
				name = f.Name
			}
			var before []string
			for _, e := range earlier {
				if f.Anonymous {
					before = append(before, e)
				}
				before = append(before, join(e, name))
			}
			if f.Anonymous {
				n.value(f.Type, path, before)
				before = append(before, path)
			}
			n.value(f.Type, join(path, name), before)
		}
	}
}

func (n *nilling) hasBeneath(path string) bool {
	_, ok := n.beneath[path]
	return ok
}

// join returns the path of a field called name of the struct at path.
func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// errNoValue is how a pointer that nilPointers gave an empty value to says
// that it has none: the decoder leaves it, and what holds it, as they were.
var errNoValue = errors.New("no form value")

// registerNilPointer teaches decoder that a value given to a pointer of type t
// itself, rather than to something it points at, is none.
func registerNilPointer(decoder *form.Decoder, t reflect.Type) {
	decoder.RegisterCustomTypeFunc(func([]string) (any, error) { return nil, errNoValue }, reflect.Zero(t).Interface())
}

// withoutNilPointers returns err, a decoder's, without what it says of the
// pointers nilPointers gave an empty value to.
func withoutNilPointers(err error) error {
	errs, ok := err.(form.DecodeErrors)
	if !ok {
		return err
	}
	maps.DeleteFunc(errs, func(_ string, err error) bool { return err == errNoValue })
	if len(errs) == 0 {
		return nil
	}
	return errs
}
