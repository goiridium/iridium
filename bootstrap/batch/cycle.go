package batch

import (
	"fmt"
	"reflect"

	"github.com/iridiumgo/iridium/core"
)

// Form serialisation (model -> url.Values) walks the model with reflection and
// follows pointers without bound. A reference cycle (a field pointing back to an
// ancestor) would make it recurse forever and crash the process at request time.

// PrecomputeModelCycleSafety panics at boot if T's shape cannot be safely
// serialised to form values. Wired into RegisterUserType so every model is
// validated once on startup.
func PrecomputeModelCycleSafety[T core.Model]() {

	t := reflect.TypeFor[T]()

	// Only struct-shaped models can produce a serialisation cycle. Skip anything
	// that isn't a struct (or pointer to one): scalars have no fields to recurse
	// through, and a bare interface like `any` — used as a generic sentinel in
	// places — would otherwise be conservatively (and wrongly) flagged as a cycle.
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return
	}

	if path, ok := typeMayCycle(t, map[reflect.Type]bool{}, t.Name()); ok {
		panic(fmt.Sprintf(
			"Model %s has a self-referential shape at %s. Serialising it to form values "+
				"would recurse forever and cause an unrecoverable OOM. Break the cycle by tagging the back-reference with "+
				"`form:\"-\"` (and likely `json:\"-\"`), or resolve the parent on demand instead of "+
				"storing a pointer to it.",
			t.Name(), path,
		))
	}

	if path, ok := typeHasUnsupportedInterfaceField(t, t.Name()); ok {
		panic(fmt.Sprintf(
			"Model %s has an interface field at %s. Serialising interface values to form values "+
				"is not supported and can panic inside the form encoder. Tag the field with `form:\"-\"`, "+
				"or map it to explicit typed form fields.",
			t.Name(), path,
		))
	}
}

// typeMayCycle walks the TYPE graph and reports whether a struct type is
// reachable from itself (a recursive type) — the precondition for a runtime
// value cycle. A struct cannot contain itself by value (that would be an
// infinitely-sized type and won't compile), so any such revisit necessarily goes
// through a pointer/slice/map, i.e. a value of this type CAN cycle. It returns
// the field path to the back-reference for use in the boot error.
//
// Fields tagged `form:"-"` and unexported fields are skipped, mirroring what the
// encoder traverses — so tagging a back-reference makes the type acyclic again.
func typeMayCycle(t reflect.Type, onPath map[reflect.Type]bool, path string) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.Struct:
		if onPath[t] {
			return path, true
		}
		onPath[t] = true
		defer delete(onPath, t)
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" { // unexported
				continue
			}
			if f.Tag.Get("form") == "-" {
				continue
			}
			if p, ok := typeMayCycle(f.Type, onPath, path+"."+f.Name); ok {
				return p, true
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		return typeMayCycle(t.Elem(), onPath, path+"[]")
	case reflect.Interface:
		// Interfaces are intentionally left to explicit form mapping. Treating
		// every `any` field as recursive blocks common audit/metadata payloads.
		return "", false
	}

	return "", false
}

func typeHasUnsupportedInterfaceField(t reflect.Type, path string) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" { // unexported
				continue
			}
			if f.Tag.Get("form") == "-" {
				continue
			}
			if p, ok := typeHasUnsupportedInterfaceField(f.Type, path+"."+f.Name); ok {
				return p, true
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		return typeHasUnsupportedInterfaceField(t.Elem(), path+"[]")
	case reflect.Interface:
		return path, true
	}

	return "", false
}
