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

func RegisterTableResolver[T any]() {
	presenter.RegisterResolver[table.ResolvableTable[T]](presenter.Reg, func(w http.ResponseWriter, r *http.Request, v table.ResolvableTable[T]) (presenter.Resolvable, error) {
		return presenter.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
			tableRequest := request.NewTableRequest(r)
			ctx := iridiumContext.NewColumnContext(r, w, tableRequest)
			concreteTable := *v.Resolve(ctx)
			data, err := v.Driver.ListQuery(*concreteTable.Columns, *v.Filters, ctx)
			component := table.InstanceTable[T]{
				Schema:  concreteTable,
				Options: tableRequest,
				Data:    *data,
			}
			return component, err
		}), nil
	})
}

func RegisterTableView[T any]() {
	presenter.RegisterView[table.InstanceTable[T]](presenter.Reg, presenter.DefaultViewName, func(v table.InstanceTable[T]) (templ.Component, error) {
		return tableView.NewBaseTable(&v.Schema, v.Data).Component(), nil
	})
}
