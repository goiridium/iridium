package defaults

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/table"
	table2 "github.com/asosick/iridium/core/widget/table"
	widgetView "github.com/asosick/iridium/view/widgets"
)

func RegisterWidgetResolvers[T any]() {
	bootstrap.RegisterNamedResolver[table2.ResolvableTableWidget[T]](
		resolvers.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v table2.ResolvableTableWidget[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					RegisterTableResolvers[T]()
					ctx := iridiumContext.NewWidgetContext(r, w)

					comp, err := bootstrap.ResolveToConcrete[table.ResolvableTable[T], table.InstanceTable](
						w, r,
						resolvers.TableResolverList, v.Table,
					)
					if err != nil {
						logger.Error(err.Error())
						panic(err)
					}

					component := table2.TableWidgetInstance{
						ConcreteWidget: *v.Resolve(ctx),
						Table:          comp,
					}
					return component, nil
				},
			), nil
		},
	)

}

func RegisterWidgetViews() {
	bootstrap.RegisterNamedView(
		views.TableWidget, func(v table2.TableWidgetInstance) (templ.Component, error) {
			return widgetView.NewTableWidget(v).Component(), nil
		},
	)
}
