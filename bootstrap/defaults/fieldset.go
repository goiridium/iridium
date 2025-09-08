package defaults

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	fieldsetCore "github.com/asosick/iridium/core/fieldset"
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
