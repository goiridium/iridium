package tableactions

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/internal/recordlookup"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

func RegisterGroupedRowActions[T core.Model]() {
	registerGroupedActionResolverOnce[*RowGroupedActionsResolvable[T]](func() {
		registerGroupedRowActions[T]()
	})
}

func registerGroupedRowActions[T core.Model]() {
	// Register Base Row Action Context for context
	// actions.RegisterActionResolver[*context.TableRowAction[T]]()

	registry.RegisterContextFactory[*RowGroupedActionsResolvable[T], *ctxtable.TableRowAction[T]](
		resolvers.GroupedActionResolver,
		func(w http.ResponseWriter, r *http.Request, v *RowGroupedActionsResolvable[T]) (*ctxtable.TableRowAction[T], error) {
			model, _, err := driver.GetModelFromRequest[T](r, routes.TableRowParam, v.Driver)
			if err != nil {
				recordlookup.Log("grouped row action", err)
				return nil, err
			}
			return &ctxtable.TableRowAction[T]{
				Context:      ctxbase.NewContext(r, w),
				Model:        model,
				TableRequest: request.NewTableRequestForTable(r, ""),
			}, nil
		},
	)

	// Resolvable -> Concrete
	registry.RegisterContextResolver[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *ctxtable.TableRowAction[T]](
		resolvers.GroupedActionResolver,
		func(ctx *ctxtable.TableRowAction[T], v *RowGroupedActionsResolvable[T]) (*RowGroupedActionsConcrete, error) {

			rac := &RowGroupedActionsConcrete{
				Menu:    *v.Menu.ResolveToConcrete(ctx),
				Trigger: *v.Trigger.ResolveToConcrete(ctx),
			}

			return rac, nil
		},
	)
}
