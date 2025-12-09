package action

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/request"
)

func RegisterHeaderActions[T core.Model]() {
	// Register Base Row Action Context for context
	actions.RegisterActionResolver[*context.TableContext[T]]()

	bootstrap.RegisterContextFactory[*HeaderActionResolvable[T], *context.TableContext[T]](
		resolvers.TableHeaderAction,
		func(w http.ResponseWriter, r *http.Request, v *HeaderActionResolvable[T]) (*context.TableContext[T], error) {
			tableRequest := request.NewTableRequest(r)
			return &context.TableContext[T]{
				Context:      context.NewContext(r, w),
				TableRequest: tableRequest,
			}, nil
		},
	)

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*HeaderActionResolvable[T], *HeaderActionConcrete[T], *context.TableContext[T]](
		resolvers.TableHeaderAction,
		func(ctx *context.TableContext[T], v *HeaderActionResolvable[T]) (*HeaderActionConcrete[T], error) {
			panelPath := ctx.GetPanelPath()

			rac := &HeaderActionConcrete[T]{
				ActionConcrete: *v.ActionResolvable.Resolve(ctx),
				HiddenBool:     v.HiddenBool.Get(ctx),
			}

			var att map[string]any
			if v.CallbackFn != nil {
				att = attributes.ActionAttributes(
					v.GetPostPath(), rac.ActionConcrete.ButtonObj.RequiresConfirmationBool,
					rac.ActionConcrete.ButtonObj.ConfirmationMessageStr, rac.ActionConcrete.ButtonObj.ConfirmationTitleStr,
					panelPath,
				)
			}

			rac.ButtonObj.AttributesMap = util.MergeMaps(rac.ButtonObj.AttributesMap, att)
			return rac, nil
		},
	)
}
