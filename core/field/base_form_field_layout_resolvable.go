package field

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[T core.Model] struct {
	*BaseFormFieldResolvable[T]
	SchemaArr        []IFormFieldResolvable[T]
	SchemaMap        map[string]IFormFieldResolvable[T]
	SchemaColumnsArr util.Resolvable[*ctxPage.FieldContext[T], map[string]int]
}

func NewBaseFormFieldLayoutResolvable[T core.Model](name string) *BaseFormFieldLayoutResolvable[T] {
	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: NewBaseFormFieldResolvable[T](name),
		SchemaArr:               make([]IFormFieldResolvable[T], 0),
		SchemaMap:               make(map[string]IFormFieldResolvable[T]),
		SchemaColumnsArr:        util.Resolvable[*ctxPage.FieldContext[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields() []IFormFieldResolvable[T] {
	return brfl.SchemaArr
}
func (brfl *BaseFormFieldLayoutResolvable[T]) GetFieldMap() map[string]IFormFieldResolvable[T] {
	return brfl.SchemaMap
}

func (brfl *BaseFormFieldLayoutResolvable[T]) ISetNestedPrefixKey(prefix string) {
	brfl.BaseFormFieldResolvable.ISetNestedPrefixKey(prefix)
	for _, field := range brfl.SchemaArr {
		field.ISetNestedPrefixKey(prefix)
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) ISetRelationshipPrefixKey(prefix string) {
	brfl.BaseFormFieldResolvable.ISetRelationshipPrefixKey(prefix)
	for _, field := range brfl.SchemaArr {
		field.ISetRelationshipPrefixKey(prefix)
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (bf *BaseFormFieldLayoutResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range bf.SchemaArr {
		field.ISetFormRoute(fn)
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {
	var fields = make([]IFormFieldResolvable[T], 0)

	for _, field := range brfl.SchemaArr {
		fields = append(fields, field.Copy())
	}

	var newColumns util.Resolvable[*ctxPage.FieldContext[T], map[string]int]
	if brfl.SchemaColumnsArr.IsStatic {
		// Deep copy the map if it exists
		if brfl.SchemaColumnsArr.StaticValue != nil {
			newMap := make(map[string]int, len(brfl.SchemaColumnsArr.StaticValue))
			for k, v := range brfl.SchemaColumnsArr.StaticValue {
				newMap[k] = v
			}
			newColumns = util.Resolvable[*ctxPage.FieldContext[T], map[string]int]{
				StaticValue: newMap,
				IsStatic:    true,
			}
		} else {
			newColumns = util.Resolvable[*ctxPage.FieldContext[T], map[string]int]{IsStatic: true}
		}
	} else {
		// Reuse resolver function
		newColumns = util.Resolvable[*ctxPage.FieldContext[T], map[string]int]{
			Resolver: brfl.SchemaColumnsArr.Resolver,
			IsStatic: false,
		}
	}

	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: brfl.BaseFormFieldResolvable.Copy(),
		SchemaArr:               fields,
		SchemaColumnsArr:        newColumns,
		SchemaMap:               brfl.SchemaMap,
	}
}
