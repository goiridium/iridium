package tree

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/field"
)

func RegisterRootResolver[T any]() {
	bootstrap.RegisterContextResolver[*FormRoot[T], []field.IField, *TreeRootContext[T]](
		resolvers.FormTreeRootResolver,
		func(ctx *TreeRootContext[T], v *FormRoot[T]) ([]field.IField, error) {
			var resolvedFields []field.IField
			for _, childNode := range v.Root.SubFields.Values() {
				fctx := ctx.ContextFactory(childNode)
				resolved := childNode.Resolve(fctx)
				resolvedFields = append(resolvedFields, resolved)
			}
			return resolvedFields, nil
		},
	)
}
