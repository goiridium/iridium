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

// RepeaterResolvable shows each item of a record's slice field (a []struct,
// or a has-many relationship) with the display fields in its schema, as a
// repeater edits them. It is a disabled repeater underneath: its items come
// from the record, and the server refuses adding, removing or reordering
// them.
type RepeaterResolvable[T core.Model] struct {
	r           *repeater.RepeaterResolvable[T]
	placeholder tools.Resolvable[*ctxform.Field[T], string]
}

// NewRepeater returns a display field showing the items of the
// model's field name.
func NewRepeater[T core.Model](name string) *RepeaterResolvable[T] {
	return &RepeaterResolvable[T]{r: repeater.NewRepeater[T](name).Disabled()}
}

// Form field //

// FieldNode returns the field's name and its place in its form.
func (d *RepeaterResolvable[T]) FieldNode() *field.FieldNode {
	return d.r.FieldNode()
}

// GetFields returns the field's items, as the form fills them.
func (d *RepeaterResolvable[T]) GetFields(ctx *ctxform.FormSubmit[T]) []field.IFormFieldResolvable[T] {
	return d.r.GetFields(ctx)
}

// GetFieldMap returns the field's items by name.
func (d *RepeaterResolvable[T]) GetFieldMap(ctx *ctxform.FormSubmit[T]) map[string]field.IFormFieldResolvable[T] {
	return d.r.GetFieldMap(ctx)
}

// Copy returns an independent copy of the field.
func (d *RepeaterResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	c := *d
	c.r = d.r.Copy().(*repeater.RepeaterResolvable[T])
	return &c
}

// Resolve resolves the field's items; they are rendered through the
// DisplayRepeater view.
func (d *RepeaterResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	resolved := d.r.Resolve(ctx)
	r, ok := resolved.(*repeater.RepeaterConcrete)
	if !ok || r == nil {
		// Another field from an app's override, or none: its resolver
		// failed, which the form answers for.
		return resolved
	}
	return &RepeaterConcrete{RepeaterConcrete: r, PlaceholderStr: d.placeholder.Get(ctx)}
}

// Builders //

// Schema sets the display fields shown for each item. Their names are the
// item's fields: Schema(NewText[T]("Name")) shows each item's
// Name.
func (d *RepeaterResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterResolvable[T] {
	d.r.Schema(fields...)
	return d
}

// SchemaColumns sets each item's grid columns per screen size.
func (d *RepeaterResolvable[T]) SchemaColumns(spans map[string]int) *RepeaterResolvable[T] {
	d.r.SchemaColumns(spans)
	return d
}

// SchemaColumnsFixed sets each item's grid columns for every screen size.
func (d *RepeaterResolvable[T]) SchemaColumnsFixed(columns int) *RepeaterResolvable[T] {
	d.r.SchemaColumnsFixed(columns)
	return d
}

// Relationship names the model relationship the items come from, which a
// driver that loads relationships (GORM preloads them) loads with the
// record, as a repeater's Relationship does.
func (d *RepeaterResolvable[T]) Relationship(relation field.Relationship) *RepeaterResolvable[T] {
	d.r.Relationship(relation)
	return d
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName.
func (d *RepeaterResolvable[T]) Label(label string) *RepeaterResolvable[T] {
	d.r.Label(label)
	return d
}

// LabelFn is the callback variant of Label.
func (d *RepeaterResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *RepeaterResolvable[T] {
	d.r.LabelFn(label)
	return d
}

// Placeholder is the muted text shown when the record has no items.
func (d *RepeaterResolvable[T]) Placeholder(text string) *RepeaterResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// Hidden hides the field. See Visible for the inverse.
func (d *RepeaterResolvable[T]) Hidden(on ...bool) *RepeaterResolvable[T] {
	d.r.Hidden(on...)
	return d
}

// HiddenFn is the callback variant of Hidden.
func (d *RepeaterResolvable[T]) HiddenFn(hidden func(ctx *ctxform.Field[T]) (bool, error)) *RepeaterResolvable[T] {
	d.r.HiddenFn(hidden)
	return d
}

// Visible shows the field; fields are visible by default. See Hidden.
func (d *RepeaterResolvable[T]) Visible(on ...bool) *RepeaterResolvable[T] {
	d.r.Visible(on...)
	return d
}

// VisibleFn is the callback variant of Visible.
func (d *RepeaterResolvable[T]) VisibleFn(visible func(ctx *ctxform.Field[T]) (bool, error)) *RepeaterResolvable[T] {
	d.r.VisibleFn(visible)
	return d
}

// ColumnSpan sets the field's column span per screen size.
func (d *RepeaterResolvable[T]) ColumnSpan(spans map[string]int) *RepeaterResolvable[T] {
	d.r.ColumnSpan(spans)
	return d
}

// ColumnSpanFixed sets one column span for every screen size.
func (d *RepeaterResolvable[T]) ColumnSpanFixed(spans int) *RepeaterResolvable[T] {
	d.r.ColumnSpanFixed(spans)
	return d
}

// ColumnSpanFull spans the whole grid the field is in.
func (d *RepeaterResolvable[T]) ColumnSpanFull(on ...bool) *RepeaterResolvable[T] {
	d.r.ColumnSpanFull(on...)
	return d
}

// Attributes sets attributes on the element holding the items.
func (d *RepeaterResolvable[T]) Attributes(attributes templ.Attributes) *RepeaterResolvable[T] {
	d.r.Attributes(attributes)
	return d
}

// RepeaterConcrete is a resolved display repeater, as its view renders it.
type RepeaterConcrete struct {
	*repeater.RepeaterConcrete
	PlaceholderStr string
}

// Items returns the field's items in their stored order.
func (r *RepeaterConcrete) Items() []*repeater.RepeaterCardConcrete {
	items := make([]*repeater.RepeaterCardConcrete, 0, len(r.Fields))
	for _, f := range r.Fields {
		if item, ok := f.(*repeater.RepeaterCardConcrete); ok {
			items = append(items, item)
		}
	}
	return items
}

// Component renders the field's registered view.
func (r *RepeaterConcrete) Component() templ.Component {
	if r.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.DisplayRepeater, r)
}
