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
}

func NewBaseFormFieldLayoutResolvable[T core.Model](name string) *BaseFormFieldLayoutResolvable[T] {
	bffr := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      NewBaseFormFieldResolvable[T](name),
		SchemaArr:                    tools.Resolvable[*ctxForm.FormSubmit[T], []IFormFieldResolvable[T]]{StaticValue: []IFormFieldResolvable[T]{}},
		SchemaMap:                    tools.Resolvable[*ctxForm.FormSubmit[T], map[string]IFormFieldResolvable[T]]{StaticValue: map[string]IFormFieldResolvable[T]{}},
		SchemaArrResolutionMutations: make([]func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T], 0),
		SchemaColumnsArr:             tools.Resolvable[*ctxForm.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		FieldRelationships:           make(map[string]any),
	}
	return bffr
}

// SetSchemaArr will wrap the chosen schema for a form field layout inside a resolvable
// Most layouts don't need to resolve their fields at runtime, like a grid, since what you see is what you get
// However, for a component like a repeater, we do have to resolve the fields at runtime based on the current count
// of repeater elements.
func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaArr(arr []IFormFieldResolvable[T]) {
	// Set parent references
	for _, f := range arr {
		// Pass actions up.
		brfl.Actionable.SubActionable(f.GetActionable())

		// Maintain a parent layout reference.
		f.ISetParentLayout(brfl)

		// Track field relationships
		maps.Copy(brfl.FieldRelationships, f.GetFieldRelationship())
	}

	tools.SetFieldValue(&brfl.SchemaArr, func(ctx *ctxForm.FormSubmit[T]) []IFormFieldResolvable[T] {
		for _, f := range arr {
			for _, x := range brfl.SchemaArrResolutionMutations {
				f = x(f)
			}
		}
		return arr
	})
	brfl.SetSchemaMap()
}

func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaMap() {
	tools.SetFieldValue(&brfl.SchemaMap, func(ctx *ctxForm.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
		var schemaMap = make(map[string]IFormFieldResolvable[T])
		for _, f := range brfl.SchemaArr.Get(ctx) {
			schemaMap[f.GetFormPathNameStr()] = f // TODO- name here is fine so long as all field names are unique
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

func (brfl *BaseFormFieldLayoutResolvable[T]) ISetNestedPrefixKey(prefix string) {
	brfl.BaseFormFieldResolvable.ISetNestedPrefixKey(prefix)
	brfl.SchemaArrResolutionMutations = append(brfl.SchemaArrResolutionMutations, func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T] {
		resolvable.ISetNestedPrefixKey(prefix)
		return resolvable
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) ISetRelationshipPrefixKey(prefix string) {
	brfl.BaseFormFieldResolvable.ISetRelationshipPrefixKey(prefix)
	brfl.SchemaArrResolutionMutations = append(brfl.SchemaArrResolutionMutations, func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T] {
		resolvable.ISetRelationshipPrefixKey(prefix)
		return resolvable
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *ctxForm.Field[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (bf *BaseFormFieldLayoutResolvable[T]) ISetFormRoute(fn routes.SlugResolver) {
	bf.SlugResolver = fn
	bf.SchemaArrResolutionMutations = append(bf.SchemaArrResolutionMutations, func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T] {
		resolvable.ISetFormRoute(fn)
		return resolvable
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {

	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      brfl.BaseFormFieldResolvable.Copy(),
		SchemaArr:                    brfl.SchemaArr,
		SchemaColumnsArr:             brfl.SchemaColumnsArr,
		SchemaArrResolutionMutations: brfl.SchemaArrResolutionMutations,
		SchemaMap:                    brfl.SchemaMap,
	}
}
