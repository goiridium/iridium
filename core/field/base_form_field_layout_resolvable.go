package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[T any] struct {
	BaseFormFieldResolvable[T]
	SchemaArr        []IFormFieldResolvable[T]
	SchemaColumnsArr util.Resolvable[*context.FieldContext[T], map[string]int]
}

func NewBaseFormFieldLayoutResolvable[T any](name string) *BaseFormFieldLayoutResolvable[T] {
	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: *NewBaseFormFieldResolvable[T](name),
		SchemaArr:               make([]IFormFieldResolvable[T], 0),
		SchemaColumnsArr:        util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseFormFieldLayoutResolvable[T]) GetFields() []IFormFieldResolvable[T] {
	return brfl.SchemaArr
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Resolve(ctx *context.FieldContext[T]) *BaseFormFieldLayoutConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *context.FieldContext[T]](
		ctx, resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (brfl *BaseFormFieldLayoutResolvable[T]) Copy() *BaseFormFieldLayoutResolvable[T] {
	var fields = make([]IFormFieldResolvable[T], 0)
	for _, field := range brfl.SchemaArr {
		fields = append(fields, field.Copy())
	}

	logger.Warn("%v", brfl.ColumnSpanMap)
	logger.Warn("%v", brfl.SchemaColumnsArr)

	var newColumns util.Resolvable[*context.FieldContext[T], map[string]int]
	if brfl.SchemaColumnsArr.IsStatic {
		// Deep copy the map if it exists
		if brfl.SchemaColumnsArr.StaticValue != nil {
			newMap := make(map[string]int, len(brfl.SchemaColumnsArr.StaticValue))
			for k, v := range brfl.SchemaColumnsArr.StaticValue {
				newMap[k] = v
			}
			newColumns = util.Resolvable[*context.FieldContext[T], map[string]int]{
				StaticValue: newMap,
				IsStatic:    true,
			}
		} else {
			newColumns = util.Resolvable[*context.FieldContext[T], map[string]int]{IsStatic: true}
		}
	} else {
		// Reuse resolver function
		newColumns = util.Resolvable[*context.FieldContext[T], map[string]int]{
			Resolver: brfl.SchemaColumnsArr.Resolver,
			IsStatic: false,
		}
	}
	logger.Debug("copied values %v", newColumns)

	return &BaseFormFieldLayoutResolvable[T]{
		BaseFormFieldResolvable: brfl.BaseFormFieldResolvable.Copy(),
		SchemaArr:               fields,
		SchemaColumnsArr:        newColumns,
	}
}
