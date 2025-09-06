package field

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type BaseFieldResolvable[Context context.CustomContext] struct {
	Name                 string
	ValueStr             util.Resolvable[Context, []string]
	RequiredBool         util.Resolvable[Context, bool]
	LabelStr             util.Resolvable[Context, string]
	ColumnSpanMap        util.Resolvable[Context, map[string]int]
	DefaultValueArr      util.Resolvable[Context, []string]
	DisabledBool         util.Resolvable[Context, bool]
	ValidationRulesFn    []rules.ValidationCallback[Context]
	AttributesMap        util.Resolvable[Context, templ.Attributes]
	AfterStateHydratedFn func(state []string, ctx *Context) ([]string, error)
	AfterStateUpdatedFn  func(state []string, ctx *Context) ([]string, error)
}

func NewBaseFieldResolvable[Context context.CustomContext](name string) *BaseFieldResolvable[Context] {
	return &BaseFieldResolvable[Context]{
		Name:                 name,
		ValueStr:             util.Resolvable[Context, []string]{StaticValue: []string{}, IsStatic: true},
		LabelStr:             util.Resolvable[Context, string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:        util.Resolvable[Context, map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:      util.Resolvable[Context, []string]{StaticValue: []string{}, IsStatic: true},
		ValidationRulesFn:    []rules.ValidationCallback[Context]{},
		AttributesMap:        util.Resolvable[Context, templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		AfterStateHydratedFn: func(state []string, ctx *Context) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:  func(state []string, ctx *Context) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[Context]) GetKey() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[Context]) IGetDefaultValue() []string {
	return bf.DefaultValueArr.Get(nil)
}

func (bf *BaseFieldResolvable[Context]) Copy() BaseFieldResolvable[Context] {
	return BaseFieldResolvable[Context]{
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

func (r *BaseFieldResolvable[Context]) ISetPrefixKey(prefix string) {
	r.Name = prefix + "+" + r.Name
}
