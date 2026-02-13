package repeater

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

/*
TODO - need to move the repeaters logic server side. Adding and duplicating components should be done server side.
We'll insert a new row as an endpoint. We can just create a /add with an option id to duplicate a row and then only return
the row's id.
*/

type RepeaterResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   util.Resolvable[*ctxPage.Field[T], bool]
	DeleteableBool    util.Resolvable[*ctxPage.Field[T], bool]
	DuplicateableBool util.Resolvable[*ctxPage.Field[T], bool]
	CollapsableBool   util.Resolvable[*ctxPage.Field[T], bool]
	gridCount         util.Resolvable[*ctxPage.FormSubmit[T], int]
	AddRoute          string
}

func NewRepeaterResolvable[T core.Model](name string) *RepeaterResolvable[T] {
	rr := &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
	util.SetFieldValue(&rr.gridCount, func(ctx *ctxPage.FormSubmit[T]) int {
		// Check to see if we recieved a count (from front-end)
		for key, val := range ctx.Data {
			if strings.Contains(key, name+"._Count") && len(val) > 0 {
				count, err := strconv.Atoi(val[0])
				if err != nil || count < 0 {
					count = 0
				}
				return count
			}
		}

		// If no count, we're probably sourcing the data from the server. We should try to determine the count based off the keys
		count := 0
		for key, _ := range ctx.Data {
			// This is a bit kludgey admittedly. Perhaps the decoder can include some sizing information.. Don't know how easy that is however.
			if strings.Contains(key, name) && key != name {
				idx := strings.Index(key, "[")
				num, err := strconv.Atoi(key[idx+1 : idx+2])
				if err != nil {
					num = 0
				}
				count = max(count, num)
			}
		}
		return count + 1
	})

	// Setup add method
	rr.Actionable.Register(name+routes.RepeaterAdd, func(route string, mux wrapper.IMux) {
		rr.AddRoute = route
		bootstrap.RegisterAction[*RepeaterResolvable[T], *ctxPage.FormSubmit[T]](
			route, func(ctx *ctxPage.FormSubmit[T]) {
				r, w := ctx.Request, ctx.Writer
				c := context.WithValue(r.Context(), "adding_repeater", true)
				ctx.Request = r.WithContext(c)

				schemas := rr.SchemaArr.Get(ctx)
				firstRepeater, ok := schemas[len(schemas)-1].(*RepeaterCardResolvable[T])
				if !ok {
					http.Error(w, "Could not find first repeater", http.StatusInternalServerError)
					return
				}
				rcc := firstRepeater.Resolve(&ctxPage.Field[T]{
					FormSubmit: *ctx,
					Data:       ctx.Data,
				})
				comp := rcc.Component()
				w.Header().Set("Content-Type", "text/html")
				err := comp.Render(r.Context(), w)
				if err != nil {
					http.Error(w, "Could not render component", http.StatusInternalServerError)
					return
				}
			}, rr, mux,
		)
	})
	return rr
}

//func (rg *RepeaterResolvable[T]) Reorderable() *RepeaterResolvable[T] {
//	util.SetFieldValue(&rg.ReorderableBool, true)
//	return rg
//}
//
//func (rg *RepeaterResolvable[T]) ReorderableFn(reorderable func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
//	util.SetFieldValue(&rg.ReorderableBool, reorderable)
//	return rg
//}

func (rg *RepeaterResolvable[T]) Deleteable() *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.DeleteableBool, true)
	return rg
}

func (rg *RepeaterResolvable[T]) DeleteableFn(deleteable func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.DeleteableBool, deleteable)
	return rg
}

//
//func (rg *RepeaterResolvable[T]) Duplicateable() *RepeaterResolvable[T] {
//	util.SetFieldValue(&rg.DuplicateableBool, true)
//	return rg
//}
//
//func (rg *RepeaterResolvable[T]) DuplicateableFn(duplicateable func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
//	util.SetFieldValue(&rg.DuplicateableBool, duplicateable)
//	return rg
//}

func (rg *RepeaterResolvable[T]) Collapsable() *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.CollapsableBool, true)
	return rg
}

func (rg *RepeaterResolvable[T]) CollapsableFn(collapsable func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.CollapsableBool, collapsable)
	return rg
}

func (rr *RepeaterResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: rr.BaseFormFieldLayoutResolvable.Copy(),
		ReorderableBool:               rr.ReorderableBool,
		DeleteableBool:                rr.DeleteableBool,
		DuplicateableBool:             rr.DuplicateableBool,
		CollapsableBool:               rr.CollapsableBool,
	}
}

func (rg *RepeaterResolvable[T]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*RepeaterResolvable[T], *RepeaterConcrete, *ctxPage.Field[T]](
		ctx, resolvers.RepeaterResolver, rg,
	)
}

// Schema defines the fields that will be rendered in this layout.
func (rg *RepeaterResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterResolvable[T] {
	// You may be curious WHY we have to go about parsing and generating these fields here
	// instead of how we traditionally generate renderable fields at the resolution step,
	// Well that's because this is a repeater & to be able to reference different repeater elements using
	// our form setters/getters, we need to dynamically generate these duplicated fields before ever resolving the repeater.
	// So they can eventually be understood in our form pipeline. It's unfortuantely a bit more complicated than normal :/
	util.SetFieldValue(&rg.SchemaArr, func(ctx *ctxPage.FormSubmit[T]) []field.IFormFieldResolvable[T] {
		originalFields := fields
		finalFields := make([]field.IFormFieldResolvable[T], 0)
		currentRepeaterCardCount := rg.gridCount.Get(ctx)
		if ctx.Request.Context().Value("adding_repeater") != nil {
			currentRepeaterCardCount++
		}
		for i := range currentRepeaterCardCount {
			logger.Debug("Creating new repeater card for index %d", i)
			// Create a new repeater card

			// Copy the inital fields
			var newFields []field.IFormFieldResolvable[T]
			for _, f := range originalFields {
				newField := f.Copy()
				for _, x := range rg.SchemaArrResolutionMutations {
					newField = x(newField)
				}
				newFields = append(newFields, newField)
			}

			rcr := rg.generateRepeaterCard(i)
			rcr.Schema(newFields...)
			rcr.Index = i
			// Set the parent element of this new card to the actual repeater.
			rcr.ISetParentLayout(rg.BaseFormFieldLayoutResolvable)
			finalFields = append(
				finalFields,
				rcr,
			)
		}
		return finalFields
	})
	rg.SetSchemaMap()
	return rg
}

func (rg *RepeaterResolvable[T]) generateRepeaterCard(index int) *RepeaterCardResolvable[T] {
	//card := NewRepeaterCardResolvable[T](fmt.Sprintf("%d", index))
	card := NewRepeaterCardResolvable[T](fmt.Sprintf("%d", index))
	card.SchemaColumnsArr = rg.SchemaColumnsArr
	card.Index = index
	card.ReorderableBool = rg.ReorderableBool
	card.DeleteableBool = rg.DeleteableBool
	card.DuplicateableBool = rg.DuplicateableBool
	card.CollapsableBool = rg.CollapsableBool
	card.DisabledBool = rg.DisabledBool
	return card
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *RepeaterResolvable[T]) SchemaColumnsFixed(columns int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *RepeaterResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxPage.Field[T]) int) {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, func(ctx *ctxPage.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *RepeaterResolvable[T]) SchemaColumns(spans map[string]int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *RepeaterResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnsFixed allows you to set a fixed column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *RepeaterResolvable[T]) ColumnsFixed(columns int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// ColumnsFixedFn is a callback wrapper for ColumnsFixed
func (rg *RepeaterResolvable[T]) ColumnsFixedFn(spans func(ctx *ctxPage.Field[T]) int) {
	util.SetFieldValue(&rg.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *RepeaterResolvable[T]) ColumnSpan(spans map[string]int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *RepeaterResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *RepeaterResolvable[T]) ColumnSpanFull() *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// Attributes allows you to provide custom attributes applied inline to your layout's <div/> element.'
func (rg *RepeaterResolvable[T]) Attributes(attributes map[string]any) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *RepeaterResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) map[string]any) *RepeaterResolvable[T] {
	util.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *RepeaterResolvable[T]) Hidden() *RepeaterResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *RepeaterResolvable[T]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *RepeaterResolvable[T]) Visible(con ...bool) *RepeaterResolvable[T] {
	if len(con) > 0 {
		util.SetFieldValue(&ir.HiddenBool, !con[0])
	}
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *RepeaterResolvable[T]) VisibleFn(value func(ctx *ctxPage.Field[T]) bool) *RepeaterResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, func(ctx *ctxPage.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// END GENERATED METHODS

// END GENERATED METHODS
// END GENERATED METHODS
