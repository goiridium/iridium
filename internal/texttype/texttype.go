// Package texttype knows the types that write and read themselves as text.
// Forms and tables write a model by what its fields hold, and a type they
// can't see into as its own text instead, as one value: an array (uuid.UUID),
// a byte slice (net.IP), a struct without exported fields (decimal.Decimal,
// netip.Addr, big.Int), or a map of any (gorm.io/datatypes' JSONMap).
package texttype

import (
	"encoding"
	"encoding/json"
	"reflect"
	"time"
)

// Form is how a type writes itself.
type Form uint8

const (
	// None is a type written by what it holds.
	None Form = iota
	// Text is a type with both MarshalText and UnmarshalText.
	Text
	// JSON is a type without those two and with both MarshalJSON and
	// UnmarshalJSON, whose text is a JSON document (json.RawMessage,
	// gorm.io/datatypes' JSON and JSONMap).
	JSON
)

var (
	textMarshaler   = reflect.TypeFor[encoding.TextMarshaler]()
	textUnmarshaler = reflect.TypeFor[encoding.TextUnmarshaler]()
	jsonMarshaler   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshaler = reflect.TypeFor[json.Unmarshaler]()
)

// Of returns how t writes itself, or None for a type that is written by what
// it holds: one without the methods, or one that forms can see into, such as a
// map of strings or an enum.
func Of(t reflect.Type) Form {
	if t == reflect.TypeFor[time.Time]() {
		return None
	}
	switch t.Kind() {
	case reflect.Array:
	case reflect.Slice:
		if t.Elem().Kind() != reflect.Uint8 {
			return None
		}
	case reflect.Struct:
		for i := range t.NumField() {
			if t.Field(i).IsExported() {
				return None
			}
		}
	case reflect.Map:
		if _, holds := InterfaceIn(t.Elem(), ""); !holds {
			return None
		}
	default:
		return None
	}
	return methods(t)
}

// methods returns the form t has the methods for.
func methods(t reflect.Type) Form {
	pointer := reflect.PointerTo(t)
	switch {
	case (t.Implements(textMarshaler) || pointer.Implements(textMarshaler)) && pointer.Implements(textUnmarshaler):
		return Text
	case (t.Implements(jsonMarshaler) || pointer.Implements(jsonMarshaler)) && pointer.Implements(jsonUnmarshaler):
		return JSON
	}
	return None
}

// InterfaceIn returns the path to an interface among what forms write of a t
// at path, which they have no type to read back as. What a type writes itself
// isn't looked at.
func InterfaceIn(t reflect.Type, path string) (string, bool) {
	return interfaceIn(t, path, map[reflect.Type]bool{})
}

// interfaceIn looks through each type once, in seen: t may lead back to itself.
func interfaceIn(t reflect.Type, path string, seen map[reflect.Type]bool) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if seen[t] {
		return "", false
	}
	seen[t] = true

	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("form") == "-" {
				continue
			}
			if p, ok := interfaceIn(f.Type, path+"."+f.Name, seen); ok {
				return p, true
			}
		}
	case reflect.Slice:
		return interfaceIn(t.Elem(), path+"[]", seen)
	case reflect.Array, reflect.Map:
		if methods(t) == None {
			return interfaceIn(t.Elem(), path+"[]", seen)
		}
	case reflect.Interface:
		return path, true
	}
	return "", false
}
