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
	"errors"
	"io"
	"reflect"
	"strings"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
)

// base is what every display field backed by one value shares: a read-only
// custom field carrying the record's value through the form, and the
// options that pick and format what is shown.
type base[T core.Model] struct {
	custom *fields.CustomResolvable[T]
	state  func(ctx *ctxform.Field[T]) ([]string, error)
	// stateSetter names the setter state was given to, for its error.
	stateSetter string
	format      func(value string, ctx *ctxform.Field[T]) (string, error)
	options     tools.Resolvable[*ctxform.Field[T], collections.IOrderedMap[string, string]]
	placeholder tools.Resolvable[*ctxform.Field[T], string]
	copyable    tools.Resolvable[*ctxform.Field[T], bool]
}

func newBase[T core.Model](name string) base[T] {
	return base[T]{custom: fields.NewCustom[T](name).ReadOnly()}
}

func (b base[T]) copy() base[T] {
	b.custom = b.custom.Copy().(*fields.CustomResolvable[T])
	return b
}

// resolve resolves the field's custom field and renders it with view. The
// values and view are worked out when the form renders, so State and
// Format callbacks don't run while a form validates or saves.
func (b *base[T]) resolve(ctx *ctxform.Field[T], view func(f Field, ctx *ctxform.Field[T]) (templ.Component, error)) field.IField {
	resolved := b.custom.Resolve(ctx)
	cc, ok := resolved.(*fields.CustomConcrete)
	if !ok || cc == nil {
		// An app's resolver override returned another field: render it. Or
		// the resolver failed, which the form answers for.
		return resolved
	}
	cc.TemplComponent = templ.ComponentFunc(func(renderCtx stdcontext.Context, w io.Writer) error {
		// A callback that fails the request (callbackerr) stops the
		// render, and the request answers with its error.
		shown, err := b.field(ctx, cc)
		if err != nil {
			return err
		}
		comp, err := view(shown, ctx)
		if err != nil {
			return err
		}
		if tools.CallbackSkipped(ctx) {
			return errSkipped
		}
		return comp.Render(renderCtx, w)
	})
	return cc
}

// field is the shared part of what the field's view renders: its label and
// place, and its non-blank values with the text shown for each. It returns
// the error of a State or Format callback that failed the request.
func (b *base[T]) field(ctx *ctxform.Field[T], cc *fields.CustomConcrete) (Field, error) {
	if tools.CallbackSkipped(ctx) {
		return Field{}, errSkipped
	}
	raw := cc.GetValue()
	if b.state != nil {
		state, err := b.state(ctx)
		if err != nil {
			return Field{}, tools.CallbackFailed(ctx, b.stateSetter, err)
		}
		raw = state
	}
	labels := format.Labels{
		OptionsMap: b.options.Get(ctx),
		BoolBool:   b.state == nil && fieldutil.HoldsBool(reflect.TypeFor[T](), cc.DataPathStr),
	}
	if len(raw) == 0 {
		raw = []string{""} // Shown only when an option labels it.
	}
	values := make([]Value, 0, len(raw))
	for _, value := range raw {
		text, labelled := labels.Label(ctxbase.RequestContext(ctx), value)
		if !labelled {
			if strings.TrimSpace(value) == "" {
				continue
			}
			text = value
		}
		if b.format != nil {
			formatted, err := b.format(value, ctx)
			if err != nil {
				return Field{}, tools.CallbackFailed(ctx, "FormatFn", err)
			}
			text = formatted
		}
		values = append(values, Value{Raw: value, Text: text})
	}
	shown := Field{
		BaseFormFieldConcrete: cc.BaseFormFieldConcrete,
		Values:                values,
		PlaceholderStr:        b.placeholder.Get(ctx),
		CopyableBool:          b.copyable.Get(ctx),
	}
	if tools.CallbackSkipped(ctx) {
		return Field{}, errSkipped
	}
	return shown, nil
}

func (b *base[T]) setOptions(options []collections.Pair[string, string]) {
	tools.SetFieldValue(&b.options, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(options)))
}

func (b *base[T]) setOptionsFn(fn func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) {
	tools.SetFieldCallback(&b.options, "OptionsFn", tools.MapFn(fn, func(options []collections.Pair[string, string]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(options)
	}))
}

// errSkipped stops the render of a display field once a callback has failed
// the request: the request answers with that callback's error.
var errSkipped = errors.New("display: a callback failed the request")

// valueFn runs fn, the per-value callback given to setter (a badge's
// ColorFn, say), for value. The error it returns fails the request
// (callbackerr), and is returned to stop the render.
func valueFn[T core.Model, V any](ctx *ctxform.Field[T], setter string, fn func(value string, ctx *ctxform.Field[T]) (V, error), value string) (V, error) {
	result, err := fn(value, ctx)
	if err != nil {
		return result, tools.CallbackFailed(ctx, setter, err)
	}
	return result, nil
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
