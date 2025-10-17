package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterRowActions[T any]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableRowActionContext[T]]()

	bootstrap.RegisterContextFactory[*RowActionResolvable[T], *context.TableRowActionContext[T]](
		resolvers.TableRowAction,
		func(w http.ResponseWriter, r *http.Request, v *RowActionResolvable[T]) (*context.TableRowActionContext[T], error) {
			model, err := driver.GetModelFromRequest[T](r, v.Driver)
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
				ActionConcrete:                 *v.ActionResolvable.Resolve(ctx),
				HiddenBool:                     v.HiddenBool.Get(ctx),
				RequiresConfirmationBool:       v.RequiresConfirmationBool.Get(ctx),
				RequiresConfirmationMessageStr: v.RequiresConfirmationMessageStr.Get(ctx),
				Driver:                         v.Driver,
			}
			att := attributes.ActionAttributes(
				v.GetPostPath(modelId), rac.RequiresConfirmationBool, rac.RequiresConfirmationMessageStr, panelPath,
			)
			rac.ButtonObj.AttributeMap = att
			return rac, nil
		},
	)

	//// Concrete -> Instance
	//bootstrap.RegisterContextResolver[*RowActionConcrete[T], *RowActionInstance[T], *context.IDContext[T]](
	//	resolvers.TableRowAction,
	//	func(ctx *context.IDContext[T], v *RowActionConcrete[T]) (*RowActionInstance[T], error) {
	//		panelPath := ctx.GetPanelPath()
	//		model, err := v.Driver.FindByID(ctx.IDs[0])
	//		if err != nil {
	//			logger.Assert("Could not bind model from request for Row Action")
	//			return nil, err
	//		}
	//		tableRowActionContext := &context.TableRowActionContext[T]{
	//			Context: context.NewContext(ctx.Request, ctx.Writer),
	//			Model:   model,
	//		}
	//		att := attributes.ActionAttributes(
	//			v.GetPostPath(ctx.IDs...), v.RequiresConfirmationBool.Get(tableRowActionContext), v.RequiresConfirmationMessageStr.Get(tableRowActionContext), panelPath,
	//		)
	//		v.ButtonObj.AttributeMap = att
	//
	//		return &RowActionInstance[T]{
	//			RowActionConcrete:              *v,
	//			HiddenBool:                     v.HiddenBool.Get(tableRowActionContext),
	//			RequiresConfirmationBool:       v.RequiresConfirmationBool.Get(tableRowActionContext),
	//			RequiresConfirmationMessageStr: v.RequiresConfirmationMessageStr.Get(tableRowActionContext),
	//			AttributesMap:                  att,
	//		}, nil
	//	},
	//)
	////

}
