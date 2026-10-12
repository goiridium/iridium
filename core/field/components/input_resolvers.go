package components

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/blocks/bfield/constants"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/types"
)

func registerInput[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*InputResolvable[T, Val]](func() {
		registerInputResolver[T, Val]()
	})
}

func registerInputResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver(
		resolvers.InputResolver,
		func(ctx *ctxForm.Field[T], i *InputResolvable[T, Val]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextInputBlock: &bfield.TextInputBlock{
					TypeStr:            i.TypeStr.Get(ctx),
					ModeStr:            i.ModeStr.Get(ctx),
					NumericStepFlt:     i.NumericStepFlt.Get(ctx),
					AutocompleteBool:   i.AutocompleteBool.Get(ctx),
					VisualPasswordBool: i.VisualPasswordBool.Get(ctx),
					ClearableBool:      i.ClearableBool.Get(ctx),
					PlaceholderStr:     i.PlaceholderStr.Get(ctx),
					PrefixIconObj:      i.PrefixIconObj.Get(ctx),
					PostfixIconObj:     i.PostfixIconObj.Get(ctx),
					MaxValueFlt:        i.MaxValueFlt.Get(ctx),
					MinValueFlt:        i.MinValueFlt.Get(ctx),
					MaxValueSetBool:    i.MaxValueSetBool,
					MinValueSetBool:    i.MinValueSetBool,
					MaxLengthInt:       i.MaxLengthInt.Get(ctx),
					MinLengthInt:       i.MinLengthInt.Get(ctx),
					PatternStr:         i.PatternStr.Get(ctx),
				},
				IntegerBool: i.integerBool,
			}
			if i.patternRule != nil {
				inputConcrete.PatternRule = i.patternRule
			}
			// A number input holding an integer model field takes whole
			// numbers: the browser steps by 1 unless a step was set, and the
			// server refuses a fraction with a message instead of failing to
			// store it.
			if inputConcrete.TypeStr == config.NumberInputType.String() && integerModelField[T](inputConcrete.DataPathStr) {
				inputConcrete.IntegerBool = true
				if inputConcrete.NumericStepFlt == constants.TextNumericStep {
					inputConcrete.NumericStepFlt = 1
				}
			}
			inputConcrete.Validate(ctx, inputConcrete.ValueArr, i.UserDefinedRules.GetRules(), inputConcrete.GenerateImplicitRules())

			if !inputConcrete.DisabledBool && !inputConcrete.ReadOnlyBool {
				var err error
				inputConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(inputConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return inputConcrete, nil
		},
	)
}

// integerModelFields caches integerModelField by model type and data path.
var integerModelFields sync.Map

// integerModelField reports whether the model field at a form data path holds
// an integer.
func integerModelField[T core.Model](path string) bool {
	modelType := reflect.TypeFor[T]()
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
