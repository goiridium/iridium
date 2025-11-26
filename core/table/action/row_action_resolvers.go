package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterRowActions[T core.Model]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableRowActionContext[T]]()

	bootstrap.RegisterContextFactory[*RowActionResolvable[T], *context.TableRowActionContext[T]](
		resolvers.TableRowAction,
		func(w http.ResponseWriter, r *http.Request, v *RowActionResolvable[T]) (*context.TableRowActionContext[T], error) {
			model, _, err := driver.GetModelFromRequest[T](r, v.Driver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &context.TableRowActionContext[T]{
				Context: context.NewContext(r, w),
				Model:   model,
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*RowActionResolvable[T], *RowActionConcrete[T], *context.TableRowActionContext[T]](
		resolvers.TableRowAction,
		func(ctx *context.TableRowActionContext[T], v *RowActionResolvable[T]) (*RowActionConcrete[T], error) {
			panelPath := ctx.GetPanelPath()
			modelId, err := v.Driver.GetModelId(ctx.Model)
			if err != nil {
				logger.Assert("Could not get model id for Row Action")
				return nil, err
			}

			rac := &RowActionConcrete[T]{
				ActionConcrete: *v.ActionResolvable.Resolve(ctx),
				HiddenBool:     v.HiddenBool.Get(ctx),
			}
			att := attributes.ActionAttributes(
				v.GetPostPath(modelId), rac.ActionConcrete.ButtonObj.RequiresConfirmationBool,
				rac.ActionConcrete.ButtonObj.ConfirmationMessageStr, rac.ActionConcrete.ButtonObj.ConfirmationTitleStr,
				panelPath,
			)
			rac.ButtonObj.AttributesMap = att
			return rac, nil
		},
	)
}
