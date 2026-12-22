package field

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type BaseFormFieldLayoutResolvable[T core.Model] struct {
	*BaseFormFieldResolvable[T]
	SchemaArr                    tools.Resolvable[*ctxform.FormSubmit[T], []IFormFieldResolvable[T]]
	SchemaMap                    tools.Resolvable[*ctxform.FormSubmit[T], map[string]IFormFieldResolvable[T]]
	SchemaArrResolutionMutations []func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T]
	SchemaColumnsArr             tools.Resolvable[*ctxform.Field[T], map[string]int]
	// schemaChildren holds the direct child fields registered via SetSchemaArr,
	// for Copy to copy.
	schemaChildren []IFormFieldResolvable[T]
}

// NewBaseFormFieldLayoutResolvable returns the base of a layout named key: a
// name of its own, or for a repeater its model field's, a string or a ref.Ref.
func NewBaseFormFieldLayoutResolvable[T core.Model, K ref.Key](key K) *BaseFormFieldLayoutResolvable[T] {
	RegisterBaseFormFieldLayoutResolvers[T]()
	bffr := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      NewBaseFormFieldResolvable[T](key),
		SchemaArr:                    tools.Resolvable[*ctxform.FormSubmit[T], []IFormFieldResolvable[T]]{StaticValue: []IFormFieldResolvable[T]{}},
		SchemaMap:                    tools.Resolvable[*ctxform.FormSubmit[T], map[string]IFormFieldResolvable[T]]{StaticValue: map[string]IFormFieldResolvable[T]{}},
		SchemaArrResolutionMutations: make([]func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T], 0),
		SchemaColumnsArr:             tools.Resolvable[*ctxform.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
	// Layouts are TRANSPARENT to the data path by default. The base
	// field resolvable populates DataSegmentStr with the field's name
	// for leaf-field behaviour; clear it back to "" here so that
	// presentational layouts (FormTabs, FormFieldSet, FormCard,
	// FormGrid, FormWizard, etc.) don't accidentally inject their own
	// name into descendants' HTML form names.
	bffr.DataSegmentStr = ""
	bffr.layout = true
	bffr.relationships = childRelationships
	return bffr
}

// SetSchemaArr will wrap the chosen schema for a form field layout inside a resolvable
// Most layouts don't need to resolve their fields at runtime, like a grid, since what you see is what you get
// However, for a component like a repeater, we do have to resolve the fields at runtime based on the current count
// of repeater elements.
func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaArr(arr []IFormFieldResolvable[T]) {
	children := make([]IFormFieldResolvable[T], len(arr))
	copy(children, arr)

	node := brfl.FieldNode()
	nodes := make([]*FieldNode, len(children))
	for i, f := range children {
		child := f.FieldNode()
		// Pass actions up.
		brfl.Actionable.SubActionable(child.Actionable())
		child.SetParent(node)
		nodes[i] = child
	}
	// The children take the layout's form route, and it needs their
	// relationships.
	node.SetChildren(nodes)
	brfl.schemaChildren = children

	tools.SetFieldValue(&brfl.SchemaArr, func(ctx *ctxform.FormSubmit[T]) []IFormFieldResolvable[T] {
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
	tools.SetFieldValue(&brfl.SchemaMap, func(ctx *ctxform.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
		var schemaMap = make(map[string]IFormFieldResolvable[T])
		for _, f := range brfl.SchemaArr.Get(ctx) {
			// Key on the form identifier so live updates from the
			// browser find their target. Presentational layouts
			// (data-transparent) are keyed by tree path to avoid
			// colliding with their data-shaping ancestor.
			schemaMap[f.FieldNode().FormIdentifier()] = f
			if layout, ok := f.(IFormFieldLayoutResolvable[T]); ok {
				schemaMap = tools.MergeMaps(schemaMap, layout.GetFieldMap(ctx))
			}
		}
		return schemaMap
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields(ctx *ctxform.FormSubmit[T]) []IFormFieldResolvable[T] {
	return brfl.SchemaArr.Get(ctx)
}
func (brfl *BaseFormFieldLayoutResolvable[T]) GetFieldMap(ctx *ctxform.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
	return brfl.SchemaMap.Get(ctx)
}
func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *ctxform.Field[T]) *BaseFormFieldLayoutConcrete {
	return registry.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {
	copied := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      brfl.BaseFormFieldResolvable.Copy(),
		SchemaColumnsArr:             brfl.SchemaColumnsArr,
		SchemaArrResolutionMutations: brfl.SchemaArrResolutionMutations,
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
