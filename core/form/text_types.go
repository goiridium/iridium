package form

import (
	"encoding"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/go-playground/form"

	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/internal/modelcycle"
	"github.com/goiridium/iridium/internal/texttype"
)

// Text types //

// A text type is one the model codec can't see into, which writes and reads
// itself as text or as a JSON document (texttype.Of). The codec writes each as
// its text, one value, and reads it back with the matching Unmarshal. A type it
// can see into, and a named string or number such as an enum, is written as
// before.

func isTextType(t reflect.Type) bool { return texttype.Of(t) != texttype.None }

// holdsJSON reports whether the field at path on the model type holds a JSON
// document. Reading one back from its text can change it: encoding/json gives
// a map of any each number as a float64, which rounds a long one.
func holdsJSON(model reflect.Type, path string) bool {
	if strings.Contains(path, "[") {
		// A row's document may have come from another row of the record.
		return false
	}
	t, ok := fieldutil.ModelFieldType(model, path)
	if !ok {
		return false
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return texttype.Of(t) == texttype.JSON
}

// The text types met in the models the codec has written or read, and the
// pointers met there that lead back to themselves (nilPointers). Each new one
// starts a new generation of codecs (codecFor), which register them all.
var (
	textTypesMu    sync.Mutex
	textTypes      []reflect.Type
	knownTextTypes = map[reflect.Type]bool{}
	textGeneration atomic.Uint64
	modelsWalked   sync.Map
)

// learnTextTypes notes the text types model's fields reach, and the pointers
// there that lead back to themselves, once per model.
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
		if modelcycle.Possible(t) {
			found[t] = true
		}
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
			// The codec writes an embedded struct's fields, exported or not.
			if (f.IsExported() || f.Anonymous) && f.Tag.Get("form") != "-" {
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

// errNotJSON refuses text that isn't a JSON document for a JSON type.
var errNotJSON = errors.New("not a JSON document")

// textOf writes v, a value of a text type written in form, as its text.
func textOf(v reflect.Value, form texttype.Form) (string, error) {
	// A JSON type with nothing in it, as NULL is read, is no value, rather
	// than "null", which a save would store as a document.
	if form == texttype.JSON && v.IsZero() {
		return "", nil
	}
	m := v.Interface()
	if form == texttype.Text {
		if _, ok := m.(encoding.TextMarshaler); !ok {
			m = addressOf(v).Interface()
		}
		b, err := m.(encoding.TextMarshaler).MarshalText()
		return string(b), err
	}
	if _, ok := m.(json.Marshaler); !ok {
		m = addressOf(v).Interface()
	}
	b, err := m.(json.Marshaler).MarshalJSON()
	return string(b), err
}

// addressOf returns a pointer to a copy of v, for methods on the pointer.
func addressOf(v reflect.Value) reflect.Value {
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	return p
}

// fromText reads text into a new value of t, a text type written in form, and
// returns a pointer to it; empty text is t's zero value.
func fromText(t reflect.Type, form texttype.Form, text string) (reflect.Value, error) {
	p := reflect.New(t)
	if text == "" {
		return p, nil
	}
	if form == texttype.Text {
		return p, p.Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(text))
	}
	// encoding/json hands an Unmarshaler only valid JSON, and so does the codec.
	if !json.Valid([]byte(text)) {
		return p, errNotJSON
	}
	return p, p.Interface().(json.Unmarshaler).UnmarshalJSON([]byte(text))
}

// registerTextTypes teaches a codec's encoder and decoder the text types: each
// as a value, a pointer (empty when nil), and a list of either.
func registerTextTypes(encoder *form.Encoder, decoder *form.Decoder, types []reflect.Type) {
	for _, t := range types {
		if t.Kind() == reflect.Pointer {
			registerNilPointer(decoder, t)
			continue
		}
		written := texttype.Of(t)
		pt := reflect.PointerTo(t)
		value, pointer := reflect.Zero(t).Interface(), reflect.Zero(pt).Interface()
		values, pointers := reflect.Zero(reflect.SliceOf(t)).Interface(), reflect.Zero(reflect.SliceOf(pt)).Interface()

		encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
			s, err := textOf(reflect.ValueOf(x), written)
			return []string{s}, err
		}, value)
		encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
			v := reflect.ValueOf(x)
			if v.IsNil() {
				return []string{""}, nil
			}
			s, err := textOf(v.Elem(), written)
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
				s, err := textOf(item, written)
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
			p, err := fromText(t, written, text)
			return p.Elem().Interface(), err
		}, value)
		decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
			// An empty value is none at all, as for other pointer fields.
			if len(vals) == 0 || vals[0] == "" {
				return pointer, nil
			}
			p, err := fromText(t, written, vals[0])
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
					p, err := fromText(t, written, text)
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
