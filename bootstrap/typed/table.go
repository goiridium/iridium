package typed

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	coreTable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/request"
)

// ... existing code ...

type TableInstance = coreTable.TableInstance

func RegisterTableResolvers[T any]() {
	// Build ColumnContext from (w, r, v) to include TableRequest
	bootstrap.RegisterContextFactory[coreTable.TableResolvable[T], *iridiumContext.ColumnContext](
		resolvers.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, _ coreTable.TableResolvable[T]) (*iridiumContext.ColumnContext, error) {
			tableRequest := request.NewTableRequest(r)
			return iridiumContext.NewColumnContext(r, w, tableRequest), nil
		},
	)

	// Resolve TableResolvable[T] -> TableInstance using the column context
	bootstrap.RegisterContextResolver[coreTable.TableResolvable[T], coreTable.TableInstance, *iridiumContext.ColumnContext](
		resolvers.TableResolverList,
		func(ctx *iridiumContext.ColumnContext, v coreTable.TableResolvable[T]) (coreTable.TableInstance, error) {
			concreteTable := *v.Resolve(ctx)
			if v.ModelDriver == nil {
				logger.Assert("ModelDriver not set for table. Aborting render...")
				return coreTable.TableInstance{}, nil
			}
			data, err := v.ModelDriver.ListQuery(*concreteTable.ColumnsMap, *v.FiltersMap, ctx)
			if err != nil {
				return coreTable.TableInstance{}, err
			}

			return coreTable.TableInstance{
				Schema:  concreteTable,
				Options: ctx.TableRequest,
				Data:    *data,
			}, nil
		},
	)
}
