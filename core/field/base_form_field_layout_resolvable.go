package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[T core.Model] struct {
	*BaseFormFieldResolvable[T]
	SchemaArr                    util.Resolvable[*ctxPage.FormSubmit[T], []IFormFieldResolvable[T]]
	SchemaMap                    util.Resolvable[*ctxPage.FormSubmit[T], map[string]IFormFieldResolvable[T]]
	SchemaArrResolutionMutations []func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T]
	SchemaColumnsArr             util.Resolvable[*ctxPage.Field[T], map[string]int]
}

func NewBaseFormFieldLayoutResolvable[T core.Model](name string) *BaseFormFieldLayoutResolvable[T] {
	bffr := &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable:      NewBaseFormFieldResolvable[T](name),
		SchemaArr:                    util.Resolvable[*ctxPage.FormSubmit[T], []IFormFieldResolvable[T]]{StaticValue: []IFormFieldResolvable[T]{}},
		SchemaMap:                    util.Resolvable[*ctxPage.FormSubmit[T], map[string]IFormFieldResolvable[T]]{StaticValue: map[string]IFormFieldResolvable[T]{}},
		SchemaArrResolutionMutations: make([]func(resolvable IFormFieldResolvable[T]) IFormFieldResolvable[T], 0),
		SchemaColumnsArr:             util.Resolvable[*ctxPage.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
	return bffr
}

// SetSchemaArr will wrap the chosen schema for a form field layout inside a resolvable
// Most layouts don't need to resolve their fields at runtime, like a grid, since what you see is what you get
// However, for a component like a repeater, we do have to resolve the fields at runtime based on the current count
// of repeater elements.
func (brfl *BaseFormFieldLayoutResolvable[T]) SetSchemaArr(arr []IFormFieldResolvable[T]) {
	// Apply a custom resolution callback to each form field apart of this layout.
	for _, f := range arr {
		f.ISetNestedPrefixKey(brfl.FormPathNameStr)
	}

	util.SetFieldValue(&brfl.SchemaArr, func(ctx *ctxPage.FormSubmit[T]) []IFormFieldResolvable[T] {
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
	util.SetFieldValue(&brfl.SchemaMap, func(ctx *ctxPage.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
		var schemaMap = make(map[string]IFormFieldResolvable[T])
		for _, f := range brfl.SchemaArr.Get(ctx) {
			schemaMap[f.GetFormPathNameStr()] = f // TODO- name here is fine so long as all field names are unique
			if layout, ok := f.(IFormFieldLayoutResolvable[T]); ok {
				schemaMap = util.MergeMaps(schemaMap, layout.GetFieldMap(ctx))
			}
		}
		return schemaMap
	})
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields(ctx *ctxPage.FormSubmit[T]) []IFormFieldResolvable[T] {
	return brfl.SchemaArr.Get(ctx)
}
func (brfl *BaseFormFieldLayoutResolvable[T]) GetFieldMap(ctx *ctxPage.FormSubmit[T]) map[string]IFormFieldResolvable[T] {
	return brfl.SchemaMap.Get(ctx)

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

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *ctxPage.Field[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxPage.Field[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (bf *BaseFormFieldLayoutResolvable[T]) ISetFormRoute(fn routes.SlugResolver) {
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
