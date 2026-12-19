package form

import (
	"encoding"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-playground/form"
)

// Text types //

// A text type is one the model codec can't see into, which writes and reads
// itself as text: an array (uuid.UUID), a byte slice (net.IP), or a struct
// without exported fields (decimal.Decimal, netip.Addr, big.Int), with both
// MarshalText and UnmarshalText. The codec writes each as its text, one value,
// and reads it back with UnmarshalText. A type it can see into, and a named
// string or number such as an enum, is written as before.

var (
	textMarshalerType   = reflect.TypeFor[encoding.TextMarshaler]()
	textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()
)

func isTextType(t reflect.Type) bool {
	if t == reflect.TypeFor[time.Time]() {
		return false
	}
	switch t.Kind() {
	case reflect.Array:
	case reflect.Slice:
		if t.Elem().Kind() != reflect.Uint8 {
			return false
		}
	case reflect.Struct:
		for i := range t.NumField() {
			if t.Field(i).IsExported() {
				return false
			}
		}
	default:
		return false
	}
	marshals := t.Implements(textMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType)
	return marshals && reflect.PointerTo(t).Implements(textUnmarshalerType)
}

// The text types met in the models the codec has written or read. Each new
// one starts a new generation of codecs (codecFor), which register them all.
var (
	textTypesMu    sync.Mutex
	textTypes      []reflect.Type
	knownTextTypes = map[reflect.Type]bool{}
	textGeneration atomic.Uint64
	modelsWalked   sync.Map
)

// learnTextTypes notes the text types model's fields reach, once per model.
func learnTextTypes(model reflect.Type) {
	if model == nil {
		return
	}
	if _, ok := modelsWalked.Load(model); ok {
		return
	}
	found := map[reflect.Type]bool{}
	collectTextTypes(model, map[reflect.Type]bool{}, found)
	textTypesMu.Lock()
	added := false
	for t := range found {
		if !knownTextTypes[t] {
			knownTextTypes[t] = true
			textTypes = append(textTypes, t)
			added = true
		}
	}
	if added {
		generation := textGeneration.Add(1)
		// Codecs of an older generation are no longer handed out.
		codecs.Range(func(key, _ any) bool {
			if key.(codecKey).generation < generation {
				codecs.Delete(key)
			}
			return true
		})
	}
	textTypesMu.Unlock()
	modelsWalked.Store(model, struct{}{})
}

func collectTextTypes(t reflect.Type, seen, found map[reflect.Type]bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if seen[t] {
		return
	}
	seen[t] = true
	if isTextType(t) {
		found[t] = true
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if f.IsExported() && f.Tag.Get("form") != "-" {
				collectTextTypes(f.Type, seen, found)
			}
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		collectTextTypes(t.Elem(), seen, found)
	}
}

// knownTextTypesNow returns the text types known so far.
func knownTextTypesNow() []reflect.Type {
	textTypesMu.Lock()
	defer textTypesMu.Unlock()
	return append([]reflect.Type(nil), textTypes...)
}

// textOf writes v, a value of a text type, as its text.
func textOf(v reflect.Value) (string, error) {
	if m, ok := v.Interface().(encoding.TextMarshaler); ok {
		b, err := m.MarshalText()
		return string(b), err
	}
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	b, err := p.Interface().(encoding.TextMarshaler).MarshalText()
	return string(b), err
}

// fromText reads text into a new value of t, a text type, and returns a
// pointer to it; empty text is t's zero value.
func fromText(t reflect.Type, text string) (reflect.Value, error) {
	p := reflect.New(t)
	if text == "" {
		return p, nil
	}
	err := p.Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(text))
	return p, err
}

// registerTextTypes teaches a codec's encoder and decoder the text types: each
// as a value, a pointer (empty when nil), and a list of either.
func registerTextTypes(encoder *form.Encoder, decoder *form.Decoder, types []reflect.Type) {
	for _, t := range types {
		pt := reflect.PointerTo(t)
		value, pointer := reflect.Zero(t).Interface(), reflect.Zero(pt).Interface()
		values, pointers := reflect.Zero(reflect.SliceOf(t)).Interface(), reflect.Zero(reflect.SliceOf(pt)).Interface()

		encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
			s, err := textOf(reflect.ValueOf(x))
			return []string{s}, err
		}, value)
		encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
			v := reflect.ValueOf(x)
			if v.IsNil() {
				return []string{""}, nil
			}
			s, err := textOf(v.Elem())
			return []string{s}, err
		}, pointer)
		encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
			v := reflect.ValueOf(x)
			out := make([]string, v.Len())
			for i := range out {
				item := v.Index(i)
				if item.Kind() == reflect.Pointer {
					if item.IsNil() {
						continue
					}
					item = item.Elem()
				}
				s, err := textOf(item)
				if err != nil {
					return nil, err
				}
				out[i] = s
			}
			return out, nil
		}, values, pointers)

		decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
			text := ""
			if len(vals) > 0 {
				text = vals[0]
			}
			p, err := fromText(t, text)
			return p.Elem().Interface(), err
		}, value)
		decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
			// An empty value is none at all, as for other pointer fields.
			if len(vals) == 0 || vals[0] == "" {
				return pointer, nil
			}
			p, err := fromText(t, vals[0])
			return p.Interface(), err
		}, pointer)
		// In a list, a lone empty value is none at all; among others, an empty
		// value keeps its place as the zero value (or nil for pointers).
		for _, list := range []reflect.Type{reflect.SliceOf(t), reflect.SliceOf(pt)} {
			decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
				if noValues(vals) {
					return reflect.MakeSlice(list, 0, 0).Interface(), nil
				}
				out := reflect.MakeSlice(list, len(vals), len(vals))
				for i, text := range vals {
					if text == "" {
						continue
					}
					p, err := fromText(t, text)
					if err != nil {
						return nil, err
					}
					if list.Elem().Kind() == reflect.Pointer {
						out.Index(i).Set(p)
					} else {
						out.Index(i).Set(p.Elem())
					}
				}
				return out.Interface(), nil
			}, reflect.Zero(list).Interface())
		}
	}
}
