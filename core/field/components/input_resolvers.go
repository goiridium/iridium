package components

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	iridiumContext "github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxRules"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/field/components/config"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/types"
	"github.com/goiridium/iridium/internal/registry"
)

func registerInput[T core.Model]() {
	registerComponentResolverOnce[*InputResolvable[T]](func() {
		registerInputResolver[T]()
	})
}

func registerInputResolver[T core.Model]() {
	registry.RegisterContextResolver(
		resolvers.InputResolver,
		func(ctx *ctxForm.Field[T], i *InputResolvable[T]) (*InputConcrete, error) {
			return resolveInput(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.InputBlockResolvable,
				i.UserDefinedRules.GetRules(), i.patternRule, i.integerBool, reflect.TypeFor[T]())
		},
	)
}

// fieldContext is a field's context, *ctxForm.Field[T], as the code every
// model shares uses it.
type fieldContext interface {
	ctxRules.ICtxRule
	iridiumContext.CustomContext
}

func resolveInput[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.InputBlockResolvable[C],
	rules []rules.IRule, patternRule *rules.Rule, integer bool, model reflect.Type) (*InputConcrete, error) {
	inputConcrete := &InputConcrete{
		BaseFormFieldConcrete: base,
		TextInputBlock: &bfield.TextInputBlock{
			TypeStr:            block.TypeStr.Get(ctx),
			ModeStr:            block.ModeStr.Get(ctx),
			NumericStepFlt:     block.NumericStepFlt.Get(ctx),
			AutocompleteBool:   block.AutocompleteBool.Get(ctx),
			VisualPasswordBool: block.VisualPasswordBool.Get(ctx),
			ClearableBool:      block.ClearableBool.Get(ctx),
			PlaceholderStr:     block.PlaceholderStr.Get(ctx),
			PrefixIconObj:      block.PrefixIconObj.Get(ctx),
			PostfixIconObj:     block.PostfixIconObj.Get(ctx),
			MaxValueFlt:        block.MaxValueFlt.Get(ctx),
			MinValueFlt:        block.MinValueFlt.Get(ctx),
			MaxValueSetBool:    block.MaxValueSetBool,
			MinValueSetBool:    block.MinValueSetBool,
			MaxLengthInt:       block.MaxLengthInt.Get(ctx),
			MinLengthInt:       block.MinLengthInt.Get(ctx),
			PatternStr:         block.PatternStr.Get(ctx),
		},
		IntegerBool: integer,
	}
	if patternRule != nil {
		inputConcrete.PatternRule = patternRule
	}
	// A number input holding an integer model field takes whole
	// numbers: the browser steps by 1 unless a step was set, and the
	// server refuses a fraction with a message instead of failing to
	// store it.
	if inputConcrete.TypeStr == config.NumberInputType.String() && integerModelField(model, inputConcrete.DataPathStr) {
		inputConcrete.IntegerBool = true
		if inputConcrete.NumericStepFlt == constants.TextNumericStep {
			inputConcrete.NumericStepFlt = 1
		}
	}
	inputConcrete.Validate(ctx, inputConcrete.ValueArr, rules, inputConcrete.GenerateImplicitRules())

	if !inputConcrete.DisabledBool && !inputConcrete.ReadOnlyBool {
		var err error
		inputConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(inputConcrete.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return inputConcrete, nil
}

// integerModelFields caches integerModelField by model type and data path.
var integerModelFields sync.Map

// integerModelField reports whether the model field at a form data path holds
// an integer.
func integerModelField(modelType reflect.Type, path string) bool {
	key := modelType.String() + "\x00" + path
	if cached, ok := integerModelFields.Load(key); ok {
		return cached.(bool)
	}
	integer := false
	if t, ok := fieldUtil.ModelFieldType(modelType, path); ok {
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		switch t.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			integer = true
		}
	}
	integerModelFields.Store(key, integer)
	return integer
}

// checkNumberState returns an error when state can't be read as the number
// the field was made to hold. parse is the field context's ParseStateFn,
// asked first as ctxForm.ParseState asks it.
func checkNumberState(parse func(state []string, target reflect.Type) (any, bool, error), number numberState, state []string) error {
	var target reflect.Type
	var fallback func() error
	switch number {
	case numberStateNumber:
		target, fallback = reflect.TypeFor[float64](), func() error { _, err := types.Parse[float64](state); return err }
	case numberStateInt:
		target, fallback = reflect.TypeFor[int](), func() error { _, err := types.Parse[int](state); return err }
	case numberStateNullableInt:
		target, fallback = reflect.TypeFor[*int](), func() error { _, err := types.Parse[*int](state); return err }
	case numberStateFloat:
		target, fallback = reflect.TypeFor[float32](), func() error { _, err := types.Parse[float32](state); return err }
	case numberStateNullableFloat:
		target, fallback = reflect.TypeFor[*float32](), func() error { _, err := types.Parse[*float32](state); return err }
	default:
		return nil
	}
	if parse != nil {
		if _, handled, err := parse(state, target); err != nil || handled {
			return err
		}
	}
	return fallback()
}
