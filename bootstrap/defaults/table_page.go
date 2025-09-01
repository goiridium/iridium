package defaults

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/page/table"
	coreTable "github.com/asosick/iridium/core/table"
)

func RegisterTablePageResolver[T any]() {
	bootstrap.RegisterNamedResolver[table.TablePage[T]](
		bootstrap.TablePageResolver,
		func(w http.ResponseWriter, r *http.Request, v table.TablePage[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					panelPageCtx := context.NewPanelPageContext(r, w)

					tableInstance, err := bootstrap.ResolveToConcrete[coreTable.ResolvableTable[T], coreTable.InstanceTable](
						w, r, bootstrap.FormResolver, v.Table,
					)
					if err != nil {
						panic(err)
					}
					return &table.TablePageInstance{
						ConcretePanelPage: v.ResolvablePanelPage.Resolve(panelPageCtx),
						Table:             tableInstance,
					}, nil
				},
			), nil
		},
	)
}
