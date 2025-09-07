package defaults

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	iridiumContext "github.com/asosick/iridium/core/context"
	fieldsetCore "github.com/asosick/iridium/core/fieldset"
	fieldsetView "github.com/asosick/iridium/view/fieldset"
)

func fieldset() {

	bootstrap.RegisterNamedView[fieldsetCore.TextConcrete](
		views.TextFieldSet,
		func(u fieldsetCore.TextConcrete) (templ.Component, error) {
			return fieldsetView.NewText(u).Component(), nil
		},
	)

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
