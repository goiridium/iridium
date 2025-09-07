package field

import (
	"errors"
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
)

type ValidationResult struct {
	Passed    bool
	Value     any
	Message   string
	FieldName string
}

func RegisterBaseFieldResolver[T any]() {
	type ty = BaseFieldResolvable[*iridiumContext.FieldContext[T]]

	bootstrap.RegisterNamedResolver[ty](
		resolvers.BaseFieldResolver,
		func(w http.ResponseWriter, r *http.Request, bf ty) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := &iridiumContext.FieldContext[T]{Context: iridiumContext.NewContext(r, w)}

					currentValue, ok := ctx.Data[bf.GetKey()]
					if !ok || currentValue == nil {
						currentValue = bf.DefaultValueArr.Get(ctx)
					}

					disabled := false
					if ctx.Operation == enum.FormOperationView {
						disabled = true
					} else {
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
					if ctx.WillValidate {
						// passed, _, validationMessage := bf.Validate(context)
						// bcf.FailedValidationBool = !passed
						// bcf.ValidationMessageStr = validationMessage
					}
					return bcf, nil
				},
			), nil
		},
	)

	// Probably need two new functions. Named resolver with context, and named validator
	bootstrap.RegisterNamedResolver[ty](
		resolvers.FormValidator,
		func(w http.ResponseWriter, r *http.Request, bf ty) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					context := &iridiumContext.FieldContext[T]{}
					value, ok := context.Data[bf.GetKey()]
					if !ok || value == nil {
						return ValidationResult{
							Passed: false,
						}, errors.New("Could not get value from context")
					}
					var passed = true
					var validationMessage string
					for _, validationFunc := range bf.ValidationRulesFn {
						ok, errorMessage := validationFunc(context, value)
						if ok != true {
							passed = false
							validationMessage = errorMessage
							break
						}
					}
					return ValidationResult{
						Passed:  passed,
						Value:   value,
						Message: validationMessage,
					}, nil
				},
			), nil
		},
	)

}
