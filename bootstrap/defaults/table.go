package defaults

import (
	"github.com/asosick/iridium/bootstrap"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/request"
	"net/http"
)

type TableInstance = table.InstanceTable

func RegisterTableResolvers[T any]() {
	bootstrap.RegisterNamedResolver[table.ResolvableTable[T]](bootstrap.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, v table.ResolvableTable[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				tableRequest := request.NewTableRequest(r)
				ctx := iridiumContext.NewColumnContext(r, w, tableRequest)

				concreteTable := *v.Resolve(ctx)
				if v.Driver == nil {
					logger.Error("Driver not set for table. Aborting render...")
					return nil, nil
				}
				data, err := v.Driver.ListQuery(*concreteTable.Columns, *v.Filters, ctx)
				if err != nil {
					return nil, err
				}

				component := TableInstance{
					Schema:  concreteTable,
					Options: tableRequest,
					Data:    *data,
				}
				return component, nil
			}), nil
		})
}

//
//func RegisterTableViews() {
//
//}
