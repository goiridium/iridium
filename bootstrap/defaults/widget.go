package defaults

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/core/widget/resolvable"
	widgetView "github.com/asosick/iridium/view/widgets"
	"net/http"
)

func RegisterWidgetResolvers[T any]() {
	bootstrap.RegisterNamedResolver[resolvable.ResolvableTableWidget[T]](bootstrap.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v resolvable.ResolvableTableWidget[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				RegisterTableResolvers[T]()
				ctx := iridiumContext.NewWidgetContext(r, w)

				comp, err := bootstrap.ResolveToConcrete[table.ResolvableTable[T], table.InstanceTable](w, r, bootstrap.TableResolverList, v.Table)
				if err != nil {
					logger.Error(err.Error())
					panic(err)
				}

				component := concrete.TableWidgetInstance{
					ConcreteWidget: *v.Resolve(ctx),
					Table:          comp,
				}
				return component, nil
			}), nil
		})

}

func RegisterWidgetViews() {
	bootstrap.RegisterNamedView(bootstrap.TableWidget, func(v concrete.TableWidgetInstance) (templ.Component, error) {
		return widgetView.NewTableWidget(v).Component(), nil
	})
}
