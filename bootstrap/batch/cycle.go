package batch

import (
	"fmt"
	"reflect"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/internal/modelcycle"
)

// Forms and tables write a whole model as form values (model -> url.Values),
// following its pointers, slices and maps. A model whose type leads back to
// itself, a category with its parent and children say, can hold itself, and
// would be followed for ever: each request checks the values of such a model
// before it writes them (modelcycle.Check).

// PrecomputeModelCycleSafety panics at boot if no value of T can be written as
// form values, and works out, once, whether each request must check T's values
// for one that holds itself. Wired into RegisterUserType so every model is
// looked at on startup.
func PrecomputeModelCycleSafety[T core.Model]() {
	t := reflect.TypeFor[T]()

	// Only struct-shaped models have fields to follow. Skip anything that
	// isn't a struct (or pointer to one): a scalar, or a bare interface like
	// `any`, used as a generic sentinel in places.
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return
	}

	if path, ok := modelcycle.EmbedsItself(t); ok {
		panic(fmt.Sprintf(
			"Model %s embeds itself at %s, so its fields have no end of names. Give the embedded pointer a field "+
				"name (`Parent *%s`), or tag it `form:\"-\"`.",
			t.Name(), path, t.Name(),
		))
	}

	if path, ok := typeHasUnsupportedInterfaceField(t, t.Name(), map[reflect.Type]bool{}); ok {
		panic(fmt.Sprintf(
			"Model %s has an interface field at %s. Serialising interface values to form values "+
				"is not supported and can panic inside the form encoder. Tag the field with `form:\"-\"`, "+
				"or map it to explicit typed form fields.",
			t.Name(), path,
		))
	}

	modelcycle.Possible(t)
}

// typeHasUnsupportedInterfaceField returns the path to an interface among what
// t holds. It looks through each type once, in seen: t may lead back to itself.
func typeHasUnsupportedInterfaceField(t reflect.Type, path string, seen map[reflect.Type]bool) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if seen[t] {
		return "", false
	}
	seen[t] = true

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
			if p, ok := typeHasUnsupportedInterfaceField(f.Type, path+"."+f.Name, seen); ok {
				return p, true
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		return typeHasUnsupportedInterfaceField(t.Elem(), path+"[]", seen)
	case reflect.Interface:
		return path, true
	}

	return "", false
}
