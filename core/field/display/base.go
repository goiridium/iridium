// Package display holds display fields: a record's values shown as text,
// badges, icons, images, colours, key-value pairs and repeated items, in
// place of inputs.
//
// A display field sits in a form's schema like any field, so grids, cards,
// fieldsets and tabs lay it out, and a form can mix display fields with
// inputs. A view page is a form of display fields.
//
// Every display field is read-only: it is filled from the record like a
// field, a submission never changes its value, and it is never saved into
// the model.
//
// Only the builders are generic, and only in the model. What a field
// resolves to and its view are the same for every model.
package display

import (
	stdcontext "context"
	"io"
	"strings"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/i18n"
)

// base is what every display field backed by one value shares: a read-only
// custom field carrying the record's value through the form, and the
// options that pick and format what is shown.
type base[T core.Model] struct {
	custom      *components.CustomResolvable[T]
	state       func(ctx *ctxForm.Field[T]) []string
	format      func(value string, ctx *ctxForm.Field[T]) string
	placeholder tools.Resolvable[*ctxForm.Field[T], string]
	copyable    tools.Resolvable[*ctxForm.Field[T], bool]
}

func newBase[T core.Model](name string) base[T] {
	return base[T]{custom: components.NewCustomResolvable[T](name).ReadOnly()}
}

func (b base[T]) copy() base[T] {
	b.custom = b.custom.Copy().(*components.CustomResolvable[T])
	return b
}

// resolve resolves the field's custom field and renders it with view. The
// values and view are worked out when the form renders, so State and
// Format callbacks don't run while a form validates or saves.
func (b *base[T]) resolve(ctx *ctxForm.Field[T], view func(f Field, ctx *ctxForm.Field[T]) templ.Component) field.IField {
	resolved := b.custom.Resolve(ctx)
	cc, ok := resolved.(*components.CustomConcrete)
	if !ok {
		// An app's resolver override returned another field: render it.
		return resolved
	}
	cc.TemplComponent = templ.ComponentFunc(func(renderCtx stdcontext.Context, w io.Writer) error {
		return view(b.field(ctx, cc), ctx).Render(renderCtx, w)
	})
	return cc
}

// field is the shared part of what the field's view renders: its label and
// place, and its non-blank values with the text shown for each.
func (b *base[T]) field(ctx *ctxForm.Field[T], cc *components.CustomConcrete) Field {
	raw := cc.GetValue()
	if b.state != nil {
		raw = b.state(ctx)
	}
	values := make([]Value, 0, len(raw))
	for _, value := range raw {
		if strings.TrimSpace(value) == "" {
			continue
		}
		text := value
		if b.format != nil {
			text = b.format(value, ctx)
		}
		values = append(values, Value{Raw: value, Text: text})
	}
	return Field{
		BaseFormFieldConcrete: cc.BaseFormFieldConcrete,
		Values:                values,
		PlaceholderStr:        b.placeholder.Get(ctx),
		CopyableBool:          b.copyable.Get(ctx),
	}
}

// Field is the part every display field's view shares: the field's label
// and place, its values and its placeholder.
type Field struct {
	*field.BaseFormFieldConcrete
	Values         []Value
	PlaceholderStr string
	CopyableBool   bool
}

// Value is one value of a display field: the value itself, and the text
// shown for it.
type Value struct {
	Raw  string
	Text string
}

// IsEmpty reports whether the field has no value to show.
func (f *Field) IsEmpty() bool {
	return len(f.Values) == 0
}

// IsDisabled is false: a display field never looks disabled, even inside a
// disabled layout or a display repeater. Field is only what a view reads;
// the form sees the field's custom field.
func (f *Field) IsDisabled() bool {
	return false
}

// LabelTargetID: a display field has no control for its label to activate;
// its value names the label in aria-labelledby.
func (f *Field) LabelTargetID() string {
	return ""
}

// CopyAttributes are the attributes of an element that copies value to the
// clipboard when clicked, or none when the field isn't copyable.
func (f *Field) CopyAttributes(ctx stdcontext.Context, value string) templ.Attributes {
	if !f.CopyableBool {
		return nil
	}
	return templ.Attributes{
		"x-data":          "global_display_copy",
		"data-copy-value": value,
		"title":           i18n.T(ctx, "ui.clipboard.copy_value"),
		"@click.prevent":  "copy",
	}
}
