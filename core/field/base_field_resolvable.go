package field

import (
	"github.com/a-h/templ"
	util2 "github.com/iridiumgo/iridium/core/field/util"
	"github.com/iridiumgo/iridium/core/traits"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFieldResolvable[T any] struct {
	IDStr                string
	Name                 string
	FormPathNameStr      string
	RequiredBool         util.Resolvable[*context.FieldContext[T], bool]
	LabelStr             util.Resolvable[*context.FieldContext[T], string]
	InlineBool           util.Resolvable[*context.FieldContext[T], bool]
	ColumnSpanMap        util.Resolvable[*context.FieldContext[T], map[string]int]
	DefaultValueArr      util.Resolvable[*context.FieldContext[T], []string]
	DisabledBool         util.Resolvable[*context.FieldContext[T], bool]
	ReadOnlyBool         util.Resolvable[*context.FieldContext[T], bool]
	ValidationRulesFn    []rules.ValidationCallback[T]
	AttributesMap        util.Resolvable[*context.FieldContext[T], templ.Attributes]
	AfterStateHydratedFn func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	AfterStateUpdatedFn  func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}

func NewBaseFieldResolvable[T any](name string) *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                util2.SanitizeNameToId(name),
		Name:                 name,
		FormPathNameStr:      name,
		LabelStr:             util.Resolvable[*context.FieldContext[T], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:        util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:      util.Resolvable[*context.FieldContext[T], []string]{StaticValue: []string{}, IsStatic: true},
		ValidationRulesFn:    []rules.ValidationCallback[T]{},
		AttributesMap:        util.Resolvable[*context.FieldContext[T], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		AfterStateHydratedFn: func(state []string, ctx *context.FieldContext[T]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:  func(state []string, ctx *context.FieldContext[T]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[T]) GetKey() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) GetName() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) IGetDefaultValue() []string {
	return []string{}
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                bf.IDStr,
		Name:                 bf.Name,
		FormPathNameStr:      bf.FormPathNameStr,
		RequiredBool:         bf.RequiredBool,
		LabelStr:             bf.LabelStr,
		ColumnSpanMap:        bf.ColumnSpanMap,
		DefaultValueArr:      bf.DefaultValueArr,
		DisabledBool:         bf.DisabledBool,
		ReadOnlyBool:         bf.ReadOnlyBool,
		ValidationRulesFn:    bf.ValidationRulesFn,
		AttributesMap:        bf.AttributesMap,
		AfterStateHydratedFn: bf.AfterStateHydratedFn,
		AfterStateUpdatedFn:  bf.AfterStateUpdatedFn,
		InlineBool:           bf.InlineBool,
	}
}

func (r *BaseFieldResolvable[T]) ISetPrefixKey(prefix string) {
	r.FormPathNameStr = prefix + "+" + r.Name
}

func (ir *BaseFieldResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

func (rg *BaseFieldResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rg.AfterStateHydratedFn
}

func (rg *BaseFieldResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

func (rg *BaseFieldResolvable[T]) GetFormPathNameStr() string {
	return rg.FormPathNameStr
}
