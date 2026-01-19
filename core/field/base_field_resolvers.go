package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
)

// ValidationResult models the outcome of per-field validation.
type ValidationResult struct {
	Passed    bool
	Value     any
	Message   string
	FieldName string
}

// RegisterBaseFieldResolver wires default resolvers for base fields and validation.
func RegisterBaseFieldResolver[T core.Model]() {
	// Base field -> concrete (context-aware, typed)
	bootstrap.RegisterContextResolver[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxPage.Field[T]](
		resolvers.BaseFieldResolver,
		func(ctx *ctxPage.Field[T], bf *BaseFieldResolvable[T]) (*BaseFieldConcrete, error) {
			// Either check the value provided by the model
			currentValue, ok := ctx.Data[bf.GetName()]

			// Or check the form path to get it from the request.
			if currentValue == nil {
				currentValue, ok = ctx.Data[bf.GetFormPathNameStr()]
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

			bcf := &BaseFieldConcrete{
				IDStr:                bf.IDStr,
				NameStr:              bf.Name,
				FormPathNameStr:      bf.FormPathNameStr,
				RequiredBool:         bf.RequiredBool.Get(ctx),
				ValidationMessageStr: "",
				FailedValidationBool: false,
				ValueArr:             currentValue,
				LabelStr:             bf.LabelStr.Get(ctx),
				ColumnSpanMap:        bf.ColumnSpanMap.Get(ctx),
				DefaultValueArr:      bf.DefaultValueArr.Get(ctx),
				DisabledBool:         disabled,
				ReadOnlyBool:         bf.ReadOnlyBool.Get(ctx),
				AttributesMap:        bf.AttributesMap.Get(ctx),
				InlineBool:           bf.InlineBool.Get(ctx),
			}

			// Optionally fill validation flags if this pass is a validation pass
			if ctx.WillValidate {
				passed := true
				validationMessage := ""

				// Run registered rules (if any)
				for _, rule := range bf.ValidationRulesFn {
					ok, msg := rule.ValidationCallback(ctx, currentValue)
					if !ok {
						passed = false
						validationMessage = msg
						break
					}

					// check if field was mutated by the rule itself
					if rule.CurrentlyRequired {
						bcf.RequiredBool = true
					}
				}
				// Run any custom rules (if any)
				for _, custom := range bf.CustomValidationRulesFn {
					ok, msg := custom.ValidationCallback(ctx, currentValue)
					if !ok {
						passed = false
						validationMessage = msg
						break
					}
					// check if field was mutated by the rule itself
					if custom.CurrentlyRequired {
						bcf.RequiredBool = true
					}
				}

				bcf.ValidationMessageStr = validationMessage
				bcf.FailedValidationBool = !passed
				logger.Debug("Failed Validation result inside: ", bcf.FailedValidationBool)
			}

			return bcf, nil
		},
	)
}

func (bf *BaseFieldResolvable[T]) RunValidationRules(ctx *ctxPage.Field[T], implicitRules ...rules.Rule) (bool, string) {
	if !ctx.WillValidate {
		return true, ""
	}
	passed := true
	validationMessage := ""

	// Run registered rules (if any)
	for _, rule := range bf.ValidationRulesFn {
		ok, msg := rule.ValidationCallback(ctx, currentValue)
		if !ok {
			passed = false
			validationMessage = msg
			break
		}

		// check if field was mutated by the rule itself
		if rule.CurrentlyRequired {
			bcf.RequiredBool = true
		}
	}
	// Run any custom rules (if any)
	for _, custom := range bf.CustomValidationRulesFn {
		ok, msg := custom.ValidationCallback(ctx, currentValue)
		if !ok {
			passed = false
			validationMessage = msg
			break
		}
		// check if field was mutated by the rule itself
		if custom.CurrentlyRequired {
			bcf.RequiredBool = true
		}
	}

	bcf.ValidationMessageStr = validationMessage
	bcf.FailedValidationBool = !passed
	logger.Debug("Failed Validation result inside: ", bcf.FailedValidationBool)

}
