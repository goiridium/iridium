package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	fieldsetCore "github.com/iridiumgo/iridium/core/fieldset"
)

func fieldset() {

	bootstrap.RegisterContextResolver[*fieldsetCore.TextResolvable[*iridiumContext.ActionContext], *fieldsetCore.TextConcrete, *iridiumContext.ActionContext](
		resolvers.TextResolver,
		func(ctx *iridiumContext.ActionContext, v *fieldsetCore.TextResolvable[*iridiumContext.ActionContext]) (*fieldsetCore.TextConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*fieldsetCore.TextResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.TextResolver,
		func(w http.ResponseWriter, r *http.Request, _ *fieldsetCore.TextResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)

}
