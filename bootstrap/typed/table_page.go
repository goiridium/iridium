package typed

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/page/table"
	coreTable "github.com/asosick/iridium/core/table"
)

func RegisterTablePageResolver[T any]() {
	bootstrap.RegisterNamedResolver[table.TablePage[T]](
		resolvers.TablePageResolver,
		func(w http.ResponseWriter, r *http.Request, v table.TablePage[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					panelPageCtx := context.NewPanelPageContext(r, w)

					tableInstance, err := bootstrap.ResolveToConcrete[coreTable.TableResolvable[T], coreTable.TableInstance](
						w, r, resolvers.TableResolverList, v.Table,
					)
					if err != nil {
						panic(err)
					}
					return &table.TablePageInstance{
						PanelPageConcrete: v.PanelPageResolvable.Resolve(panelPageCtx),
						Table:             tableInstance,
					}, nil
				},
			), nil
		},
	)
}

/*
	Every resolvable type should have a default resolver. This resolver can produce different concrete types based on the name.
	Every concrete type should have a default view. This can be changed by the user. Either globally, or for each type.

	Some resolvable types are route entry points. Like a form. Where it needs to resolve to a concrete form. The concrete form
	can then be used to render a view. Concrete forms of route registerable components have sub resolvable types, that need to be
	resolved to product the concrete form of the parent resolvable type. This way, everything can be resolved under the current request
	and produce an output view.


*/
