package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"

	"github.com/iridiumgo/iridium/core/field"
	util2 "github.com/iridiumgo/iridium/core/field/util"
	"github.com/iridiumgo/iridium/core/util"
)

type CardResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	DescriptionStr        util.Resolvable[*ctxPage.FieldContext[T], string]
	InlineBool            util.Resolvable[*ctxPage.FieldContext[T], bool]
	AsideBool             util.Resolvable[*ctxPage.FieldContext[T], bool]
	CollapsableBool       util.Resolvable[*ctxPage.FieldContext[T], bool]
	StartCollapsedBool    util.Resolvable[*ctxPage.FieldContext[T], bool]
	CollapseDurationMsInt util.Resolvable[*ctxPage.FieldContext[T], int]
	CollapseMinPxInt      util.Resolvable[*ctxPage.FieldContext[T], int]
	NoHeaderBool          util.Resolvable[*ctxPage.FieldContext[T], bool]
	HeaderPositionStr     util.Resolvable[*ctxPage.FieldContext[T], string]
}

func NewCardResolvable[T core.Model](name string) *CardResolvable[T] {
	return &CardResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		CollapseDurationMsInt:         util.Resolvable[*ctxPage.FieldContext[T], int]{IsStatic: true, StaticValue: 500},
		CollapseMinPxInt:              util.Resolvable[*ctxPage.FieldContext[T], int]{IsStatic: true, StaticValue: 0},
	}
}

func (rg *CardResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CardResolvable[T]{
		BaseFormFieldLayoutResolvable: rg.BaseFormFieldLayoutResolvable.Copy(),
		DescriptionStr:                rg.DescriptionStr,
		InlineBool:                    rg.InlineBool,
		AsideBool:                     rg.AsideBool,
		CollapsableBool:               rg.CollapsableBool,
		StartCollapsedBool:            rg.StartCollapsedBool,
		CollapseDurationMsInt:         rg.CollapseDurationMsInt,
		CollapseMinPxInt:              rg.CollapseMinPxInt,
		NoHeaderBool:                  rg.NoHeaderBool,
		HeaderPositionStr:             rg.HeaderPositionStr,
	}
}

func (rg *CardResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*CardResolvable[T], *CardConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.CardResolver, rg,
	)
}

func (rg *CardResolvable[T]) Label(value string) *CardResolvable[T] {
	util.SetFieldValue(&rg.LabelStr, value)
	return rg
}

func (rg *CardResolvable[T]) LabelFn(value func(ctx *ctxPage.FieldContext[T]) string) *CardResolvable[T] {
	util.SetFieldValue(&rg.LabelStr, value)
	return rg
}

func (rg *CardResolvable[T]) Description(value string) *CardResolvable[T] {
	util.SetFieldValue(&rg.DescriptionStr, value)
	return rg
}

func (rg *CardResolvable[T]) DescriptionFn(value func(ctx *ctxPage.FieldContext[T]) string) *CardResolvable[T] {
	util.SetFieldValue(&rg.DescriptionStr, value)
	return rg
}

func (rg *CardResolvable[T]) Inline() *CardResolvable[T] {
	util.SetFieldValue(&rg.InlineBool, true)
	return rg
}

func (rg *CardResolvable[T]) InlineFn(value func(ctx *ctxPage.FieldContext[T]) bool) *CardResolvable[T] {
	util.SetFieldValue(&rg.InlineBool, value)
	return rg
}

func (rg *CardResolvable[T]) Aside() *CardResolvable[T] {
	util.SetFieldValue(&rg.AsideBool, true)
	return rg
}

func (rg *CardResolvable[T]) AsideFn(value func(ctx *ctxPage.FieldContext[T]) bool) *CardResolvable[T] {
	util.SetFieldValue(&rg.AsideBool, value)
	return rg
}

func (rg *CardResolvable[T]) RightHeader() *CardResolvable[T] {
	util.SetFieldValue(&rg.HeaderPositionStr, "right")
	return rg
}

func (rg *CardResolvable[T]) LeftHeader() *CardResolvable[T] {
	util.SetFieldValue(&rg.HeaderPositionStr, "left")
	return rg
}

// HeaderPositionFn allows for dynamically changing any of the lateral varients' header position. Should provide either
// `left` or `right` as an option.
func (rg *CardResolvable[T]) HeaderPositionFn(value func(ctx *ctxPage.FieldContext[T]) string) *CardResolvable[T] {
	util.SetFieldValue(&rg.HeaderPositionStr, value)
	return rg
}

func (rg *CardResolvable[T]) Collapsable() *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapsableBool, true)
	return rg
}

func (rg *CardResolvable[T]) CollapsableFn(value func(ctx *ctxPage.FieldContext[T]) bool) *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapsableBool, value)
	return rg
}

func (rg *CardResolvable[T]) StartCollapsed() *CardResolvable[T] {
	util.SetFieldValue(&rg.StartCollapsedBool, true)
	return rg
}

func (rg *CardResolvable[T]) StartCollapsedFn(value func(ctx *ctxPage.FieldContext[T]) bool) *CardResolvable[T] {
	util.SetFieldValue(&rg.StartCollapsedBool, value)
	return rg
}

func (rg *CardResolvable[T]) CollapseDurationMs(value int) *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapseDurationMsInt, value)
	return rg
}

func (rg *CardResolvable[T]) CollapseDurationMsFn(value func(ctx *ctxPage.FieldContext[T]) int) *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapseDurationMsInt, value)
	return rg
}

func (rg *CardResolvable[T]) CollapseMinPx(value int) *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapseMinPxInt, value)
	return rg
}

func (rg *CardResolvable[T]) CollapseMinPxFn(value func(ctx *ctxPage.FieldContext[T]) int) *CardResolvable[T] {
	util.SetFieldValue(&rg.CollapseMinPxInt, value)
	return rg
}

func (rg *CardResolvable[T]) NoHeader() *CardResolvable[T] {
	util.SetFieldValue(&rg.NoHeaderBool, true)
	return rg
}

func (rg *CardResolvable[T]) NoHeaderFn(value func(ctx *ctxPage.FieldContext[T]) bool) *CardResolvable[T] {
	util.SetFieldValue(&rg.NoHeaderBool, value)
	return rg
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Schema defines the fields that will be rendered in this layout.
func (rg *CardResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *CardResolvable[T] {
	rg.SchemaArr = fields
	for _, f := range fields {
		f.ISetNestedPrefixKey(rg.FormPathNameStr)
		rg.SchemaMap[f.GetName()] = f // TODO- name here is fine so long as all field names are unique
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			rg.SchemaMap = util.MergeMaps(rg.SchemaMap, layout.GetFieldMap())
		}
	}
	return rg
}

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *CardResolvable[T]) SchemaColumnsFixed(columns int) *CardResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, util2.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *CardResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxPage.FieldContext[T]) int) {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, func(ctx *ctxPage.FieldContext[T]) map[string]int {
		return util2.ColumnSpanFixed(spans(ctx))
	})
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *CardResolvable[T]) SchemaColumns(spans map[string]int) *CardResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *CardResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxPage.FieldContext[T]) map[string]int) *CardResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnsFixed allows you to set a fixed column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *CardResolvable[T]) ColumnsFixed(columns int) *CardResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, util2.ColumnSpanFixed(columns))
	return rg
}

// ColumnsFixedFn is a callback wrapper for ColumnsFixed
func (rg *CardResolvable[T]) ColumnsFixedFn(spans func(ctx *ctxPage.FieldContext[T]) int) {
	util.SetFieldValue(&rg.ColumnSpanMap, func(ctx *ctxPage.FieldContext[T]) map[string]int {
		return util2.ColumnSpanFixed(spans(ctx))
	})
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *CardResolvable[T]) ColumnSpan(spans map[string]int) *CardResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *CardResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.FieldContext[T]) map[string]int) *CardResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *CardResolvable[T]) ColumnSpanFull() *CardResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// Attributes allows you to provide custom attributes applied inline to your layout's <div/> element.'
func (rg *CardResolvable[T]) Attributes(attributes map[string]any) *CardResolvable[T] {
	util.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *CardResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.FieldContext[T]) map[string]any) *CardResolvable[T] {
	util.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// END GENERATED METHODS
