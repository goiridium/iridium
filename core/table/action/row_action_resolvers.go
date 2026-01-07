package action

import (
	"errors"
	"net/http"
	"strconv"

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
	actions.RegisterActionResolver[*context.TableRowAction[T]]()

	bootstrap.RegisterContextFactory[*RowActionResolvable[T], *context.TableRowAction[T]](
		resolvers.TableRowAction,
		func(w http.ResponseWriter, r *http.Request, v *RowActionResolvable[T]) (*context.TableRowAction[T], error) {
			model, _, err := driver.GetModelFromRequest[T](r, v.Driver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &context.TableRowAction[T]{
				Context: context.NewContext(r, w),
				Model:   model,
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*RowActionResolvable[T], *RowActionConcrete[T], *context.TableRowAction[T]](
		resolvers.TableRowAction,
		func(ctx *context.TableRowAction[T], v *RowActionResolvable[T]) (*RowActionConcrete[T], error) {
			if ctx.Model == nil {
				return nil, errors.New("Model not found in Row Action Context")
			}
			dm := ctx.Model
			panelPath := ctx.GetPanelPath()

			modelId := strconv.FormatUint(uint64(core.GetID[T](dm)), 10)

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
