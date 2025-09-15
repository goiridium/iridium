package tree

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/field"
)

func RegisterRootResolver[T any]() {
	bootstrap.RegisterContextResolver[*FormRoot[T], field.FormResolutionResult, *TreeRootContext[T]](
		resolvers.FormTreeRootResolver,
		func(ctx *TreeRootContext[T], v *FormRoot[T]) (field.FormResolutionResult, error) {
			var resolvedFields []field.IField
			allPassedValidation := true
			for _, childNode := range v.Root.SubFields.Values() {
				fctx := ctx.ContextFactory(childNode)
				resolved, passedValidation := childNode.Resolve(fctx)
				resolvedFields = append(resolvedFields, resolved)
				allPassedValidation = allPassedValidation && passedValidation
			}
			result := field.FormResolutionResult{
				Fields:              resolvedFields,
				AllValidationPassed: allPassedValidation,
			}
			return result, nil
		},
	)
}
