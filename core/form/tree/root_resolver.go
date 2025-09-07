package tree

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/field"
)

func RegisterRootResolver[T any]() {
	bootstrap.RegisterNamedResolverWithContext[*FormRoot[T], *TreeRootContext[T]](
		resolvers.FormTreeRootResolver,
		func(ctx *TreeRootContext[T], v *FormRoot[T]) (bootstrap.Resolvable, error) {
			var resolvedFields []field.IField

			for _, childNode := range v.Root.SubFields.Values() {
				context := ctx.ContextFactory(childNode)
				resolved := childNode.Resolve(context)
				resolvedFields = append(resolvedFields, resolved)
			}

			return resolvedFields, nil
		},
	)
}
