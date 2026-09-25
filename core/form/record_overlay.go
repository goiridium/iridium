package form

import (
	"reflect"
	"strings"
)

// ownedPaths is a tree of the model paths a form writes, named the way the
// form decoder names them. A node marked whole is written as a unit: a leaf
// value, a slice or array, or a map.
type ownedPaths struct {
	whole    bool
	children map[string]*ownedPaths
}

func newOwnedPaths() *ownedPaths {
	return &ownedPaths{children: map[string]*ownedPaths{}}
}

func (o *ownedPaths) child(name string) *ownedPaths {
	next, ok := o.children[name]
	if !ok {
		next = newOwnedPaths()
		o.children[name] = next
	}
	return next
}

// add records a data path such as "Name", "Address.Street", "Tags[0]",
// "Items[2].Text" or "Meta[key]". Anything indexed is owned from its base
// name down, since the decoder rebuilds slices and maps from their keys.
func (o *ownedPaths) add(path string) {
	node := o
	for path != "" {
		cut := strings.IndexAny(path, ".[")
		if cut == -1 {
			node.child(path).whole = true
			return
		}
		if path[cut] == '[' {
			if cut > 0 {
				node.child(path[:cut]).whole = true
			}
			return
		}
		if cut == 0 {
			return
		}
		node = node.child(path[:cut])
		path = path[cut+1:]
	}
}

// covers reports whether key lies inside a path the form owns.
func (o *ownedPaths) covers(key string) bool {
	node := o
	for key != "" {
		cut := strings.IndexAny(key, ".[")
		name := key
		if cut != -1 {
			name = key[:cut]
		}
		next, ok := node.children[name]
		if !ok {
			return false
		}
		if next.whole {
			return true
		}
		if cut == -1 || key[cut] == '[' {
			return false
		}
		node = next
		key = key[cut+1:]
	}
	return false
}

// overlayOwnedFields returns a copy of record whose owned fields are taken
// from decoded. Every other field keeps the record's value as it is, rather
// than a copy rebuilt from form values: that rebuild turns a nil *time.Time
// into a zero time, drops fields tagged `form:"-"` and values kept in
// unexported fields (such as decimals), and truncates timestamps.
func overlayOwnedFields[T any](record, decoded *T, owned *ownedPaths) *T {
	result := *record
	overlayStruct(reflect.ValueOf(&result).Elem(), reflect.ValueOf(decoded).Elem(), owned)
	return &result
}

func overlayStruct(dst, src reflect.Value, owned *ownedPaths) {
	typ := dst.Type()
	for i := range typ.NumField() {
		field := typ.Field(i)
		if !field.IsExported() && !field.Anonymous {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("form"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if field.Anonymous {
			// The decoder flattens embedded structs into their parent.
			overlayEmbedded(dst.Field(i), src.Field(i), owned)
			continue
		}
		node, ok := owned.children[name]
		if !ok {
			continue
		}
		overlayField(dst.Field(i), src.Field(i), node)
	}
}

func overlayEmbedded(dst, src reflect.Value, owned *ownedPaths) {
	switch dst.Kind() {
	case reflect.Struct:
		overlayStruct(dst, src, owned)
	case reflect.Pointer:
		if dst.Type().Elem().Kind() != reflect.Struct {
			return
		}
		if dst.IsNil() {
			if !src.IsNil() && dst.CanSet() {
				dst.Set(src)
			}
			return
		}
		if !dst.CanSet() {
			// An unexported embedded pointer cannot be replaced by a copy, and
			// writing through it would change the record itself.
			return
		}
		overlayPointer(dst, src, owned)
	}
}

func overlayField(dst, src reflect.Value, owned *ownedPaths) {
	if !dst.CanSet() {
		return
	}
	if owned.whole {
		dst.Set(src)
		return
	}
	switch {
	case dst.Kind() == reflect.Struct:
		overlayStruct(dst, src, owned)
	case dst.Kind() == reflect.Pointer && dst.Type().Elem().Kind() == reflect.Struct:
		if dst.IsNil() {
			dst.Set(src)
			return
		}
		overlayPointer(dst, src, owned)
	default:
		dst.Set(src)
	}
}

// overlayPointer points dst at a copy of the record's struct before writing
// into it, so the record itself is never changed.
func overlayPointer(dst, src reflect.Value, owned *ownedPaths) {
	copied := reflect.New(dst.Type().Elem())
	copied.Elem().Set(dst.Elem())
	dst.Set(copied)
	from := reflect.New(dst.Type().Elem()).Elem()
	if !src.IsNil() {
		from = src.Elem()
	}
	overlayStruct(copied.Elem(), from, owned)
}
