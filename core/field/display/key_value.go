package display

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

// KeyValueResolvable shows a record's string pairs, the value a key-value
// field edits ([]collections.Pair[string, string]), as a table of keys and
// values. It is a disabled key-value field underneath: its rows come from
// the record, and the server refuses adding, removing or reordering them.
type KeyValueResolvable[T core.Model] struct {
	kv          *repeater.KeyValueResolvable[T]
	placeholder tools.Resolvable[*ctxform.Field[T], string]
}

// NewKeyValue returns a display field showing the model's field
// name as key-value pairs.
func NewKeyValue[T core.Model](name string) *KeyValueResolvable[T] {
	return &KeyValueResolvable[T]{kv: repeater.NewKeyValue[T](name).Disabled().Deletable(false)}
}

// Form field //

// FieldNode returns the field's name and its place in its form.
func (d *KeyValueResolvable[T]) FieldNode() *field.FieldNode {
	return d.kv.FieldNode()
}

// GetFields returns the field's rows, as the form fills them.
func (d *KeyValueResolvable[T]) GetFields(ctx *ctxform.FormSubmit[T]) []field.IFormFieldResolvable[T] {
	return d.kv.GetFields(ctx)
}

// GetFieldMap returns the field's rows by name.
func (d *KeyValueResolvable[T]) GetFieldMap(ctx *ctxform.FormSubmit[T]) map[string]field.IFormFieldResolvable[T] {
	return d.kv.GetFieldMap(ctx)
}

// Copy returns an independent copy of the field.
func (d *KeyValueResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	c := *d
	c.kv = d.kv.Copy().(*repeater.KeyValueResolvable[T])
	return &c
}

// Resolve resolves the field's rows; they are rendered through the
// DisplayKeyValue view.
func (d *KeyValueResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	resolved := d.kv.Resolve(ctx)
	kv, ok := resolved.(*repeater.KeyValueConcrete)
	if !ok || kv == nil {
		// Another field from an app's override, or none: its resolver
		// failed, which the form answers for.
		return resolved
	}
	return &KeyValueConcrete{KeyValueConcrete: kv, PlaceholderStr: d.placeholder.Get(ctx)}
}

// Builders //

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName.
func (d *KeyValueResolvable[T]) Label(label string) *KeyValueResolvable[T] {
	d.kv.Label(label)
	return d
}

// LabelFn is the callback variant of Label.
func (d *KeyValueResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	d.kv.LabelFn(label)
	return d
}

// KeyLabel sets the heading of the keys' column ("Key" without one).
func (d *KeyValueResolvable[T]) KeyLabel(label string) *KeyValueResolvable[T] {
	d.kv.KeyLabel(label)
	return d
}

// ValueLabel sets the heading of the values' column ("Value" without one).
func (d *KeyValueResolvable[T]) ValueLabel(label string) *KeyValueResolvable[T] {
	d.kv.ValueLabel(label)
	return d
}

// Placeholder is the muted text shown when the record has no pairs.
func (d *KeyValueResolvable[T]) Placeholder(text string) *KeyValueResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// Hidden hides the field. See Visible for the inverse.
func (d *KeyValueResolvable[T]) Hidden(on ...bool) *KeyValueResolvable[T] {
	d.kv.Hidden(on...)
	return d
}

// HiddenFn is the callback variant of Hidden.
func (d *KeyValueResolvable[T]) HiddenFn(hidden func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	d.kv.HiddenFn(hidden)
	return d
}

// Visible shows the field; fields are visible by default. See Hidden.
func (d *KeyValueResolvable[T]) Visible(on ...bool) *KeyValueResolvable[T] {
	d.kv.Visible(on...)
	return d
}

// VisibleFn is the callback variant of Visible.
func (d *KeyValueResolvable[T]) VisibleFn(visible func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	d.kv.VisibleFn(visible)
	return d
}

// ColumnSpan sets the field's column span per screen size.
func (d *KeyValueResolvable[T]) ColumnSpan(spans map[string]int) *KeyValueResolvable[T] {
	d.kv.ColumnSpan(spans)
	return d
}

// ColumnSpanFixed sets one column span for every screen size.
func (d *KeyValueResolvable[T]) ColumnSpanFixed(spans int) *KeyValueResolvable[T] {
	d.kv.ColumnSpanFixed(spans)
	return d
}

// ColumnSpanFull spans the whole grid the field is in.
func (d *KeyValueResolvable[T]) ColumnSpanFull(on ...bool) *KeyValueResolvable[T] {
	d.kv.ColumnSpanFull(on...)
	return d
}

// Attributes sets attributes on the field's table.
func (d *KeyValueResolvable[T]) Attributes(attributes templ.Attributes) *KeyValueResolvable[T] {
	d.kv.Attributes(attributes)
	return d
}

// KeyValueConcrete is a resolved key-value display field, as its view
// renders it.
type KeyValueConcrete struct {
	*repeater.KeyValueConcrete
	PlaceholderStr string
}

// Pair is one row as shown.
type Pair struct {
	Key   string
	Value string
}

// Pairs returns the field's rows in their stored order.
func (kv *KeyValueConcrete) Pairs() []Pair {
	pairs := make([]Pair, 0, len(kv.Fields))
	for _, f := range kv.Fields {
		row, ok := f.(*repeater.RepeaterCardConcrete)
		if !ok {
			continue
		}
		var pair Pair
		fields := row.GetFields()
		if len(fields) > 0 {
			pair.Key = firstValue(fields[0].GetValue())
		}
		if len(fields) > 1 {
			pair.Value = firstValue(fields[1].GetValue())
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// Component renders the field's registered view.
func (kv *KeyValueConcrete) Component() templ.Component {
	if kv.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.DisplayKeyValue, kv)
}
