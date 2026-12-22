package form

import (
	"encoding"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-playground/form"

	"github.com/goiridium/iridium/internal/modelcycle"
)

// Text types //

// A text type is one the model codec can't see into, which writes and reads
// itself as text: an array (uuid.UUID), a byte slice (net.IP), or a struct
// without exported fields (decimal.Decimal, netip.Addr, big.Int), with both
// MarshalText and UnmarshalText; or, failing those, with MarshalJSON and
// UnmarshalJSON, whose text is a JSON document (json.RawMessage,
// gorm.io/datatypes' JSON). The codec writes each as its text, one value, and
// reads it back with the matching Unmarshal. A type it can see into, and a
// named string or number such as an enum, is written as before.

var (
	textMarshalerType   = reflect.TypeFor[encoding.TextMarshaler]()
	textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()
	jsonMarshalerType   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshalerType = reflect.TypeFor[json.Unmarshaler]()
)

// textForm is how a text type writes itself: as text, or as JSON.
type textForm uint8

const (
	notText textForm = iota
	asText
	asJSON
)

func textFormOf(t reflect.Type) textForm {
	if t == reflect.TypeFor[time.Time]() {
		return notText
	}
	switch t.Kind() {
	case reflect.Array:
	case reflect.Slice:
		if t.Elem().Kind() != reflect.Uint8 {
			return notText
		}
	case reflect.Struct:
		for i := range t.NumField() {
			if t.Field(i).IsExported() {
				return notText
			}
		}
	default:
		return notText
	}
	pointer := reflect.PointerTo(t)
	switch {
	case (t.Implements(textMarshalerType) || pointer.Implements(textMarshalerType)) && pointer.Implements(textUnmarshalerType):
		return asText
	case (t.Implements(jsonMarshalerType) || pointer.Implements(jsonMarshalerType)) && pointer.Implements(jsonUnmarshalerType):
		return asJSON
	}
	return notText
}

func isTextType(t reflect.Type) bool { return textFormOf(t) != notText }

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
func textOf(v reflect.Value, form textForm) (string, error) {
	// A JSON type with nothing in it, as NULL is read, is no value, rather
	// than "null", which a save would store as a document.
	if form == asJSON && v.IsZero() {
		return "", nil
	}
	m := v.Interface()
	if form == asText {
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
func fromText(t reflect.Type, form textForm, text string) (reflect.Value, error) {
	p := reflect.New(t)
	if text == "" {
		return p, nil
	}
	if form == asText {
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
		written := textFormOf(t)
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
