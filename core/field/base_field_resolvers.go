package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/logger"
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
	bootstrap.RegisterContextResolver[*BaseFieldResolvable[T], BaseFieldConcrete, *iridiumContext.FieldContext[T]](
		resolvers.BaseFieldResolver,
		func(ctx *iridiumContext.FieldContext[T], bf *BaseFieldResolvable[T]) (BaseFieldConcrete, error) {
			// Pull current state or default
			currentValue, ok := ctx.Data[bf.GetKey()]
			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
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
				// If you have a central validation routine, you can run it here and
				// set FailedValidationBool/ValidationMessageStr on bcf.
				// Left as a no-op by default to avoid double work.
			}

			return bcf, nil
		},
	)

	// Base field validator (context-aware, typed) -> ValidationResult
	bootstrap.RegisterContextResolver[*BaseFieldResolvable[T], ValidationResult, *iridiumContext.FieldContext[T]](
		resolvers.FormValidator,
		func(ctx *iridiumContext.FieldContext[T], bf *BaseFieldResolvable[T]) (ValidationResult, error) {
			// Pull state or default
			value, ok := ctx.Data[bf.GetKey()]
			if !ok || value == nil {
				value = bf.DefaultValueArr.Get(ctx)
			}

			passed := true
			validationMessage := ""

			// Run registered rules (if any)
			for _, rule := range bf.ValidationRulesFn {
				ok, msg := rule(ctx, value)
				if !ok {
					passed = false
					validationMessage = msg
					break
				}
			}

			if !passed {
				logger.Debug("validation failed for field %q: %s", bf.GetKey(), validationMessage)
			}

			return ValidationResult{
				Passed:    passed,
				Value:     value,
				Message:   validationMessage,
				FieldName: bf.GetKey(),
			}, nil
		},
	)
}
