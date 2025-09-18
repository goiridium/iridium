package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
)

// ValidationResult models the outcome of per-field validation.
type ValidationResult struct {
	Passed    bool
	Value     any
	Message   string
	FieldName string
}

// RegisterBaseFieldResolver wires default resolvers for base fields and validation.
func RegisterBaseFieldResolver[T any]() {
	// Base field -> concrete (context-aware, typed)
	bootstrap.RegisterContextResolver[BaseFieldResolvable[T], BaseFieldConcrete, *iridiumContext.FieldContext[T]](
		resolvers.BaseFieldResolver,
		func(ctx *iridiumContext.FieldContext[T], bf BaseFieldResolvable[T]) (BaseFieldConcrete, error) {
			// Pull current state or default
			var currentValue []string
			var ok bool
			if bf.multivalue {
				currentValue, ok = ctx.Data[bf.GetKey()+"[]"]
			} else {
				currentValue, ok = ctx.Data[bf.GetKey()]
			}
			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
				ok = true
			}

			// Derive disabled based on operation
			disabled := ctx.Operation == enum.FormOperationView
			if !disabled {
				disabled = bf.DisabledBool.Get(ctx)
			}

			bcf := BaseFieldConcrete{
				NameStr:         bf.Name,
				RequiredBool:    bf.RequiredBool.Get(ctx),
				ValueArr:        currentValue,
				LabelStr:        bf.LabelStr.Get(ctx),
				ColumnSpanMap:   bf.ColumnSpanMap.Get(ctx),
				DefaultValueArr: bf.DefaultValueArr.Get(ctx),
				DisabledBool:    disabled,
				AttributesMap:   bf.AttributesMap.Get(ctx),
			}

			// Optionally fill validation flags if this pass is a validation pass
			if ctx.WillValidate {
				passed := true
				validationMessage := ""

				// Run registered rules (if any)
				for _, rule := range bf.ValidationRulesFn {
					ok, msg := rule(ctx, currentValue)
					if !ok {
						passed = false
						validationMessage = msg
						break
					}
				}
				bcf.ValidationMessageStr = validationMessage
				bcf.FailedValidationBool = !passed
			}

			return bcf, nil
		},
	)
}
