package components

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
)

func RegisterButtonResolvers[T any]() {
	bootstrap.RegisterNamedResolver[ButtonResolvable[*context.RecordActionContext[T]]](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, v ButtonResolvable[*context.RecordActionContext[T]]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := context.NewRecordActionContext[T](r, w)
					return v.ResolveToConcrete(ctx), nil
				},
			), nil
		},
	)
}
