// Package refkey reads the type a field's name is a path from, when the name
// is a ref.Ref, for the builders and contexts that take any ref.Key.
package refkey

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/goiridium/iridium/core/ref"
)

// Owner returns the type a ref.Ref's path starts from, or nil for a string
// or a ref.Path.
func Owner[K ref.Key](key K) reflect.Type {
	if r, ok := any(key).(interface{ Owner() reflect.Type }); ok {
		return r.Owner()
	}
	return nil
}

// FormPath returns the form path of the field at path, Go field names from
// owner: a form names a field by its `form` tag when it has one. A nil
// owner's path is a form path already.
func FormPath(owner reflect.Type, path string) string {
	if owner == nil {
		return path
	}
	parts := strings.Split(path, ".")
	for i, part := range parts {
		name, rows, indexed := strings.Cut(part, "[")
		for owner.Kind() == reflect.Pointer {
			owner = owner.Elem()
		}
		if owner.Kind() != reflect.Struct {
			break
		}
		field, ok := owner.FieldByName(name)
		if !ok {
			break
		}
		if tag, _, _ := strings.Cut(field.Tag.Get("form"), ","); tag != "" && tag != "-" {
			parts[i] = tag
			if indexed {
				parts[i] += "[" + rows
			}
		}
		if owner = field.Type; indexed {
			for owner.Kind() == reflect.Pointer {
				owner = owner.Elem()
			}
			if owner.Kind() != reflect.Slice && owner.Kind() != reflect.Array {
				break
			}
			owner = owner.Elem()
		}
	}
	return strings.Join(parts, ".")
}

// NameOn returns the name key gives, for what ("table column"), a part of a
// table that lists models of type T. It panics when key is a ref on another
// type, whose path would name whichever field of T has the same name.
func NameOn[T any, K ref.Key](what string, key K) string {
	name := string(key)
	if owner := Owner(key); owner != nil && owner != reflect.TypeFor[T]() {
		panic(fmt.Sprintf("%s %q is named by a ref on %s, but its table lists %s", what, name, owner, reflect.TypeFor[T]()))
	}
	return name
}
