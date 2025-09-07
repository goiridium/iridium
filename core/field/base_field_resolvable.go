package field

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type BaseFieldResolvable[T any] struct {
	Name                 string
	ValueStr             util.Resolvable[*context.FieldContext[T], []string]
	RequiredBool         util.Resolvable[*context.FieldContext[T], bool]
	LabelStr             util.Resolvable[*context.FieldContext[T], string]
	ColumnSpanMap        util.Resolvable[*context.FieldContext[T], map[string]int]
	DefaultValueArr      util.Resolvable[*context.FieldContext[T], []string]
	DisabledBool         util.Resolvable[*context.FieldContext[T], bool]
	ValidationRulesFn    []rules.ValidationCallback[*context.FieldContext[T]]
	AttributesMap        util.Resolvable[*context.FieldContext[T], templ.Attributes]
	AfterStateHydratedFn func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	AfterStateUpdatedFn  func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}

func NewBaseFieldResolvable[T any](name string) *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		Name:                 name,
		ValueStr:             util.Resolvable[*context.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
		LabelStr:             util.Resolvable[*context.FieldContext[T], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:        util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:      util.Resolvable[*context.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
		ValidationRulesFn:    []rules.ValidationCallback[*context.FieldContext[T]]{},
		AttributesMap:        util.Resolvable[*context.FieldContext[T], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		AfterStateHydratedFn: func(state []string, ctx *context.FieldContext[T]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:  func(state []string, ctx *context.FieldContext[T]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[T]) GetKey() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) IGetDefaultValue() []string {
	return []string{}
}

func (bf *BaseFieldResolvable[T]) Copy() BaseFieldResolvable[T] {
	return BaseFieldResolvable[T]{
		Name:                 bf.Name,
		RequiredBool:         bf.RequiredBool,
		ValueStr:             bf.ValueStr,
		LabelStr:             bf.LabelStr,
		ColumnSpanMap:        bf.ColumnSpanMap,
		DefaultValueArr:      bf.DefaultValueArr,
		DisabledBool:         bf.DisabledBool,
		ValidationRulesFn:    bf.ValidationRulesFn,
		AttributesMap:        bf.AttributesMap,
		AfterStateHydratedFn: bf.AfterStateHydratedFn,
		AfterStateUpdatedFn:  bf.AfterStateUpdatedFn,
	}
}

func (r *BaseFieldResolvable[T]) ISetPrefixKey(prefix string) {
	r.Name = prefix + "+" + r.Name
}
