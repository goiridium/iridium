package layout

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/internal/registry"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/tools"
)

type CardResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	DescriptionStr        tools.Resolvable[*ctxform.Field[T], string]
	InlineBool            tools.Resolvable[*ctxform.Field[T], bool]
	AsideBool             tools.Resolvable[*ctxform.Field[T], bool]
	CollapsibleBool       tools.Resolvable[*ctxform.Field[T], bool]
	StartCollapsedBool    tools.Resolvable[*ctxform.Field[T], bool]
	CollapseDurationMsInt tools.Resolvable[*ctxform.Field[T], int]
	CollapseMinPxInt      tools.Resolvable[*ctxform.Field[T], int]
	NoHeaderBool          tools.Resolvable[*ctxform.Field[T], bool]
	HeaderPositionStr     tools.Resolvable[*ctxform.Field[T], string]
}

func NewCard[T core.Model](name string) *CardResolvable[T] {
	RegisterCardResolvers[T]()
	return &CardResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		CollapseDurationMsInt:         tools.Resolvable[*ctxform.Field[T], int]{IsStatic: true, StaticValue: 500},
		CollapseMinPxInt:              tools.Resolvable[*ctxform.Field[T], int]{IsStatic: true, StaticValue: 0},
	}
}

func (rg *CardResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CardResolvable[T]{
		BaseFormFieldLayoutResolvable: rg.BaseFormFieldLayoutResolvable.Copy(),
		DescriptionStr:                rg.DescriptionStr,
		InlineBool:                    rg.InlineBool,
		AsideBool:                     rg.AsideBool,
		CollapsibleBool:               rg.CollapsibleBool,
		StartCollapsedBool:            rg.StartCollapsedBool,
		CollapseDurationMsInt:         rg.CollapseDurationMsInt,
		CollapseMinPxInt:              rg.CollapseMinPxInt,
		NoHeaderBool:                  rg.NoHeaderBool,
		HeaderPositionStr:             rg.HeaderPositionStr,
	}
}

func (rg *CardResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*CardResolvable[T], *CardConcrete, *ctxform.Field[T]](
		ctx, resolvers.CardResolver, rg,
	)
}

func (rg *CardResolvable[T]) Label(value string) *CardResolvable[T] {
	tools.SetFieldValue(&rg.LabelStr, value)
	return rg
}

func (rg *CardResolvable[T]) LabelFn(value func(ctx *ctxform.Field[T]) (string, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.LabelStr, value)
	return rg
}

func (rg *CardResolvable[T]) Description(value string) *CardResolvable[T] {
	tools.SetFieldValue(&rg.DescriptionStr, value)
	return rg
}

func (rg *CardResolvable[T]) DescriptionFn(value func(ctx *ctxform.Field[T]) (string, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.DescriptionStr, value)
	return rg
}

func (rg *CardResolvable[T]) Inline(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&rg.InlineBool, len(on) == 0 || on[0])
	return rg
}

func (rg *CardResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.InlineBool, value)
	return rg
}

func (rg *CardResolvable[T]) Aside(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&rg.AsideBool, len(on) == 0 || on[0])
	return rg
}

func (rg *CardResolvable[T]) AsideFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.AsideBool, value)
	return rg
}

func (rg *CardResolvable[T]) RightHeader() *CardResolvable[T] {
	tools.SetFieldValue(&rg.HeaderPositionStr, "right")
	return rg
}

func (rg *CardResolvable[T]) LeftHeader() *CardResolvable[T] {
	tools.SetFieldValue(&rg.HeaderPositionStr, "left")
	return rg
}

// HeaderPosition sets the header position for lateral cards.
func (rg *CardResolvable[T]) HeaderPosition(value string) *CardResolvable[T] {
	tools.SetFieldValue(&rg.HeaderPositionStr, value)
	return rg
}

// HeaderPositionFn is the per-request variant of HeaderPosition.
func (rg *CardResolvable[T]) HeaderPositionFn(value func(ctx *ctxform.Field[T]) (string, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.HeaderPositionStr, value)
	return rg
}

func (rg *CardResolvable[T]) Collapsible(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapsibleBool, len(on) == 0 || on[0])
	return rg
}

func (rg *CardResolvable[T]) CollapsibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapsibleBool, value)
	return rg
}

func (rg *CardResolvable[T]) StartCollapsed(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&rg.StartCollapsedBool, len(on) == 0 || on[0])
	return rg
}

func (rg *CardResolvable[T]) StartCollapsedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.StartCollapsedBool, value)
	return rg
}

// CollapseDuration sets how long a collapsible card takes to open or close
// (half a second by default).
func (rg *CardResolvable[T]) CollapseDuration(d time.Duration) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapseDurationMsInt, int(tools.Milliseconds(d)))
	return rg
}

// CollapseDurationFn is a callback wrapper for CollapseDuration.
func (rg *CardResolvable[T]) CollapseDurationFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapseDurationMsInt, func(ctx *ctxform.Field[T]) (int, error) {
		d, err := fn(ctx)
		return int(tools.Milliseconds(d)), err
	})
	return rg
}

func (rg *CardResolvable[T]) CollapseMinPx(value int) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapseMinPxInt, value)
	return rg
}

func (rg *CardResolvable[T]) CollapseMinPxFn(value func(ctx *ctxform.Field[T]) (int, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.CollapseMinPxInt, value)
	return rg
}

func (rg *CardResolvable[T]) NoHeader(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&rg.NoHeaderBool, len(on) == 0 || on[0])
	return rg
}

func (rg *CardResolvable[T]) NoHeaderFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.NoHeaderBool, value)
	return rg
}

// Schema defines the fields that will be rendered in this layout.
func (rg *CardResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *CardResolvable[T] {
	rg.SetSchemaArr(fields)

	return rg
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *CardResolvable[T]) SchemaColumnsFixed(columns int) *CardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldutil.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *CardResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return rg
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *CardResolvable[T]) SchemaColumns(spans map[string]int) *CardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *CardResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnSpanFixed allows you to set a fixed column span for your layout, as a field's ColumnSpanFixed does. This is for
// the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the
// SchemaColumns methods.
func (rg *CardResolvable[T]) ColumnSpanFixed(columns int) *CardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFixed(columns))
	return rg
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (rg *CardResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return rg
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *CardResolvable[T]) ColumnSpan(spans map[string]int) *CardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *CardResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *CardResolvable[T]) ColumnSpanFull(on ...bool) *CardResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int(nil))
		return rg
	}
	tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the layout spans the whole grid when it returns true, and
// one column otherwise.
func (rg *CardResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return rg
}

// Attributes adds custom HTML attributes to the layout's outer element (a tab's
// button, a wizard step's section). A class joins the element's own classes. A
// grid or fieldset keeps an x-data given here; a layout with an Alpine
// component of its own (a card, a repeater, tabs, a wizard) drops it, and
// asserts.
func (rg *CardResolvable[T]) Attributes(attributes templ.Attributes) *CardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *CardResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *CardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *CardResolvable[T]) Hidden(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *CardResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *CardResolvable[T]) Visible(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *CardResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// Disabled disables this layout. When a layout is disabled, every form
// component nested underneath it is disabled too (they can not be interacted
// with and are not submitted with the form).
func (ir *CardResolvable[T]) Disabled(on ...bool) *CardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, len(on) == 0 || on[0])
	return ir
}

// DisabledFn is a callback wrapper for Disabled, resolving the disabled state
// per request. When it resolves true, all descendant components are disabled.
func (ir *CardResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

// END GENERATED METHODS
