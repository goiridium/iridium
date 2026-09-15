package field

import (
	"maps"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
)

type BaseFormFieldLayoutResolvable[T core.Model] struct {
	*BaseFormFieldResolvable[T]
	SchemaArr                    tools.Resolvable[*ctxForm.FormSubmit[T], []IFormFieldResolvable[T]]
	SchemaMap                    tools.Resolvable[*ctxForm.FormSubmit[T], map[string]IFormFieldResolvable[T]]
	SchemaArrResolutionMutations []func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T]
	SchemaColumnsArr             tools.Resolvable[*ctxForm.Field[T], map[string]int]
	FieldRelationships           map[string]any
	// schemaChildren holds the direct child fields registered via SetSchemaArr.
	// It is used by SetFormRoute to propagate the form's slug resolver eagerly
	schemaChildren []IFormFieldResolvable[T]
}

func NewBaseFormFieldLayoutResolvable[T core.Model](name string) *BaseFormFieldLayoutResolvable[T] {
	RegisterBaseFormFieldLayoutResolvers[T]()
	bffr := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      NewBaseFormFieldResolvable[T](name),
		SchemaArr:                    tools.Resolvable[*ctxForm.FormSubmit[T], []IFormFieldResolvable[T]]{StaticValue: []IFormFieldResolvable[T]{}},
		SchemaMap:                    tools.Resolvable[*ctxForm.FormSubmit[T], map[string]IFormFieldResolvable[T]]{StaticValue: map[string]IFormFieldResolvable[T]{}},
		SchemaArrResolutionMutations: make([]func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T], 0),
		SchemaColumnsArr:             tools.Resolvable[*ctxForm.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		FieldRelationships:           make(map[string]any),
	}
	// Layouts are TRANSPARENT to the data path by default. The base
	// field resolvable populates DataSegmentStr with the field's name
	// for leaf-field behaviour; clear it back to "" here so that
	// presentational layouts (FormTabs, FormFieldSet, FormCard,
	// FormGrid, FormWizard, etc.) don't accidentally inject their own
	// name into descendants' HTML form names.
	bffr.DataSegmentStr = ""
	return bffr
}

// SetSchemaArr will wrap the chosen schema for a form field layout inside a resolvable
// Most layouts don't need to resolve their fields at runtime, like a grid, since what you see is what you get
// However, for a component like a repeater, we do have to resolve the fields at runtime based on the current count
// of repeater elements.
func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaArr(arr []IFormFieldResolvable[T]) {
	children := make([]IFormFieldResolvable[T], len(arr))
	copy(children, arr)

	// Set parent references
	for _, f := range children {
		// Pass actions up.
		brfl.Actionable.SubActionable(f.GetActionable())

		// Maintain a parent layout reference.
		f.SetParentLayout(brfl)

		// Track field relationships
		maps.Copy(brfl.FieldRelationships, f.GetFieldRelationship())
	}

	// Store a direct reference so SetFormRoute can propagate to children
	// eagerly without appending closures to SchemaArrResolutionMutations.
	brfl.schemaChildren = children

	tools.SetFieldValue(&brfl.SchemaArr, func(ctx *ctxForm.FormSubmit[T]) []IFormFieldResolvable[T] {
		resolved := make([]IFormFieldResolvable[T], len(children))
		copy(resolved, children)
		for i, f := range resolved {
			for _, x := range brfl.SchemaArrResolutionMutations {
				f = x(f)
			}
			resolved[i] = f
		}
		return resolved
	})
	brfl.SetSchemaMap()
}

func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaMap() {
	tools.SetFieldValue(&brfl.SchemaMap, func(ctx *ctxForm.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
		var schemaMap = make(map[string]IFormFieldResolvable[T])
		for _, f := range brfl.SchemaArr.Get(ctx) {
			// Key on the form identifier so live updates from the
			// browser find their target. Presentational layouts
			// (data-transparent) are keyed by tree path to avoid
			// colliding with their data-shaping ancestor.
			schemaMap[FormIdentifierFor(f)] = f
			if layout, ok := f.(IFormFieldLayoutResolvable[T]); ok {
				schemaMap = tools.MergeMaps(schemaMap, layout.GetFieldMap(ctx))
			}
		}
		return schemaMap
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields(ctx *ctxForm.FormSubmit[T]) []IFormFieldResolvable[T] {
	return brfl.SchemaArr.Get(ctx)
}
func (brfl *BaseFormFieldLayoutResolvable[T]) GetFieldMap(ctx *ctxForm.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
	return brfl.SchemaMap.Get(ctx)
}
func (brfl *BaseFormFieldLayoutResolvable[T]) GetFieldRelationship() map[string]any {
	return brfl.FieldRelationships
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *ctxForm.Field[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

// SetFormRoute sets the slug resolver on this layout and propagates it
// directly to all known child fields (schemaChildren).
func (bf *BaseFormFieldLayoutResolvable[T]) SetFormRoute(fn routes.SlugResolver) {
	bf.SlugResolver = fn
	for _, child := range bf.schemaChildren {
		child.SetFormRoute(fn)
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {
	copied := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      brfl.BaseFormFieldResolvable.Copy(),
		SchemaColumnsArr:             brfl.SchemaColumnsArr,
		SchemaArrResolutionMutations: brfl.SchemaArrResolutionMutations,
		FieldRelationships:           make(map[string]any),
	}

	// Deep-copy schema children and rewire them under the new copy.
	//
	// The original's SchemaArr closure captures the original children
	// with parent pointers pointing at the original layout instance.
	// Sharing that closure across a copy (as happens when a repeater
	// stamps a card and calls Copy on a presentational layout like a
	// FormFieldSet nested inside the repeater's Schema) would leave the
	// copy's children parented to the original layout, producing stale
	// data-path caches and incorrect gorilla-shaped HTML form names.
	//
	// By deep-copying each child and re-running SetSchemaArr we give the
	// copy its own set of children with parent pointers pointing at the
	// copy, plus a fresh SchemaArr/SchemaMap closure that returns them.
	if len(brfl.schemaChildren) > 0 {
		childCopies := make([]IFormFieldResolvable[T], len(brfl.schemaChildren))
		for i, child := range brfl.schemaChildren {
			childCopies[i] = child.Copy()
		}
		copied.SetSchemaArr(childCopies)
	}

	return copied
}
