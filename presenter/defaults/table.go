package defaults

import (
	"github.com/a-h/templ"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/request"
	"github.com/asosick/iridium/presenter"
	tableView "github.com/asosick/iridium/view/components/table"
	"net/http"
)

const (
	TableResolverList = "table::resolver:list"
	TableViewBase     = "table::view:base"
	TableViewData     = "table::view:data"
	TableViewRow      = "table::view:row"
)

type ConcreteTable[T any] = table.InstanceTable[T]

func RegisterTableResolvers[T any]() {
	presenter.RegisterNamedResolver[table.ResolvableTable[T]](TableResolverList,
		func(w http.ResponseWriter, r *http.Request, v table.ResolvableTable[T]) (presenter.Resolvable, error) {
			return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				tableRequest := request.NewTableRequest(r)
				ctx := iridiumContext.NewColumnContext(r, w, tableRequest)

				concreteTable := *v.Resolve(ctx)
				data, err := v.Driver.ListQuery(*concreteTable.Columns, *v.Filters, ctx)
				if err != nil {
					return nil, err
				}

				component := ConcreteTable[T]{
					Schema:  concreteTable,
					Options: tableRequest,
					Data:    *data,
				}
				return component, nil
			}), nil
		})
}

func RegisterTableViews[T any]() {
	presenter.RegisterNamedView(TableViewBase, func(v ConcreteTable[T]) (templ.Component, error) {
		return tableView.NewBaseTable(&v.Schema, v.Data).Component(), nil
	})
	presenter.RegisterNamedView(TableViewData, func(v ConcreteTable[T]) (templ.Component, error) {
		return tableView.TableContent(&v.Schema, v.Data), nil
	})
	presenter.RegisterNamedView(TableViewRow, func(v ConcreteTable[T]) (templ.Component, error) {
		return tableView.TableRow(&v.Schema, v.Data), nil
	})
}
